package managementqueue

import (
 "context"
 "database/sql"
 "errors"
 "time"

 "eop.local/s1lab/internal/restartknowledge"
)

// RestartReview combines rule-level incident state and historical actions,
// not raw telemetry or exact stop-code comparisons.
type RestartReview struct {
 Device string `json:"device_id"`
 Source string `json:"source_class"`
 Enabled bool `json:"enabled"`
 RootCause string `json:"root_cause"`
 Current *Incident `json:"current_incident,omitempty"`
 CurrentCheck restartknowledge.CurrentReviewCheck `json:"current_check"`
 History History `json:"history"`
 Limitation string `json:"limitation"`
}

func makeRestartReview(page IncidentPage,h History)(RestartReview,error){
 if page.Device!=h.Device||page.Kind!="reliability"||h.Kind!="reliability"||h.Issue!="EW-RESTART"||!validIncidentKey(h.Kind,h.IncidentCursor)||page.Enabled!=h.Enabled||page.Next!=nil{
  return RestartReview{},errors.New("inconsistent restart review scope")
 }
 out:=RestartReview{Device:h.Device,Source:h.Source,Enabled:h.Enabled,RootCause:"unknown",History:h,
  Limitation:"Same authorized endpoint and asserted source, one database snapshot. Current incident state is a retained evaluation, not live telemetry. Historical outcomes do not establish health, root cause, stop-code identity or verified repair. No commands or automatic action."}
 for _,r:=range page.Rows{
  if r.IncidentCursor!=h.IncidentCursor{continue}
  if out.Current!=nil{return RestartReview{},errors.New("duplicate restart incident")}
  v:=r;out.Current=&v
 }
 if out.Current==nil{out.CurrentCheck=restartknowledge.CurrentReview(h.Enabled,false,"","","")}else{
  for _,r:=range h.Rows{if r.Revision>out.Current.Revision{return RestartReview{},errors.New("history revision ahead of incident")}}
  out.CurrentCheck=restartknowledge.CurrentReview(h.Enabled,true,out.Current.State,out.Current.Observation,out.Current.Reassessment)
 }
 return out,nil
}

// ReadRestartReview uses the same tenant-bound principal and snapshot for
// incident and history. No arbitrary tenant or receipt argument is accepted.
func ReadRestartReview(ctx context.Context,db *sql.DB,device,source string)(RestartReview,error){
 key:=IncidentCursor{Source:source,Issue:"EW-RESTART"}
 if db==nil||!devicePattern.MatchString(device)||!validIncidentKey("reliability",key){return RestartReview{},errors.New("invalid restart review scope")}
 ctx,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel()
 tx,e:=db.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelRepeatableRead,ReadOnly:true});if e!=nil{return RestartReview{},errors.New("restart review unavailable")};defer tx.Rollback()
 var allowed bool;if e=tx.QueryRowContext(ctx,authorizationSQL).Scan(&allowed);e!=nil||!allowed{return RestartReview{},errors.New("bound manager or technician login required")}
 var enabled bool;if e=tx.QueryRowContext(ctx,"SELECT enabled FROM nexvanta.endpoint WHERE tenant_id=nexvanta.session_tenant() AND device_id=$1::uuid",device).Scan(&enabled);e!=nil{return RestartReview{},errors.New("endpoint unavailable")}
 p,e:=readIncidentSnapshot(ctx,tx,device,"reliability",nil,enabled);if e!=nil{return RestartReview{},e}
 h,e:=readHistorySnapshot(ctx,tx,device,"reliability",key,enabled);if e!=nil{return RestartReview{},e}
 out,e:=makeRestartReview(p,h);if e!=nil{return RestartReview{},e}
 if tx.Commit()!=nil{return RestartReview{},errors.New("restart review snapshot unavailable")};return out,nil
}
