package main

import (
 "context"
 "database/sql"
 "net/url"
 "os"
 "testing"
 "time"

 "eop.local/s1lab/internal/storage"
 "eop.local/s1lab/internal/worker"
)

func TestPostgresV2ManagerLifecycle(t *testing.T){
 raw:=os.Getenv("NEXVANTA_TEST_PG_DSN")
 if raw==""{t.Skip("disposable PostgreSQL not configured")}
 u,e:=url.Parse(raw)
 if e!=nil || u.Scheme!="postgres" || u.Hostname()!="127.0.0.1" || u.Path!="/nexvanta_test"{t.Fatal("disposable database required")}
 owner,e:=sql.Open("postgres",raw);if e!=nil{t.Fatal(e)};defer owner.Close()
 open:=func(name,pw string)*sql.DB{t.Helper();v:=*u;v.User=url.UserPassword(name,pw);db,e:=sql.Open("postgres",v.String());if e!=nil{t.Fatal(e)};t.Cleanup(func(){db.Close()});return db}
 eval:=open("nx_test_evaluator","disposable-evaluator-only")
 wdb:=open("nx_test_worker","disposable-worker-only")
 ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second);defer cancel()
 exec:=func(query string,args ...any){t.Helper();if _,e:=owner.ExecContext(ctx,query,args...);e!=nil{t.Fatal(e)}}
 var tenant,id string
 if e=owner.QueryRowContext(ctx,"SELECT tenant_id::text,device_id::text FROM nexvanta.warning_incident WHERE rule='EW-RESTART' AND source_class='synthetic'").Scan(&tenant,&id);e!=nil{t.Fatal(e)}
 // Fixed fixture roles; SET LOCAL SESSION AUTHORIZATION is transaction-bound.
 as:=func(role string,fn func(*sql.Tx)){t.Helper()
  tx,e:=owner.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback()
  switch role{case "manager","technician","viewer","unbound":default:t.Fatal("unknown test role")}
  if _,e=tx.ExecContext(ctx,"SET LOCAL SESSION AUTHORIZATION nx_test_"+role);e!=nil{t.Fatal(e)}
  fn(tx)
  if e=tx.Commit();e!=nil{t.Fatal(e)}
 }
 review:=func(role,want string){t.Helper();as(role,func(tx *sql.Tx){
  var state string
  if e:=tx.QueryRowContext(ctx,"SELECT review_state FROM nexvanta.review_diagnostic_queue(NULL,NULL)").Scan(&state);e!=nil || state!=want{t.Fatal("queue review",state,want,e)}
 })}
 transition:=func(role,action string,rev int,assignee any,want bool){t.Helper();as(role,func(tx *sql.Tx){
  var ok bool
  if e:=tx.QueryRowContext(ctx,"SELECT nexvanta.transition_warning($1::uuid,'synthetic','EW-RESTART',$2,$3,$4::name)",id,rev,action,assignee).Scan(&ok);e!=nil || ok!=want{t.Fatal("transition",action,ok,want,e)}
 })}
 incident:=func(wantStage,wantReassessment string){t.Helper();as("manager",func(tx *sql.Tx){
  var stage,reassessment string
  if e:=tx.QueryRowContext(ctx,"SELECT stage,reassessment FROM nexvanta.review_warning_incidents($1) WHERE rule='EW-RESTART'",id).Scan(&stage,&reassessment);e!=nil || stage!=wantStage || reassessment!=wantReassessment{t.Fatal(stage,reassessment,wantStage,wantReassessment,e)}
 })}
 // Before binding to fixture tenant, existing technician must see nothing.
 as("technician",func(tx *sql.Tx){
  var count int
  if e:=tx.QueryRowContext(ctx,"SELECT count(*) FROM nexvanta.review_warning_incidents($1)",id).Scan(&count);e!=nil || count!=0{t.Fatal("cross tenant read",e)}
 })
 transition("technician","start",0,nil,false)
 // Restore original principal bindings before backup drill. Historical assignee
 // remains recorded but no longer authorizes actions after binding changes.
 exec("UPDATE nexvanta.tenant_principal SET tenant_id=$1,enabled=true WHERE role_name IN ('nx_test_manager','nx_test_technician')",tenant)
 exec("UPDATE nexvanta.endpoint SET enabled=true WHERE tenant_id=$1 AND device_id=$2",tenant,id)
 prioritize:=func(){exec("UPDATE nexvanta.diagnostic_work SET changed_at='2000-01-01T00:00:00Z' WHERE tenant_id=$1",tenant)}
 evaluate:=func(){t.Helper();prioritize();if ok,e:=evaluateDiagnostic(ctx,eval);e!=nil || !ok{t.Fatal("evaluation failed",e)}}
 review("manager","evaluation_pending");evaluate();review("manager","evaluated_recently")
 transition("technician","start",0,nil,false)
 transition("manager","acknowledge",0,nil,true)
 transition("manager","acknowledge",0,nil,false)
 transition("manager","assign",1,"nx_test_viewer",false)
 transition("manager","assign",1,"nx_test_technician",true)
 transition("technician","start",2,nil,true)
 transition("technician","record_action",3,nil,true)
 incident("awaiting_reassessment","evaluation_unavailable")
 evaluate()
 incident("awaiting_reassessment","awaiting_post_action_evidence")
 // A fresh, bounded post-action system snapshot does not prove resolution.
 in:=storage.PostgresInbox{DB:owner}
 at:=time.Now().UTC().Truncate(time.Microsecond)
 if _,e=in.Accept(ctx,storage.Identity{TenantID:tenant,DeviceID:id},storage.Submission{ID:uuid(),Stream:"system",CollectedAt:at,Payload:[]byte(`{"source":"synthetic_fixture","events":[],"truncated":false}`)});e!=nil{t.Fatal(e)}
 q:=worker.Queue{DB:wdb}
 if ok,e:=q.Step(ctx);e!=nil || !ok{t.Fatal("worker failed",e)}
 evaluate()
 incident("awaiting_reassessment","awaiting_post_action_window")
 t.Run("restart_baseline_contract",func(t *testing.T){testV2RestartBaselineContract(t,ctx,owner,tenant,id)})
 as("manager",func(tx *sql.Tx){
  var outcome string;var count int
  if e:=tx.QueryRowContext(ctx,"SELECT outcome FROM nexvanta.review_incident_knowledge($1,'reliability','synthetic','EW-RESTART')",id).Scan(&outcome);e!=nil || outcome!="no_recorded_eligible_observation"{t.Fatal("premature knowledge outcome",outcome,e)}
  if e:=tx.QueryRowContext(ctx,"SELECT count(*) FROM nexvanta.review_incident_knowledge($1,'reliability','native','EW-RESTART')",id).Scan(&count);e!=nil || count!=0{t.Fatal("history source mixed",e)}
 })
 // Exercise the positive persistence gate using a rollback-only simulated
 // elapsed-time fixture, not an actual 48-hour observation or operator action.
 func(){
  tx,e:=owner.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback()
  var oldAction time.Time
  if e=tx.QueryRowContext(ctx,"UPDATE nexvanta.warning_incident SET action_at=action_at-interval '49 hours' WHERE tenant_id=$1 AND rule='EW-RESTART' RETURNING action_at",tenant).Scan(&oldAction);e!=nil{t.Fatal(e)}
  if _,e=tx.ExecContext(ctx,"UPDATE nexvanta.warning_workflow_audit SET changed_at=$2 WHERE tenant_id=$1 AND rule='EW-RESTART' AND action='record_action'",tenant,oldAction);e!=nil{t.Fatal(e)}
  // Simulate the already-computed S6 full-window outcome in the trusted
  // report. The real evaluator's full-window semantics are unit tested.
  patch:="UPDATE nexvanta.diagnostic_report SET report=jsonb_set(jsonb_set(report,'{maintenance_reassessment,0,action_at}',to_jsonb($2::timestamptz)),'{maintenance_reassessment,0,outcome}',to_jsonb('no_current_signal_unverified'::text)) WHERE tenant_id=$1"
  for i:=0;i<2;i++{if _,e=tx.ExecContext(ctx,patch,tenant,oldAction);e!=nil{t.Fatal(e)}}
  var count int
  if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM nexvanta.warning_action_observation WHERE tenant_id=$1 AND outcome='no_current_signal_unverified'",tenant).Scan(&count);e!=nil || count!=1{t.Fatal("simulated historical capture",count,e)}
 }()
 t.Log("V2_WARNING_KNOWLEDGE premature_blocked=true simulated_capture=true deduplicated=true rollback=true")
 as("manager",func(tx *sql.Tx){
  var count int
  if e:=tx.QueryRowContext(ctx,"SELECT count(*) FROM nexvanta.warning_workflow_audit").Scan(&count);e!=nil || count!=4{t.Fatal("audit mismatch",e)}
  if e:=tx.QueryRowContext(ctx,"SELECT count(*) FROM nexvanta.warning_workflow_audit WHERE action=\x27record_action\x27 AND baseline_receipt IS NOT NULL AND baseline_generation IS NOT NULL").Scan(&count);e!=nil || count!=1{t.Fatal("action baseline missing",e)}
 })
 // Simulate elapsed time without waiting. Refresh exactly once; exhausted
 // generations remain visible until new evidence or explicit operator action.
 exec("UPDATE nexvanta.diagnostic_report SET evaluated_at=clock_timestamp()-interval '61 seconds' WHERE tenant_id=$1",tenant)
 review("manager","report_stale")
 var refreshed int
 if e=eval.QueryRowContext(ctx,"SELECT nexvanta.refresh_diagnostics()").Scan(&refreshed);e!=nil || refreshed!=1{t.Fatal("refresh failed",refreshed,e)}
 if e=eval.QueryRowContext(ctx,"SELECT nexvanta.refresh_diagnostics()").Scan(&refreshed);e!=nil || refreshed!=0{t.Fatal("duplicate refresh",refreshed,e)}
 review("manager","evaluation_pending")
 exec("UPDATE nexvanta.diagnostic_work SET attempts=3 WHERE tenant_id=$1",tenant)
 review("manager","evaluation_exhausted")
 exec("UPDATE nexvanta.endpoint SET enabled=false WHERE tenant_id=$1 AND device_id=$2",tenant,id)
 review("manager","device_disabled")
 transition("technician","resume",4,nil,false)
 evaluate()
 exec("UPDATE nexvanta.tenant_principal SET tenant_id='00000000-0000-0000-0000-000000000081',enabled=false WHERE role_name='nx_test_manager'")
 exec("UPDATE nexvanta.tenant_principal SET tenant_id='00000000-0000-0000-0000-000000000082' WHERE role_name='nx_test_technician'")
 as("technician",func(tx *sql.Tx){
  var count int
  if e:=tx.QueryRowContext(ctx,"SELECT count(*) FROM nexvanta.review_warning_incidents($1)",id).Scan(&count);e!=nil || count!=0{t.Fatal("revoked binding retained",e)}
 })
 var count int
 if e=owner.QueryRowContext(ctx,"SELECT count(*) FROM nexvanta.warning_outbox WHERE tenant_id=$1",tenant).Scan(&count);e!=nil || count!=4{t.Fatal("duplicate outbox",e)}
 t.Log("V2_MANAGER_LIFECYCLE tenant_scope=true revision_fenced=true audit=4 assignment=true post_action_window_gate=true baseline_audit=true refresh=true exhausted_visible=true disabled=true")
 t.Run("management_queue",func(t *testing.T){testManagementQueuePostgres(t,owner,u)})
}
