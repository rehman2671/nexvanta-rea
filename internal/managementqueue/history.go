package managementqueue

import (
 "context"
 "database/sql"
 "errors"
 "time"

 "eop.local/s1lab/internal/restartknowledge"
)

const HistoryLimit=64
const historySQL=`SELECT q.action_revision,q.action_at,q.baseline_generation,q.baseline_catalog_revision,q.outcome,q.observed_at,q.evaluation_generation,
 q.baseline_receipt IS NOT NULL,q.evidence_receipt IS NOT NULL,coalesce(q.evidence_receipt<>q.baseline_receipt,false)
 FROM nexvanta.review_incident_knowledge($1::uuid,$2::text,$3::text,$4::text) q ORDER BY q.action_revision,q.observed_at NULLS LAST,q.outcome`

type HistoryRow struct {
 Revision int `json:"action_revision"`
 ActionAt time.Time `json:"action_at"`
 BaselineGeneration *int64 `json:"baseline_generation,omitempty"`
 CatalogRevision *int64 `json:"baseline_catalog_revision,omitempty"`
 Outcome string `json:"outcome"`
 ObservedAt *time.Time `json:"observed_at,omitempty"`
 EvaluationGeneration *int64 `json:"evaluation_generation,omitempty"`
}
type History struct {
 Device string `json:"device_id"`
 Kind string `json:"kind"`
 IncidentCursor
 Enabled bool `json:"enabled"`
 Rows []HistoryRow `json:"rows"`
 RestartSummary *RestartHistorySummary `json:"restart_summary,omitempty"`
 RestartGuidance *restartknowledge.HistoryGuidance `json:"restart_guidance,omitempty"`
 Limitation string `json:"limitation"`
}
type historyEvidence struct {
 HistoryRow
 baseline, evidence, distinct bool
}
func observedOutcome(kind,outcome string)bool{
 if kind=="reliability"{return outcome=="signal_persists"||outcome=="no_current_signal_unverified"}
 return kind=="security"&&(outcome=="potential_match_persists"||outcome=="no_current_match_unverified")
}
func sameOptionalInt(a,b *int64)bool{return a==nil&&b==nil||a!=nil&&b!=nil&&*a==*b}
func makeHistory(device,kind string,key IncidentCursor,enabled bool,rows []historyEvidence)(History,error){
 if !devicePattern.MatchString(device)||!validIncidentKey(kind,key)||len(rows)>HistoryLimit{return History{},errors.New("invalid history scope")}
 out:=History{Device:device,Kind:kind,IncidentCursor:key,Enabled:enabled,Rows:make([]HistoryRow,0,len(rows)),Limitation:"Retained first eligible observations per action and outcome category, not a complete timeline. Categories may overlap for one action; no absence verifies a repair. Historical evidence is not current endpoint health."}
 var prior *historyEvidence
 for _,v:=range rows{
  r:=v.HistoryRow
  if r.Revision<1||r.Revision>32||r.ActionAt.IsZero()||v.baseline!=(r.BaselineGeneration!=nil)||(r.BaselineGeneration!=nil&&*r.BaselineGeneration<1){return History{},errors.New("invalid action baseline")}
  if kind=="security"{
   if !v.baseline||r.CatalogRevision==nil||*r.CatalogRevision<1||*r.CatalogRevision>32{return History{},errors.New("invalid security baseline")}
  }else if r.CatalogRevision!=nil{return History{},errors.New("invalid reliability baseline")}
  observed:=observedOutcome(kind,r.Outcome)
  if observed{
   if !v.baseline||!v.evidence||!v.distinct||r.ObservedAt==nil||!r.ObservedAt.After(r.ActionAt)||r.EvaluationGeneration==nil||*r.EvaluationGeneration<=*r.BaselineGeneration{return History{},errors.New("invalid historical observation")}
  }else{
   if v.evidence||v.distinct||r.ObservedAt!=nil||r.EvaluationGeneration!=nil{return History{},errors.New("invalid unobserved action")}
   if (!v.baseline&&(kind!="reliability"||r.Outcome!="legacy_baseline_unavailable"))||(v.baseline&&r.Outcome!="no_recorded_eligible_observation"){return History{},errors.New("invalid historical outcome")}
  }
  if prior!=nil{
   p:=prior.HistoryRow
   if r.Revision<p.Revision{return History{},errors.New("history order invalid")}
   if r.Revision==p.Revision{
    if !observed||!observedOutcome(kind,p.Outcome)||r.Outcome==p.Outcome||!r.ActionAt.Equal(p.ActionAt)||!sameOptionalInt(r.BaselineGeneration,p.BaselineGeneration)||!sameOptionalInt(r.CatalogRevision,p.CatalogRevision)||r.ObservedAt.Before(*p.ObservedAt)||(r.ObservedAt.Equal(*p.ObservedAt)&&r.Outcome<=p.Outcome){return History{},errors.New("inconsistent action outcomes")}
   }
  }
  // Only two observed categories may exist for a revision. A third row,
  // including a non-adjacent duplicate, must never be accepted.
  if len(out.Rows)>=2&&out.Rows[len(out.Rows)-2].Revision==r.Revision{return History{},errors.New("duplicate action outcomes")}
  r.ActionAt=r.ActionAt.UTC();if r.ObservedAt!=nil{stamp:=r.ObservedAt.UTC();r.ObservedAt=&stamp}
  out.Rows=append(out.Rows,r);copyRow:=v;prior=&copyRow
 }
 out.RestartSummary=summarizeRestartHistory(out)
 if out.RestartSummary!=nil {
  inputs:=make([]restartknowledge.ActionObservation,0,len(out.Rows))
  for _,row:=range out.Rows { inputs=append(inputs,restartknowledge.ActionObservation{Revision:row.Revision,Outcome:row.Outcome,ObservedAt:row.ObservedAt}) }
  guidance:=restartknowledge.ReviewHistory(out.Enabled,inputs)
  out.RestartGuidance=&guidance
 }
 return out,nil
}
// ReadHistory deliberately selects only receipt-presence/equality flags;
// receipt IDs, actor names and raw reports never leave the database query.
func ReadHistory(ctx context.Context,db *sql.DB,device,kind string,key IncidentCursor)(History,error){
 if db==nil||!devicePattern.MatchString(device)||!validIncidentKey(kind,key){return History{},errors.New("invalid history scope")}
 ctx,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel()
 tx,e:=db.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelRepeatableRead,ReadOnly:true});if e!=nil{return History{},errors.New("history unavailable")};defer tx.Rollback()
 var allowed bool;if e=tx.QueryRowContext(ctx,authorizationSQL).Scan(&allowed);e!=nil||!allowed{return History{},errors.New("bound manager or technician login required")}
 var enabled bool;if e=tx.QueryRowContext(ctx,"SELECT enabled FROM nexvanta.endpoint WHERE tenant_id=nexvanta.session_tenant() AND device_id=$1::uuid",device).Scan(&enabled);e!=nil{return History{},errors.New("endpoint unavailable")}
 out,e:=readHistorySnapshot(ctx,tx,device,kind,key,enabled);if e!=nil{return History{},e}
 if tx.Commit()!=nil{return History{},errors.New("history snapshot unavailable")};return out,nil
}

// Caller must authorize the endpoint and hold a read-only repeatable-read transaction.
func readHistorySnapshot(ctx context.Context,tx *sql.Tx,device,kind string,key IncidentCursor,enabled bool)(History,error){
 result,e:=tx.QueryContext(ctx,historySQL,device,kind,key.Source,key.Issue);if e!=nil{return History{},errors.New("history unavailable")};defer result.Close()
 rows:=make([]historyEvidence,0,HistoryLimit)
 for result.Next(){
  if len(rows)>=HistoryLimit{return History{},errors.New("history limit exceeded")}
  var v historyEvidence;var gen,cat,eval sql.NullInt64;var stamp sql.NullTime
  if e=result.Scan(&v.Revision,&v.ActionAt,&gen,&cat,&v.Outcome,&stamp,&eval,&v.baseline,&v.evidence,&v.distinct);e!=nil{return History{},errors.New("invalid history row")}
  if gen.Valid{v.BaselineGeneration=&gen.Int64};if cat.Valid{v.CatalogRevision=&cat.Int64};if eval.Valid{v.EvaluationGeneration=&eval.Int64};if stamp.Valid{v.ObservedAt=&stamp.Time}
  rows=append(rows,v)
 }
 if result.Err()!=nil||result.Close()!=nil{return History{},errors.New("history read failed")}
 return makeHistory(device,kind,key,enabled,rows)
}
