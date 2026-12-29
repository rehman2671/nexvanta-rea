package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "net/url"
 "os"
 "testing"
 "time"

 "eop.local/s1lab/internal/storage"
 "eop.local/s1lab/internal/worker"
)

func TestPostgresV2DurableEvaluation(t *testing.T){
 raw:=os.Getenv("NEXVANTA_TEST_PG_DSN")
 if raw==""{t.Skip("disposable PostgreSQL not configured")}
 u,e:=url.Parse(raw)
 if e!=nil || u.Scheme!="postgres" || u.Hostname()!="127.0.0.1" || u.Path!="/nexvanta_test"{t.Fatal("disposable database required")}
 owner,e:=sql.Open("postgres",raw);if e!=nil{t.Fatal(e)};defer owner.Close()
 open:=func(name,pw string)*sql.DB{t.Helper();v:=*u;v.User=url.UserPassword(name,pw);db,e:=sql.Open("postgres",v.String());if e!=nil{t.Fatal(e)};t.Cleanup(func(){db.Close()});return db}
 eval:=open("nx_test_evaluator","disposable-evaluator-only")
 diag:=open("nx_test_diagnostics","disposable-diagnostics-only")
 wdb:=open("nx_test_worker","disposable-worker-only")
 ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second);defer cancel()
 if e=evaluatorDBAllowed(ctx,eval);e!=nil{t.Fatal(e)}
 if evaluatorDBAllowed(ctx,diag)==nil || evaluatorDBAllowed(ctx,owner)==nil{t.Fatal("wrong role accepted")}
 if _,e=diag.ExecContext(ctx,"SELECT * FROM nexvanta.claim_diagnostic()");e==nil{t.Fatal("read-only diagnostics can claim")}
 if _,e=eval.ExecContext(ctx,"SELECT report FROM nexvanta.diagnostic_report");e==nil{t.Fatal("direct report table access allowed")}
 q:=worker.Queue{DB:wdb}
 s,e:=q.Stats(ctx);if e!=nil || s.Pending!=0 || s.Leased!=0{t.Fatal("prior telemetry queue not drained")}
 tenant,id:=uuid(),uuid()
 if _,e=owner.ExecContext(ctx,"INSERT INTO nexvanta.tenant(tenant_id) VALUES($1)",tenant);e!=nil{t.Fatal(e)}
 if _,e=owner.ExecContext(ctx,"INSERT INTO nexvanta.endpoint(tenant_id,device_id) VALUES($1,$2)",tenant,id);e!=nil{t.Fatal(e)}
 n:=time.Now().UTC().Truncate(time.Microsecond)
 f:=earlyWarningFixture(n,id)
 // Retain one known numeric code for the immutable restart baseline regression.
 code:=uint32(159)
 f.Reliability.Snapshot.Events[len(f.Reliability.Snapshot.Events)-1].Bugcheck=&code
 in:=storage.PostgresInbox{DB:owner}
 submit:=func(stream string,body any){
  t.Helper();b,e:=json.Marshal(body);if e!=nil{t.Fatal(e)}
  if _,e=in.Accept(ctx,storage.Identity{TenantID:tenant,DeviceID:id},storage.Submission{ID:uuid(),Stream:stream,CollectedAt:n,Payload:b});e!=nil{t.Fatal(e)}
  if ok,e:=q.Step(ctx);e!=nil || !ok{t.Fatal("telemetry worker failed",e)}
 }
 sys:=sharedEvents(sourceFixture,f.Reliability.Snapshot.Events,false)
 submit("system",sys)
 submit("application",sharedEvents(sourceFixture,f.Application.Snapshot.Events,false))
 submit("performance",sharedPerformance(sourceFixture,f.Performance.Snapshot.Samples))
 // Existing fixture backlog is intentionally preserved. Move only this
 // synthetic item to the front to make the lease assertions deterministic.
 prioritize:=func(){t.Helper();if _,e=owner.ExecContext(ctx,"UPDATE nexvanta.diagnostic_work SET changed_at='2000-01-01T00:00:00Z' WHERE tenant_id=$1",tenant);e!=nil{t.Fatal(e)}}
 claim:=func()diagnosticLease{t.Helper();prioritize();j,ok,e:=claimDiagnostic(ctx,eval);if e!=nil || !ok || j.Tenant!=tenant || j.Device!=id || j.Class!="synthetic"{t.Fatal("claim failed",e)};return j}
 count:=func(table string,want int){t.Helper();var got int
  // Only fixed test-controlled table names.
  if e=owner.QueryRowContext(ctx,"SELECT count(*) FROM nexvanta."+table+" WHERE tenant_id=$1",tenant).Scan(&got);e!=nil || got!=want{t.Fatal(table,got,want,e)}
 }
 report:=func(j diagnosticLease)V2DiagnosticReport{t.Helper();r,e:=readV2Diagnostics(ctx,eval,j.Tenant,j.Device,j.Class);if e!=nil{t.Fatal(e)};return r}
 first:=claim()
 if first.Generation!=3{t.Fatal("unexpected coalesced generation",first.Generation)}
 old:=report(first)
 if len(old.EarlyWarnings.Signals)!=4{t.Fatal("fixture signals missing")}
 submit("system",sys)
 if ok,e:=finishDiagnostic(ctx,eval,first,old);e!=nil || ok{t.Fatal("stale report published",e)}
 count("diagnostic_report",0);count("warning_outbox",0)
 j:=claim()
 if j.Generation!=4{t.Fatal("dirty generation lost")}
 if _,e=owner.ExecContext(ctx,"UPDATE nexvanta.diagnostic_work SET lease_until=clock_timestamp()-interval '1 second' WHERE tenant_id=$1",tenant);e!=nil{t.Fatal(e)}
 recovered:=claim()
 if recovered.Token==j.Token || recovered.Generation!=j.Generation{t.Fatal("lease recovery mismatch")}
 r:=report(recovered)
 if ok,e:=finishDiagnostic(ctx,eval,j,r);e!=nil || ok{t.Fatal("expired token accepted",e)}
 if ok,e:=finishDiagnostic(ctx,eval,recovered,r);e!=nil || !ok{t.Fatal("valid report failed",e)}
 if ok,e:=finishDiagnostic(ctx,eval,recovered,r);e!=nil || ok{t.Fatal("double finish accepted",e)}
 count("diagnostic_report",1);count("warning_incident",4);count("warning_outbox",4)
 submit("system",sys);prioritize()
 if ok,e:=evaluateDiagnostic(ctx,eval);e!=nil || !ok{t.Fatal("evaluation repeat failed",e)}
 count("diagnostic_report",1);count("warning_incident",4);count("warning_outbox",4)
 var generation,completed int64
 if e=owner.QueryRowContext(ctx,"SELECT generation,completed_generation FROM nexvanta.diagnostic_work WHERE tenant_id=$1",tenant).Scan(&generation,&completed);e!=nil || generation!=5 || completed!=generation{t.Fatal("completion mismatch",e)}
 if _,e=owner.ExecContext(ctx,"UPDATE nexvanta.endpoint SET enabled=false WHERE tenant_id=$1 AND device_id=$2",tenant,id);e!=nil{t.Fatal(e)}
 prioritize()
 if ok,e:=evaluateDiagnostic(ctx,eval);e!=nil || !ok{t.Fatal("disabled evaluation failed",e)}
 var status string
 if e=owner.QueryRowContext(ctx,"SELECT report#>>'{diagnostics,status}' FROM nexvanta.diagnostic_report WHERE tenant_id=$1",tenant).Scan(&status);e!=nil || status!="device_disabled"{t.Fatal("disabled report mismatch",e)}
 count("warning_incident",4);count("warning_outbox",4)
 t.Log("V2_DURABLE_EVALUATION coalesced=true stale_fenced=true lease_recovery=true persisted=true incidents=4 outbox=4 duplicate_suppressed=true disabled=true")
}
