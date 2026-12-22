package main

import (
 "errors"
 "strconv"
 "time"

 "eop.local/s1lab/internal/diagnosticsession"
 "eop.local/s1lab/internal/deliveryaudit"
)
const caseSLARule="CASE-SLA-001"
const caseEscalationBatch=8
func caseNoticeIdentity(id uint64,milestone string)(string,string){
 group:="diagnostic-case-"+strconv.FormatUint(id,10)
 return group+":"+milestone,group
}
// One notice per case per scan; bounded priority order. Each marker is added
// only after its corresponding outbox candidate succeeds. Never silently
// attach a new marker to a preexisting notification identity.
func queueCaseEscalations(state State,now time.Time)(State,int,bool,error){
 rows,ok:=diagnosticsession.CaseQueue(state.DiagnosticSessions,now)
 if !ok||len(state.Notifications)>notificationLimit||len(state.DeliveryArchive.Records)>deliveryaudit.ArchiveLimit{return state,0,false,errors.New("invalid case or outbox bounds")}
 queued:=0;blocked:=false
 for _,r:=range rows{
  for _,req:=range r.Requirements{
   if req.Status!="overdue"||req.NoticeQueuedAt!=nil{continue}
   if queued>=caseEscalationBatch{return state,queued,true,nil}
   next,_,err:=diagnosticsession.QueueCaseNotice(state.DiagnosticSessions,r.ID,r.Revision,req.Kind,now)
   if err!=nil{blocked=true;break}
   id,group:=caseNoticeIdentity(r.ID,req.Kind)
   duplicate:=false
   for _,v:=range state.Notifications{if v.ID==id{duplicate=true;break}}
   for _,v:=range state.DeliveryArchive.Records{if v.ID==id{duplicate=true;break}}
   if duplicate{blocked=true;break}
   due:=req.DueAt;severity:="warning";if r.Priority==1{severity="high"}
   candidate:=state
   if err=appendNotification(&candidate,Notification{ID:id,IncidentID:group,Rule:caseSLARule,Source:r.Component,Kind:req.Kind+"_overdue",Severity:severity,CaseSLADueAt:&due,EvidenceAt:now,CreatedAt:now,Status:"pending",NextAttempt:now});err!=nil{blocked=true;break}
   candidate.DiagnosticSessions=next;state=candidate;queued++
   for _,other:=range r.Requirements{if other.Kind!=req.Kind&&other.Status=="overdue"&&other.NoticeQueuedAt==nil{blocked=true;break}}
   break
  }
 }
 return state,queued,blocked,nil
}
func scanCaseEscalations(s *store)error{
 s.mu.Lock();defer s.mu.Unlock()
 now:=time.Now().UTC();s.caseScanAt=now;s.caseScanStatus="scan_failed"
 state,count,blocked,err:=queueCaseEscalations(clone(s.s),now)
 if err!=nil{return err}
 if count>0{if err=s.saveRaw(state);err!=nil{return err}}
 s.caseScanStatus="completed";if blocked{s.caseScanStatus="deferred"}
 return nil
}
type CaseNoticeRow struct{
 CaseID uint64 `json:"case_id"`
 CaseClosed bool `json:"case_closed"`
 Component string `json:"component"`
 Milestone string `json:"milestone"`
 NotificationID string `json:"notification_id"`
 DueAt time.Time `json:"due_at"`
 QueuedAt time.Time `json:"queued_at"`
 Delivery string `json:"delivery"`
 Acknowledged bool `json:"administrator_acknowledged"`
}
type CaseAccountability struct{
 ScanStatus string `json:"scan_status"`
 LastScanAt *time.Time `json:"last_scan_at,omitempty"`
 Active int `json:"active_cases"`
 Unassigned int `json:"unassigned_active_cases"`
 Overdue int `json:"overdue_active_cases"`
 Unqueued int `json:"unqueued_overdue_requirements"`
 Queued int `json:"retained_enqueue_markers"`
 Pending int `json:"pending"`
 Accepted int `json:"receiver_accepted"`
 Failed int `json:"terminal_failed"`
 Unavailable int `json:"unavailable_or_invalid_delivery"`
 Notices []CaseNoticeRow `json:"notices"`
}
func caseDelivery(s State,v diagnosticsession.Session,n diagnosticsession.CaseNotice,now time.Time)string{
 if len(s.Notifications)>notificationLimit||len(s.DeliveryArchive.Records)>deliveryaudit.ArchiveLimit{return "invalid_evidence"}
 id,group:=caseNoticeIdentity(v.ID,n.Milestone)
 live:=[]deliveryaudit.Record{};archive:=deliveryaudit.Archive{}
 for _,x:=range s.Notifications{if x.ID==id{
  if x.CaseSLADueAt==nil||!x.CaseSLADueAt.Equal(n.DueAt){return "invalid_evidence"}
  live=append(live,projectDeliveryRecord(x))
 }}
 for _,x:=range s.DeliveryArchive.Records{if x.ID==id{archive.Records=append(archive.Records,x)}}
 if len(live)+len(archive.Records)==0{return "not_retained"}
 if len(live)+len(archive.Records)!=1{return "invalid_evidence"}
 report:=deliveryaudit.BuildArchive(archive,live,deliveryaudit.ArchiveFilter{ID:id,Page:1},now)
 if report.Status!="review_summary"||report.Invalid!=0||len(report.Rows)!=1{return "invalid_evidence"}
 x:=report.Rows[0]
 if x.IncidentID!=group||x.Domain!="platform"||x.Rule!=caseSLARule||x.Kind!=n.Milestone+"_overdue"||x.Source!=v.Case.Link.Component||!x.CreatedAt.Equal(n.QueuedAt){return "invalid_evidence"}
 switch x.Status{case "pending":return "pending";case "delivered":return "receiver_accepted";case "failed":return "terminal_failed"}
 return "invalid_evidence"
}
func buildCaseAccountability(s *store,rows []diagnosticsession.CaseReview,now time.Time)CaseAccountability{
 a:=CaseAccountability{ScanStatus:s.caseScanStatus,Active:len(rows),Notices:[]CaseNoticeRow{}}
 if s.caseScanAt.IsZero(){a.ScanStatus="not_observed"}else{stamp:=s.caseScanAt;a.LastScanAt=&stamp;if now.Before(stamp){a.ScanStatus="clock_conflict"}else if now.Sub(stamp)>15*time.Second{a.ScanStatus="stale"}}
 for _,r:=range rows{
  if r.Owner==""{a.Unassigned++};if r.Overdue>0{a.Overdue++}
  for _,req:=range r.Requirements{if req.Status=="overdue"&&req.NoticeQueuedAt==nil{a.Unqueued++}}
 }
 for _,v:=range s.s.DiagnosticSessions.Sessions{if v.Case!=nil{for _,n:=range v.Case.Notices{
  id,_:=caseNoticeIdentity(v.ID,n.Milestone)
  status:=caseDelivery(s.s,v,n,now)
  a.Notices=append(a.Notices,CaseNoticeRow{v.ID,v.ClosedAt!=nil,v.Case.Link.Component,n.Milestone,id,n.DueAt,n.QueuedAt,status,diagnosticsession.NoticeAcknowledged(v,n)})
  a.Queued++
  switch status{case "pending":a.Pending++;case "receiver_accepted":a.Accepted++;case "terminal_failed":a.Failed++;default:a.Unavailable++}
 }}}
 return a
}
