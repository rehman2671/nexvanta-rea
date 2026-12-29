package main

import (
 "context"
 "database/sql"
 "os"
 "strings"
 "testing"
 "time"
)

// Use the existing audited EW-RESTART lifecycle after the latest projection
// has been replaced with an empty bounded snapshot. The optional contract is
// installed inside a rollback-only transaction, never into the retained lab.
func testV2RestartBaselineContract(t *testing.T,ctx context.Context,owner *sql.DB,tenant,id string){
 t.Helper()
 raw,e:=os.ReadFile("../../db/lab/restart_baseline_contract.sql");if e!=nil{t.Fatal(e)}
 script:=string(raw)
 if strings.Count(script,"BEGIN;")!=1||strings.Count(script,"COMMIT;")!=1{t.Fatal("unexpected contract transaction boundary")}
 script=strings.Replace(strings.Replace(script,"BEGIN;","",1),"COMMIT;","",1)
 tx,e:=owner.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback()
 exec:=func(q string,args ...any){t.Helper();if _,e:=tx.ExecContext(ctx,q,args...);e!=nil{t.Fatal(e)}}
 exec(script)
 for _,role:=range []string{"nx_test_manager","nx_test_technician","nx_test_viewer","nx_test_worker","nx_test_diagnostics"}{
  var allowed bool
  if e:=tx.QueryRowContext(ctx,"SELECT has_function_privilege($1,'nexvanta.warning_restart_baseline_evidence(uuid,uuid,text)','EXECUTE')",role).Scan(&allowed);e!=nil||allowed!=(role=="nx_test_diagnostics"){t.Fatal("contract permission",role,allowed,e)}
 }
 var now time.Time;var ref V2EvidenceReference;var payload []byte
 if e:=tx.QueryRowContext(ctx,`SELECT clock_timestamp(),p.receipt_id::text,p.source,p.collected_at,p.accepted_at,b.payload
 FROM nexvanta.telemetry_projection p JOIN nexvanta.telemetry_inbox b ON (b.tenant_id,b.receipt_id)=(p.tenant_id,p.receipt_id)
 WHERE p.tenant_id=$1::uuid AND p.device_id=$2::uuid AND p.stream='system' AND p.source='synthetic_fixture'`,tenant,id).Scan(&now,&ref.ReceiptID,&ref.Source,&ref.CollectedAt,&ref.AcceptedAt,&payload);e!=nil{t.Fatal(e)}
 ref.Stream="system";ref.Coverage="bounded"
 d:=Device{ID:id};if e:=applyV2Evidence(&d,"synthetic",ref,payload);e!=nil{t.Fatal(e)}
 if len(d.Reliability.Snapshot.Events)!=0{t.Fatal("expected replaced current projection")}
 exec("SET LOCAL SESSION AUTHORIZATION nx_test_diagnostics")
 count:=func(tid,did,class string,want int){t.Helper();var n int
  if e:=tx.QueryRowContext(ctx,"SELECT count(*) FROM nexvanta.warning_restart_baseline_evidence($1::uuid,$2::uuid,$3::text)",tid,did,class).Scan(&n);e!=nil||n!=want{t.Fatal("baseline scope",class,n,want,e)}
 }
 count(tenant,id,"synthetic",1);count(tenant,id,"native",0);count(uuid(),id,"synthetic",0);count(tenant,uuid(),"synthetic",0)
 refs:=[]V2EvidenceReference{ref}
 maintenance,e:=readV2Maintenance(ctx,tx,tenant,"synthetic",d,now,makeEarlyWarningReport(d,now),refs);if e!=nil{t.Fatal(e)}
 var action *V2MaintenanceReassessment
 for i:=range maintenance{if maintenance[i].Rule=="EW-RESTART"{action=&maintenance[i];break}}
 if action==nil||action.BaselineReceipt==ref.ReceiptID||action.Outcome!="awaiting_post_action_window"{t.Fatal("unexpected action",maintenance)}
 report:=makeUnifiedDiagnostics(d,now)
 r,e:=readV2RestartSignatures(ctx,tx,tenant,"synthetic",d,now,refs,maintenance,report.RestartInvestigation)
 if e!=nil||r==nil||r.Revision!=action.Revision||r.Status!="awaiting_eligible_comparison"||len(r.Baseline)!=1||r.Baseline[0].Code!=159||len(r.Matches)!=0{t.Fatal("historical signature reconstruction",r,e)}
 exec("RESET SESSION AUTHORIZATION")
 exec("UPDATE nexvanta.endpoint SET enabled=false WHERE tenant_id=$1::uuid AND device_id=$2::uuid",tenant,id)
 exec("SET LOCAL SESSION AUTHORIZATION nx_test_diagnostics")
 count(tenant,id,"synthetic",0)
 t.Log("V2_RESTART_BASELINE_CONTRACT immutable_receipt=true source_scope=true tenant_scope=true role_grants=true disabled=true pending_window=true rollback=true")
}
