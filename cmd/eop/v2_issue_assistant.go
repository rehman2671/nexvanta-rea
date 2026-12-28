package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
 "os"
 "time"
)

type v2PeerCounts struct {
 Registered int `json:"registered"`
 Disabled int `json:"disabled"`
 Positive int `json:"positive"`
 WithoutPositive int `json:"recent_without_positive"`
 Unavailable int `json:"unavailable"`
 Historical int `json:"historical_incident"`
 Actions int `json:"action_recorded"`
 Persisted int `json:"persistence_observed"`
 Absent int `json:"absence_unverified"`
}
type V2IssueAssistant struct {
 AsOf time.Time `json:"as_of"`
 Mode string `json:"mode"`
 SourceClass string `json:"source_class"`
 Kind string `json:"kind"`
 Issue string `json:"issue"`
 TargetState string `json:"target_state"`
 CurrentObservation string `json:"current_observation"`
 Reassessment string `json:"reassessment"`
 PeerStatus string `json:"peer_status"`
 PeerLowerBound int `json:"peer_lower_bound"`
 Peers *v2PeerCounts `json:"peer_counts,omitempty"`
 HistoricalActions int `json:"historical_actions"`
 PersistenceObservations int `json:"persistence_observations"`
 UnverifiedAbsenceObservations int `json:"unverified_absence_observations"`
 RootCause string `json:"root_cause"`
 Facts []AssistantFact `json:"facts"`
 NextChecks []string `json:"next_checks"`
 Limitation string `json:"limitation"`
}
func validV2Issue(kind,class,issue string)bool{
 if class!="native" && class!="synthetic"{return false}
 if kind=="security"{return len(issue)<=32 && v2NoticeCVERE.MatchString(issue)}
 if kind!="reliability"{return false}
 switch issue{case "EW-RESTART","EW-APP","EW-CPU","EW-RAM":return true}
 return false
}
func validV2PeerCounts(p v2PeerCounts)bool{
 if p.Registered<0 || p.Registered>256{return false}
 for _,n:=range []int{p.Disabled,p.Positive,p.WithoutPositive,p.Unavailable,p.Historical,p.Actions,p.Persisted,p.Absent}{if n<0 || n>p.Registered{return false}}
 return p.Registered==p.Disabled+p.Positive+p.WithoutPositive+p.Unavailable && p.Actions<=p.Historical && p.Persisted<=p.Actions && p.Absent<=p.Actions
}
func composeV2IssueAssistant(out *V2IssueAssistant){
 out.Mode="local_deterministic";out.RootCause="unknown"
 out.Facts=[]AssistantFact{};out.NextChecks=[]string{}
 out.Limitation="Rule-based investigation context, not an LLM, confirmed vulnerability, verified root cause or proven repair. Current observations are evaluated evidence, not live health. Peer history categories overlap and may span different actions or catalog revisions. No external sharing, commands or automatic remediation."
 add:=func(ref,statement string){out.Facts=append(out.Facts,AssistantFact{Reference:ref,SourceClass:out.SourceClass,Statement:statement})}
 add("target-incident:current",fmt.Sprintf("Target review state: %s; observation: %s; reassessment: %s.",out.TargetState,out.CurrentObservation,out.Reassessment))
 add("target-history:observations",fmt.Sprintf("Retained action revisions: %d; persistence observations: %d; unverified absence observations: %d. These are historical categories, not success counts.",out.HistoricalActions,out.PersistenceObservations,out.UnverifiedAbsenceObservations))
 if out.Peers!=nil{
  p:=out.Peers
  add("peer-review:coverage",fmt.Sprintf("Of %d registered peers excluding the target, %d had the same positive issue at evaluation, %d were recently evaluated without that positive, %d unavailable and %d disabled.",p.Registered,p.Positive,p.WithoutPositive,p.Unavailable,p.Disabled))
  add("peer-review:history",fmt.Sprintf("Distinct peers: %d historical incidents, %d recorded actions, %d persistence observations, %d unverified absence observations. Categories can overlap.",p.Historical,p.Actions,p.Persisted,p.Absent))
 }else{add("peer-review:limit",fmt.Sprintf("At least %d registered peers; aggregate counts withheld because the bounded scan limit was exceeded.",out.PeerLowerBound))}
 if out.TargetState=="device_disabled"{out.NextChecks=append(out.NextChecks,"Treat the disabled target as historical only; verify authorized endpoint status before collecting evidence.");return}
 if out.TargetState!="evaluated_recently" || out.CurrentObservation=="evidence_unavailable" || out.CurrentObservation=="unavailable"{
  out.NextChecks=append(out.NextChecks,"Review evidence coverage and request an authorized fresh diagnostic evaluation before drawing a conclusion.")
 }
 switch out.Issue{
 case "EW-RESTART":out.NextChecks=append(out.NextChecks,"Review correlated shutdown, boot and bugcheck observations; distinguish unexpected shutdown markers from a proven cause.","Compare recent reviewed driver, software and inventory differences with the restart evidence.")
 case "EW-APP":out.NextChecks=append(out.NextChecks,"Review exact application fault tuples, exception observations and related configuration changes; a shared warning category does not prove the same crash cause.")
 case "EW-CPU","EW-RAM":out.NextChecks=append(out.NextChecks,"Review continuous resource samples, missing intervals and workload context before attributing pressure to a process or capacity problem.")
 default:out.NextChecks=append(out.NextChecks,"Independently verify vendor advisory applicability against the exact software registration and approved maintenance policy.")
 }
 if out.HistoricalActions>0 || (out.Peers!=nil && out.Peers.Actions>0){out.NextChecks=append(out.NextChecks,"Review authorized historical action baselines and observations before repeating maintenance; collect fresh post-action evidence. No observed absence proves a fix.")}
 if out.Peers!=nil && out.Peers.Positive>0{out.NextChecks=append(out.NextChecks,"Compare source-specific observations on the affected peers before proposing a common cause.")}
}
func readV2IssueAssistant(ctx context.Context,db *sql.DB,device,kind,class,issue string)(V2IssueAssistant,error){
 if !uuidRE.MatchString(device)||!validV2Issue(kind,class,issue){return V2IssueAssistant{},errors.New("invalid assistant scope")}
 tx,e:=db.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelRepeatableRead,ReadOnly:true});if e!=nil{return V2IssueAssistant{},errors.New("assistant snapshot unavailable")};defer tx.Rollback()
 out,e:=readV2IssueAssistantSnapshot(ctx,tx,device,kind,class,issue)
 if e!=nil{return V2IssueAssistant{},e}
 if e=tx.Commit();e!=nil{return V2IssueAssistant{},errors.New("assistant snapshot unavailable")}
 return out,nil
}
// Caller owns the transaction. Production callers use the read-only wrapper;
// the disposable integration test can use its rollback-only fixture snapshot.
func readV2IssueAssistantSnapshot(ctx context.Context,tx *sql.Tx,device,kind,class,issue string)(V2IssueAssistant,error){
 out:=V2IssueAssistant{Kind:kind,SourceClass:class,Issue:issue,TargetState:"no_retained_incident",CurrentObservation:"unavailable",Reassessment:"not_requested"}
 if !uuidRE.MatchString(device)||!validV2Issue(kind,class,issue){return V2IssueAssistant{},errors.New("invalid assistant scope")}
 var authorized bool
 e:=tx.QueryRowContext(ctx,`SELECT current_user=session_user AND NOT(r.rolsuper OR r.rolcreaterole OR r.rolcreatedb OR r.rolreplication OR r.rolbypassrls)
 AND coalesce(nexvanta.session_access() IN ('manager','technician'),false) AND nexvanta.session_tenant() IS NOT NULL
 AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_roles g WHERE g.rolname IN ('nexvanta_executor','nexvanta_ingest','nexvanta_worker','nexvanta_diagnostics','nexvanta_evaluator','nexvanta_notifier','nexvanta_advisory_publisher','nexvanta_viewer') AND pg_has_role(session_user,g.oid,'MEMBER'))
 FROM pg_catalog.pg_roles r WHERE r.rolname=session_user`).Scan(&authorized)
 if e!=nil || !authorized{return V2IssueAssistant{},errors.New("bound manager or technician login required")}
 var enabled bool
 if e=tx.QueryRowContext(ctx,"SELECT enabled FROM nexvanta.endpoint WHERE tenant_id=nexvanta.session_tenant() AND device_id=$1::uuid",device).Scan(&enabled);e!=nil{return V2IssueAssistant{},errors.New("endpoint unavailable")}
 var vals [9]sql.NullInt64
 e=tx.QueryRowContext(ctx,"SELECT * FROM nexvanta.review_peer_issues($1::uuid,$2,$3,$4)",device,kind,class,issue).Scan(&out.PeerStatus,&out.AsOf,&out.PeerLowerBound,&vals[0],&vals[1],&vals[2],&vals[3],&vals[4],&vals[5],&vals[6],&vals[7],&vals[8])
 if e!=nil || out.AsOf.IsZero(){return V2IssueAssistant{},errors.New("peer context unavailable")}
 switch out.PeerStatus{
 case "scan_limit_exceeded":
  if out.PeerLowerBound!=257{return V2IssueAssistant{},errors.New("invalid peer limit")}
  for _,v:=range vals{if v.Valid{return V2IssueAssistant{},errors.New("partial peer context rejected")}}
 case "bounded_peer_review":
  for _,v:=range vals{if !v.Valid || v.Int64<0 || v.Int64>256{return V2IssueAssistant{},errors.New("invalid peer counts")}}
  p:=v2PeerCounts{int(vals[0].Int64),int(vals[1].Int64),int(vals[2].Int64),int(vals[3].Int64),int(vals[4].Int64),int(vals[5].Int64),int(vals[6].Int64),int(vals[7].Int64),int(vals[8].Int64)}
  if !validV2PeerCounts(p)||out.PeerLowerBound!=p.Registered{return V2IssueAssistant{},errors.New("inconsistent peer context")}
  out.Peers=&p
 default:return V2IssueAssistant{},errors.New("invalid peer status")
 }
 if !enabled{out.TargetState="device_disabled"}else if kind=="reliability"{
  e=tx.QueryRowContext(ctx,"SELECT review_state,current_signal,reassessment FROM nexvanta.review_warning_incidents($1::uuid) WHERE source_class=$2 AND rule=$3",device,class,issue).Scan(&out.TargetState,&out.CurrentObservation,&out.Reassessment)
  if e!=nil && e!=sql.ErrNoRows{return V2IssueAssistant{},errors.New("target review unavailable")}
 }else{
  // Existing keyset function returns at most 50 rows per page; a source
  // has at most 128 retained incidents. No arbitrary unbounded scan.
  cursor:=""
  found:=false
  for page:=0;page<3 && !found;page++{
   rows,e:=tx.QueryContext(ctx,"SELECT source_class,cve,review_state,current_match,reassessment FROM nexvanta.review_security_incidents($1::uuid,$2,$3)",device,class,cursor)
   if e!=nil{return V2IssueAssistant{},errors.New("target review unavailable")}
   n:=0;done:=false
   for rows.Next(){
    var src,cve,state,match,reassessment string
    if e=rows.Scan(&src,&cve,&state,&match,&reassessment);e!=nil{rows.Close();return V2IssueAssistant{},errors.New("invalid target review")}
    n++
    if src!=class || cve>issue{done=true;break}
    if cve<=cursor{rows.Close();return V2IssueAssistant{},errors.New("invalid target cursor")}
    cursor=cve
    if cve==issue{out.TargetState=state;out.CurrentObservation=match;out.Reassessment=reassessment;found=true;break}
   }
   if rows.Err()!=nil{rows.Close();return V2IssueAssistant{},errors.New("target review read failed")}
   if e=rows.Close();e!=nil{return V2IssueAssistant{},errors.New("target review read failed")}
   if done || n<50{break}
  }
 }
 e=tx.QueryRowContext(ctx,`SELECT count(DISTINCT action_revision),count(*) FILTER(WHERE outcome IN ('signal_persists','potential_match_persists')),
 count(*) FILTER(WHERE outcome IN ('no_current_signal_unverified','no_current_match_unverified'))
 FROM nexvanta.review_incident_knowledge($1::uuid,$2,$3,$4)`,device,kind,class,issue).Scan(&out.HistoricalActions,&out.PersistenceObservations,&out.UnverifiedAbsenceObservations)
 if e!=nil || out.HistoricalActions>32 || out.PersistenceObservations>out.HistoricalActions || out.UnverifiedAbsenceObservations>out.HistoricalActions{return V2IssueAssistant{},errors.New("history context unavailable")}
 composeV2IssueAssistant(&out)
 return out,nil
}
func issueAssistantV2Lab(device,kind,class,issue string)error{
 db,e:=openV2DiagnosticDB();if e!=nil{return e};defer db.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
 out,e:=readV2IssueAssistant(ctx,db,device,kind,class,issue);if e!=nil{return e}
 return json.NewEncoder(os.Stdout).Encode(out)
}
