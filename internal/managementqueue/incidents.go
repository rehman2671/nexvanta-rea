package managementqueue

import (
 "context"
 "database/sql"
 "errors"
 "regexp"
 "time"
)

const WarningLimit=8
var issuePattern=regexp.MustCompile(`^CVE-[0-9]{4}-[0-9]{4,}$`)
type IncidentCursor struct{Source string `json:"source_class"`;Issue string `json:"issue"`}
type Incident struct{
 IncidentCursor
 Stage string `json:"stage"`
 Revision int `json:"revision"`
 AssignmentActive bool `json:"assignment_active"`
 OpenedAt time.Time `json:"opened_at"`
 State string `json:"review_state"`
 Observation string `json:"current_observation"`
 Reassessment string `json:"reassessment"`
}
type IncidentPage struct{
 Device string `json:"device_id"`
 Kind string `json:"kind"`
 Enabled bool `json:"enabled"`
 Rows []Incident `json:"rows"`
 Next *IncidentCursor `json:"next_cursor,omitempty"`
 Limitation string `json:"limitation"`
}
func validIncidentKey(kind string,c IncidentCursor)bool{
 if c.Source!="native"&&c.Source!="synthetic"{return false}
 if kind=="security"{return len(c.Issue)<=32&&issuePattern.MatchString(c.Issue)}
 if kind!="reliability"{return false}
 switch c.Issue{case "EW-RESTART","EW-APP","EW-CPU","EW-RAM":return true};return false
}
func incidentAfter(a,b IncidentCursor)bool{return a.Source>b.Source||(a.Source==b.Source&&a.Issue>b.Issue)}
func validStage(v string)bool{switch v{case "proposed","acknowledged","assigned","investigating","awaiting_reassessment":return true};return false}
func validObservation(kind,v string)bool{
 if v=="unavailable"||v=="evidence_unavailable"{return true}
 if kind=="reliability"{return v=="present_at_evaluation"||v=="no_signal_at_evaluation_unverified"}
 return v=="potential_match_at_evaluation"||v=="no_current_match_unverified"
}
func validReassessment(kind,v string)bool{
 switch v{case "not_requested","evaluation_unavailable","awaiting_new_evaluation","evidence_unavailable":return true}
 if kind=="reliability"{switch v{case "legacy_baseline_unavailable","awaiting_post_action_evidence","awaiting_post_action_window","insufficient_post_action_coverage","signal_persists","no_current_signal_unverified":return true}}
 if kind=="security"{switch v{case "catalog_changed_review_required","awaiting_post_action_inventory","potential_match_persists","no_current_match_unverified":return true}}
 return false
}
func incidentSQL(kind string)string{
 switch kind{
 case "reliability":return `SELECT q.source_class,q.rule,q.stage,q.revision,q.assignment_active,q.opened_at,q.review_state,q.current_signal,q.reassessment FROM nexvanta.review_warning_incidents($1::uuid) q ORDER BY q.source_class,q.rule`
 case "security":return `SELECT q.source_class,q.cve,q.stage,q.revision,q.assignment_active,q.opened_at,q.review_state,q.current_match,q.reassessment FROM nexvanta.review_security_incidents($1::uuid,$2::text,$3::text) q ORDER BY q.source_class,q.cve`
 };return ""
}
func makeIncidentPage(device,kind string,enabled bool,cursor *IncidentCursor,rows []Incident)(IncidentPage,error){
 limit:=PageLimit;if kind=="reliability"{limit=WarningLimit}
 if !devicePattern.MatchString(device)||incidentSQL(kind)==""||len(rows)>limit||(cursor!=nil&&(kind!="security"||!validIncidentKey(kind,*cursor))){return IncidentPage{},errors.New("invalid incident page")}
 p:=IncidentPage{Device:device,Kind:kind,Enabled:enabled,Rows:make([]Incident,0,len(rows)),Limitation:"Retained incident records, not a complete list of current problems or confirmed vulnerabilities. No current signal or match does not verify repair. Pages are independent snapshots."}
 prior:=cursor
 for _,r:=range rows{
  if !validIncidentKey(kind,r.IncidentCursor)||(prior!=nil&&!incidentAfter(r.IncidentCursor,*prior))||!validStage(r.Stage)||r.Revision<0||r.Revision>32||r.OpenedAt.IsZero()||!validState(kind,r.State)||!validObservation(kind,r.Observation)||!validReassessment(kind,r.Reassessment){return IncidentPage{},errors.New("invalid incident row")}
  if (!enabled&&r.State!="device_disabled")||(enabled&&r.State=="device_disabled")||(r.State!="evaluated_recently"&&r.Observation!="unavailable")||(r.Stage!="awaiting_reassessment"&&r.Reassessment!="not_requested"){return IncidentPage{},errors.New("inconsistent incident row")}
  r.OpenedAt=r.OpenedAt.UTC();p.Rows=append(p.Rows,r);c:=r.IncidentCursor;prior=&c
 }
 if kind=="security"&&len(p.Rows)==PageLimit{c:=p.Rows[len(p.Rows)-1].IncidentCursor;p.Next=&c}
 return p,nil
}
// ReadIncidents reads retained incidents for one authorized endpoint.
// Unknown and cross-tenant endpoints intentionally have the same error.
func ReadIncidents(ctx context.Context,db *sql.DB,device,kind string,cursor *IncidentCursor)(IncidentPage,error){
 query:=incidentSQL(kind);if db==nil||query==""||!devicePattern.MatchString(device)||(cursor!=nil&&(kind!="security"||!validIncidentKey(kind,*cursor))){return IncidentPage{},errors.New("invalid investigation scope")}
 ctx,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel()
 tx,e:=db.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelRepeatableRead,ReadOnly:true});if e!=nil{return IncidentPage{},errors.New("investigation unavailable")};defer tx.Rollback()
 var allowed bool;if e=tx.QueryRowContext(ctx,authorizationSQL).Scan(&allowed);e!=nil||!allowed{return IncidentPage{},errors.New("bound manager or technician login required")}
 var enabled bool;if e=tx.QueryRowContext(ctx,"SELECT enabled FROM nexvanta.endpoint WHERE tenant_id=nexvanta.session_tenant() AND device_id=$1::uuid",device).Scan(&enabled);e!=nil{return IncidentPage{},errors.New("endpoint unavailable")}
 p,e:=readIncidentSnapshot(ctx,tx,device,kind,cursor,enabled);if e!=nil{return IncidentPage{},e}
 if tx.Commit()!=nil{return IncidentPage{},errors.New("investigation snapshot unavailable")};return p,nil
}

// Caller must authorize endpoint and hold a read-only repeatable-read transaction.
func readIncidentSnapshot(ctx context.Context,tx *sql.Tx,device,kind string,cursor *IncidentCursor,enabled bool)(IncidentPage,error){
 query:=incidentSQL(kind)
 args:=[]any{device};limit:=WarningLimit
 if kind=="security"{limit=PageLimit;var source,issue any;if cursor!=nil{source,issue=cursor.Source,cursor.Issue};args=append(args,source,issue)}
 result,e:=tx.QueryContext(ctx,query,args...);if e!=nil{return IncidentPage{},errors.New("investigation unavailable")};defer result.Close()
 rows:=make([]Incident,0,limit)
 for result.Next(){
  if len(rows)>=limit{return IncidentPage{},errors.New("incident limit exceeded")}
  var r Incident
  if e=result.Scan(&r.Source,&r.Issue,&r.Stage,&r.Revision,&r.AssignmentActive,&r.OpenedAt,&r.State,&r.Observation,&r.Reassessment);e!=nil{return IncidentPage{},errors.New("invalid incident row")}
  rows=append(rows,r)
 }
 if result.Err()!=nil||result.Close()!=nil{return IncidentPage{},errors.New("investigation read failed")}
 return makeIncidentPage(device,kind,enabled,cursor,rows)
}
