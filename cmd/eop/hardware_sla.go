package main

import (
 "eop.local/s1lab/internal/selfhealth"
 "context"
 "html/template"
 "log"
 "net/http"
 "sort"
 "time"
)

const hardwareSLABatch=16
const hardwareSLARowLimit=100
const hardwareSLAInterval=time.Minute

type HardwareSLAEvent struct{
 Kind string `json:"kind"`
 DueAt time.Time `json:"due_at"`
 QueuedAt time.Time `json:"queued_at"`
}
type HardwareSLADeadline struct{
 Kind string `json:"kind"`
 DueAt time.Time `json:"due_at"`
 Status string `json:"status"`
 CompletedAt *time.Time `json:"completed_at,omitempty"`
 QueuedAt *time.Time `json:"queued_at,omitempty"`
}
type HardwareSLARow struct{
 DeviceID string `json:"device_id"`
 TaskID string `json:"task_id"`
 Rule string `json:"rule"`
 Source string `json:"source_class"`
 Priority string `json:"priority"`
 Stage string `json:"stage"`
 OpenedAt time.Time `json:"opened_at"`
 Status string `json:"status"`
 Deadlines []HardwareSLADeadline `json:"deadlines"`
}
type HardwareSLAReport struct{
 AsOf time.Time `json:"as_of"`
 Status string `json:"status"`
 Total int `json:"total_tasks"`
 Overdue int `json:"tasks_with_overdue_milestones"`
 Unqueued int `json:"unqueued_overdue_milestones"`
 Invalid int `json:"invalid_tasks"`
 Omitted int `json:"omitted_rows"`
 Rows []HardwareSLARow `json:"rows"`
 Limitation string `json:"limitation"`
}
var hardwareSLAMilestones=[3]string{"hardware_ack_overdue","hardware_assignment_overdue","hardware_investigation_overdue"}
func isHardwareSLAMilestone(k string)bool{for _,v:=range hardwareSLAMilestones{if v==k{return true}};return false}
func hardwareSLAHours(p string)([3]int,bool){
 switch p{case "priority_review":return [3]int{1,4,24},true;case "review":return [3]int{4,12,72},true}
 return [3]int{},false
}
// Replay the bounded administrator history to validate stage and derive
// first milestones. Assignment also constitutes human acknowledgment.
// Neither outbox delivery nor a sensor observation completes a milestone.
func makeHardwareSLARow(id string,t MaintenanceTask,now time.Time)HardwareSLARow{
 r:=HardwareSLARow{DeviceID:id,TaskID:t.ID,Rule:t.Opening.Rule,Source:t.Opening.SourceClass,Stage:t.Stage,OpenedAt:t.OpenedAt,Status:"invalid_evidence",Deadlines:[]HardwareSLADeadline{}}
 f:=t.HardwareOpening
 if f==nil||!uuidRE.MatchString(id)||!uuidRE.MatchString(t.ID)||!isHardwareOpeningRule(r.Rule)||hardwareMaintenanceRule(f.Code)!=r.Rule||f.Source!=r.Source||(r.Source!="native"&&r.Source!="synthetic")||t.OpenedAt.IsZero()||t.OpenedAt.After(now)||t.Opening.At.IsZero()||t.Opening.At.After(t.OpenedAt)||t.Revision!=len(t.History)||len(t.History)>maintenanceHistoryLimit{return r}
 r.Priority=f.Priority
 hours,ok:=hardwareSLAHours(r.Priority);if !ok{return r}
 var completed [3]*time.Time
 stage,assignee:="proposed",""
 prev:=t.OpenedAt
 var actionAt *time.Time
 for i,e:=range t.History{
  if e.Revision!=i+1||e.Actor!="lab-admin"||e.At.Before(prev)||e.At.After(now){return r}
  prev=e.At;stamp:=e.At
  switch e.Action{
  case "acknowledge":
   if stage!="proposed"||completed[0]!=nil||e.Assignee!=""||e.Disposition!=""{return r}
   completed[0]=&stamp
  case "assign":
   if (stage!="proposed"&&stage!="assigned"&&stage!="investigating")||!securityAssignmentID.MatchString(e.Assignee)||e.Assignee==assignee||e.Disposition!=""{return r}
   if completed[0]==nil{completed[0]=&stamp};if completed[1]==nil{completed[1]=&stamp}
   stage="assigned";assignee=e.Assignee
  case "start":
   if stage!="assigned"||e.Assignee!=assignee||e.Disposition!=""{return r}
   if completed[2]==nil{completed[2]=&stamp};stage="investigating"
  case "record_action":
   if stage!="investigating"||e.Assignee!=assignee||(e.Disposition!="inspection_reported"&&e.Disposition!="maintenance_attempt_reported"&&e.Disposition!="investigation_inconclusive"){return r}
   stage="awaiting_reassessment";actionAt=&stamp
  case "resume":
   if stage!="awaiting_reassessment"||e.Assignee!=assignee||e.Disposition!=""{return r}
   stage="investigating";actionAt=nil
  default:return r
  }
 }
 if stage!=t.Stage||assignee!=t.Assignee||(actionAt==nil)!=(t.ActionAt==nil)||(actionAt!=nil&&!actionAt.Equal(*t.ActionAt)){return r}
 events:=map[string]HardwareSLAEvent{}
 for _,e:=range t.HardwareSLAEvents{
  idx:=-1;for i,k:=range hardwareSLAMilestones{if e.Kind==k{idx=i;break}}
  if idx<0||!e.DueAt.Equal(t.OpenedAt.Add(time.Duration(hours[idx])*time.Hour))||e.QueuedAt.Before(e.DueAt)||e.QueuedAt.After(now)||(completed[idx]!=nil&&completed[idx].Before(e.QueuedAt)){return r}
  if _,dup:=events[e.Kind];dup{return r};events[e.Kind]=e
 }
 r.Status="within_targets"
 for i,k:=range hardwareSLAMilestones{
  d:=HardwareSLADeadline{Kind:k,DueAt:t.OpenedAt.Add(time.Duration(hours[i])*time.Hour),Status:"pending",CompletedAt:completed[i]}
  if d.CompletedAt!=nil{d.Status="completed_on_time";if d.CompletedAt.After(d.DueAt){d.Status="completed_late"}}else if !now.Before(d.DueAt){d.Status="overdue";r.Status="overdue"}
  if e,ok:=events[k];ok{stamp:=e.QueuedAt;d.QueuedAt=&stamp}
  r.Deadlines=append(r.Deadlines,d)
 }
 return r
}
// Uncapped internal scan (within existing fleet guard); only presentation
// truncates. Stable priority ordering and separate source labels.
func hardwareSLARows(s State,now time.Time)([]HardwareSLARow,bool){
 rows:=[]HardwareSLARow{}
 if len(s.Devices)>fleetMaxDevices{return rows,false}
 for id,d:=range s.Devices{
  if d.Disabled||d.ID!=id||!uuidRE.MatchString(id){continue}
  if len(d.MaintenanceTasks)>maintenanceTaskLimit+hardwareMaintenanceLimit{continue}
  for _,t:=range d.MaintenanceTasks{if t.HardwareOpening!=nil{rows=append(rows,makeHardwareSLARow(id,t,now))}}
 }
 rank:=func(r HardwareSLARow)int{if r.Status=="overdue"&&r.Priority=="priority_review"{return 0};if r.Status=="overdue"{return 1};if r.Status=="invalid_evidence"{return 2};return 3}
 sort.Slice(rows,func(i,j int)bool{a,b:=rows[i],rows[j];if rank(a)!=rank(b){return rank(a)<rank(b)};if !a.OpenedAt.Equal(b.OpenedAt){return a.OpenedAt.Before(b.OpenedAt)};if a.DeviceID!=b.DeviceID{return a.DeviceID<b.DeviceID};return a.TaskID<b.TaskID})
 return rows,true
}
func makeHardwareSLAReport(s State,now time.Time)HardwareSLAReport{
 r:=HardwareSLAReport{AsOf:now,Status:"review_summary",Rows:[]HardwareSLARow{},Limitation:"Provisional elapsed-time workflow targets from task opening, not a contractual SLA or hardware failure forecast. Assignment counts as human acknowledgment; receiver acceptance does not. First acknowledgment, assignment and start only. No reset on reassignment, no resolution deadline or automatic repair. Queued milestones record historical breaches, even if completed later. One escalation per milestone; no guarantee of delivery. Disabled/invalid identities and oversized task lists excluded. Maximum 100 displayed rows."}
 rows,ok:=hardwareSLARows(s,now);if !ok{r.Status="scan_limit_exceeded";return r}
 r.Total=len(rows)
 for _,row:=range rows{
  if row.Status=="overdue"{r.Overdue++};if row.Status=="invalid_evidence"{r.Invalid++}
  for _,d:=range row.Deadlines{if d.Status=="overdue"&&d.QueuedAt==nil{r.Unqueued++}}
 }
 r.Rows=rows;if len(rows)>hardwareSLARowLimit{r.Omitted=len(rows)-hardwareSLARowLimit;r.Rows=rows[:hardwareSLARowLimit]}
 return r
}
// Copy on write. Persist both milestone marker and outbox item together;
// partial batches are intentional, never mark an unqueued milestone.
func queueHardwareSLA(s State,now time.Time)(State,int,bool){
 rows,ok:=hardwareSLARows(s,now);if !ok{return s,0,false}
 n:=clone(s);count:=0
 for _,row:=range rows{
  for _,deadline:=range row.Deadlines{
   if deadline.Status!="overdue"||deadline.QueuedAt!=nil{continue}
   if count>=hardwareSLABatch{return n,count,false}
   d:=n.Devices[row.DeviceID]
   for i,t:=range d.MaintenanceTasks{
    if t.ID!=row.TaskID{continue}
    due:=deadline.DueAt
    severity:="warning";if row.Priority=="priority_review"{severity="high"}
    item:=Notification{ID:t.ID+":"+deadline.Kind,IncidentID:t.ID,DeviceID:d.ID,Rule:row.Rule,Source:row.Source,Kind:deadline.Kind,Severity:severity,HardwareSLADueAt:&due,EvidenceAt:t.Opening.At,CreatedAt:now,Status:"pending",NextAttempt:now}
    // A retained item without a marker is inconsistent; never silently
    // adopt it or generate a replacement identity.
    for _,old:=range n.Notifications{if old.ID==item.ID{return n,count,true}}
    if err:=appendNotification(&n,item);err!=nil{return n,count,true}
    t.HardwareSLAEvents=append(append([]HardwareSLAEvent{},t.HardwareSLAEvents...),HardwareSLAEvent{deadline.Kind,due,now})
    d.MaintenanceTasks=append([]MaintenanceTask(nil),d.MaintenanceTasks...);d.MaintenanceTasks[i]=t;n.Devices[d.ID]=d
    count++;break
   }
  }
 }
 return n,count,false
}
func runHardwareSLAScan(s *store,now time.Time)(int,bool,error){
 s.mu.Lock();defer s.mu.Unlock()
 n,count,blocked:=queueHardwareSLA(s.s,now)
 if count==0{return 0,blocked,nil}
 if e:=s.save(n);e!=nil{return 0,blocked,e}
 return count,blocked,nil
}
func runHardwareSLAWorker(ctx context.Context,s *store){
 defer s.health.Stop(selfhealth.HardwareSLA)
 ticker:=time.NewTicker(hardwareSLAInterval);defer ticker.Stop()
 for{
  if ctx.Err()!=nil{return}
  s.observeCycle(selfhealth.HardwareSLA,func()selfhealth.Outcome{
 _,blocked,e:=runHardwareSLAScan(s,time.Now().UTC());if e!=nil{log.Print("hardware SLA scan: persistence failure");return selfhealth.Failed};if blocked{log.Print("hardware SLA scan: queue blocked or identity conflict");return selfhealth.Blocked};return selfhealth.OK
 })
  select{case <-ctx.Done():return;case <-ticker.C:}
 }
}
func(a *app)readHardwareSLA(w http.ResponseWriter,r *http.Request)(HardwareSLAReport,bool){
 if !a.admin(w,r){return HardwareSLAReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 return makeHardwareSLAReport(a.s.s,time.Now().UTC()),true
}
func(a *app)getHardwareSLA(w http.ResponseWriter,r *http.Request){if v,ok:=a.readHardwareSLA(w,r);ok{jsonOut(w,200,v)}}
var hardwareSLATemplate=template.Must(template.New("hardware-sla").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Hardware SLA review</title><style>body{font:16px system-ui;max-width:1100px;margin:2rem auto;padding:1rem}table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.5rem;border-bottom:1px solid #ddd;overflow-wrap:anywhere}th{background:#e8edf4}p{line-height:1.5}</style><nav><a href="/lab/maintenance-report">Maintenance</a> · <a href="/lab/hardware-sla">JSON</a> · <a href="/lab/notifications">Outbox</a></nav><h1>Hardware SLA review</h1><p>{{.AsOf}} · {{.Status}}</p><p>{{.Limitation}}</p>{{if eq .Status "review_summary"}}<p>Tasks {{.Total}} · Overdue {{.Overdue}} · Unqueued milestones {{.Unqueued}} · Invalid {{.Invalid}} · Omitted {{.Omitted}}</p><table><tr><th>Task / endpoint</th><th>Priority / workflow</th><th>Milestones</th></tr>{{range .Rows}}<tr><td><a href="/lab/maintenance-report/{{.DeviceID}}">{{.DeviceID}}</a><br>{{.TaskID}}<br>{{.Rule}} · {{.Source}}</td><td>{{.Priority}} · {{.Stage}} · {{.Status}}</td><td>{{range .Deadlines}}<p>{{.Kind}}: {{.Status}} · Due {{.DueAt}}{{with .CompletedAt}} · Completed {{.}}{{end}}{{with .QueuedAt}} · Escalation queued {{.}}{{end}}</p>{{end}}</td></tr>{{else}}<tr><td colspan="3">No retained hardware tasks; not proof of health.</td></tr>{{end}}</table>{{else}}<p>Scan skipped; counts unavailable.</p>{{end}}</html>`))
func(a *app)hardwareSLAPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readHardwareSLA(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = hardwareSLATemplate.Execute(w,v)}}
