package main

import (
 "context"
 "database/sql"
 "net/url"
 "os"
 "testing"
 "time"
)

func TestPostgresV2PeerCorrelation(t *testing.T){
 raw:=os.Getenv("NEXVANTA_TEST_PG_DSN")
 if raw==""{t.Skip("disposable PostgreSQL not configured")}
 u,e:=url.Parse(raw)
 if e!=nil || u.Scheme!="postgres" || u.Hostname()!="127.0.0.1" || u.Path!="/nexvanta_test"{t.Fatal("disposable database required")}
 owner,e:=sql.Open("postgres",raw);if e!=nil{t.Fatal(e)};defer owner.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second);defer cancel()
 // Reuse actual prior evaluator/maintenance fixtures. All additional rows and
 // clock/report mutations are rollback-only, not native endpoint evidence.
 tx,e:=owner.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback()
 exec:=func(query string,args ...any){t.Helper();if _,e:=tx.ExecContext(ctx,query,args...);e!=nil{t.Fatal(e)}}
 var histTenant,histID,cve,liveTenant,liveID,warningTenant,warningID string
 if e=tx.QueryRowContext(ctx,"SELECT tenant_id::text,device_id::text,cve FROM nexvanta.security_incident WHERE stage='awaiting_reassessment'").Scan(&histTenant,&histID,&cve);e!=nil{t.Fatal(e)}
 if e=tx.QueryRowContext(ctx,"SELECT tenant_id::text,device_id::text FROM nexvanta.security_incident WHERE stage='acknowledged'").Scan(&liveTenant,&liveID);e!=nil{t.Fatal(e)}
 if e=tx.QueryRowContext(ctx,"SELECT tenant_id::text,device_id::text FROM nexvanta.warning_incident WHERE rule='EW-RESTART' AND source_class='synthetic'").Scan(&warningTenant,&warningID);e!=nil{t.Fatal(e)}
 as:=func(role string,fn func()){t.Helper();switch role{case "manager","technician","viewer","unbound":default:t.Fatal("unknown fixture role")}
  exec("SET LOCAL SESSION AUTHORIZATION nx_test_"+role);fn();exec("RESET SESSION AUTHORIZATION")
 }
 bind:=func(tenant string){t.Helper();exec("UPDATE nexvanta.tenant_principal SET tenant_id=$1,enabled=true WHERE role_name IN ('nx_test_manager','nx_test_technician')",tenant)}
 add:=func(tenant string,enabled bool)string{t.Helper();id:=uuid();exec("INSERT INTO nexvanta.endpoint(tenant_id,device_id,enabled) VALUES($1,$2,$3)",tenant,id,enabled);return id}
 type counts struct{ Registered,Disabled,Positive,WithoutPositive,Unavailable,Historical,Actions,Persisted,Absent int }
 read:=func(role,target,kind,class,issue string,want counts){t.Helper();as(role,func(){
  var status string;var at time.Time;var lower int;var got counts
  e:=tx.QueryRowContext(ctx,"SELECT * FROM nexvanta.review_peer_issues($1,$2,$3,$4)",target,kind,class,issue).Scan(&status,&at,&lower,&got.Registered,&got.Disabled,&got.Positive,&got.WithoutPositive,&got.Unavailable,&got.Historical,&got.Actions,&got.Persisted,&got.Absent)
  if e!=nil || status!="bounded_peer_review" || at.IsZero() || lower!=want.Registered || got!=want || got.Registered!=got.Disabled+got.Positive+got.WithoutPositive+got.Unavailable{t.Fatal("peer result",got,want,status,e)}
 })}
 none:=func(target,kind,class,issue string){t.Helper();as("manager",func(){var n int
  if e:=tx.QueryRowContext(ctx,"SELECT count(*) FROM nexvanta.review_peer_issues($1,$2,$3,$4)",target,kind,class,issue).Scan(&n);e!=nil || n!=0{t.Fatal("unauthorized/invalid scope",n,e)}
 })}
 // Historical outcomes overlap: two categories on ONE disabled peer.
 bind(histTenant)
 anchor:=add(histTenant,true);_ = add(histTenant,true)
 read("manager",anchor,"security","synthetic",cve,counts{Registered:2,Disabled:1,Unavailable:1,Historical:1,Actions:1,Persisted:1,Absent:1})
 read("technician",anchor,"security","native",cve,counts{Registered:2,Disabled:1,Unavailable:1})
 read("manager",histID,"security","synthetic",cve,counts{Registered:2,Unavailable:2})
 as("manager",func(){
  v,e:=readV2IssueAssistantSnapshot(ctx,tx,histID,"security","synthetic",cve)
  if e!=nil || v.TargetState!="device_disabled" || v.RootCause!="unknown" || v.HistoricalActions!=1 || v.PersistenceObservations!=1 || v.UnverifiedAbsenceObservations!=1 || v.Peers==nil || v.Peers.Registered!=2 || v.Peers.Unavailable!=2{t.Fatal("disabled historical assistant",v,e)}
  v,e=readV2IssueAssistantSnapshot(ctx,tx,anchor,"security","synthetic",cve)
  if e!=nil || v.TargetState!="no_retained_incident" || v.Peers==nil || v.Peers.Persisted!=1 || v.Peers.Absent!=1 || v.Peers.Historical!=1{t.Fatal("peer knowledge assistant",v,e)}
  if _,e=readV2IssueAssistantSnapshot(ctx,tx,liveID,"security","synthetic",cve);e==nil{t.Fatal("foreign tenant assistant allowed")}
 })
 none(liveID,"security","synthetic",cve);none(anchor,"security","synthetic","invalid");none(anchor,"reliability","synthetic",cve)
 // Actual prior qualifying security report, refresh timestamp for fixture.
 bind(liveTenant);anchor=add(liveTenant,true);_ = add(liveTenant,false);_ = add(liveTenant,true)
 exec("UPDATE nexvanta.security_report SET evaluated_at=clock_timestamp() WHERE tenant_id=$1 AND device_id=$2",liveTenant,liveID)
 read("manager",anchor,"security","synthetic",cve,counts{Registered:3,Disabled:1,Positive:1,Unavailable:1,Historical:1})
 as("technician",func(){
  v,e:=readV2IssueAssistantSnapshot(ctx,tx,liveID,"security","synthetic",cve)
  if e!=nil || v.TargetState!="evaluated_recently" || v.CurrentObservation!="potential_match_at_evaluation" || v.RootCause!="unknown"{t.Fatal("current target assistant",v,e)}
 })
 exec("UPDATE nexvanta.security_report SET evaluated_at=clock_timestamp()-interval '61 seconds' WHERE tenant_id=$1 AND device_id=$2",liveTenant,liveID)
 read("manager",anchor,"security","synthetic",cve,counts{Registered:3,Disabled:1,Unavailable:2,Historical:1})
 exec("UPDATE nexvanta.security_report SET evaluated_at=clock_timestamp() WHERE tenant_id=$1 AND device_id=$2",liveTenant,liveID)
 exec("UPDATE nexvanta.security_work SET generation=generation+1 WHERE tenant_id=$1 AND device_id=$2",liveTenant,liveID)
 read("manager",anchor,"security","synthetic",cve,counts{Registered:3,Disabled:1,Unavailable:2,Historical:1})
 exec("UPDATE nexvanta.security_work SET generation=completed_generation,completed_revision=0 WHERE tenant_id=$1 AND device_id=$2",liveTenant,liveID)
 read("manager",anchor,"security","synthetic",cve,counts{Registered:3,Disabled:1,Unavailable:2,Historical:1})
 exec("UPDATE nexvanta.security_work SET completed_revision=(SELECT revision FROM nexvanta.security_catalog_head WHERE tenant_id=$1 AND source='synthetic_fixture') WHERE tenant_id=$1 AND device_id=$2",liveTenant,liveID)
 exec("UPDATE nexvanta.security_report SET report=jsonb_set(jsonb_set(report,'{status}',to_jsonb('no_exact_mapping_match'::text)),'{priorities}','[]'::jsonb) WHERE tenant_id=$1 AND device_id=$2",liveTenant,liveID)
 read("manager",anchor,"security","synthetic",cve,counts{Registered:3,Disabled:1,WithoutPositive:1,Unavailable:1,Historical:1})
 // Simulate a current reliability report using the stored opening signal;
 // independent history counts are from the prior real audited workflow.
 bind(warningTenant);anchor=add(warningTenant,true)
 read("manager",anchor,"reliability","synthetic","EW-RESTART",counts{Registered:1,Disabled:1,Historical:1,Actions:1})
 exec("UPDATE nexvanta.endpoint SET enabled=true WHERE tenant_id=$1 AND device_id=$2",warningTenant,warningID)
 exec("UPDATE nexvanta.diagnostic_work SET completed_generation=generation,attempts=0,lease_token=NULL,lease_until=NULL,leased_generation=NULL WHERE tenant_id=$1 AND device_id=$2 AND source_class='synthetic'",warningTenant,warningID)
 exec("UPDATE nexvanta.diagnostic_report r SET generation=w.generation,evaluated_at=clock_timestamp(),report=jsonb_set(r.report,'{early_warnings,current_signals}',jsonb_build_array(i.opening_signal)) FROM nexvanta.diagnostic_work w,nexvanta.warning_incident i WHERE r.tenant_id=$1 AND r.device_id=$2 AND r.source_class='synthetic' AND (w.tenant_id,w.device_id,w.source_class)=(r.tenant_id,r.device_id,r.source_class) AND (i.tenant_id,i.device_id,i.source_class,i.rule)=(r.tenant_id,r.device_id,r.source_class,'EW-RESTART')",warningTenant,warningID)
 read("manager",anchor,"reliability","synthetic","EW-RESTART",counts{Registered:1,Positive:1,Historical:1,Actions:1})
 read("manager",anchor,"reliability","native","EW-RESTART",counts{Registered:1,Unavailable:1})
 exec("INSERT INTO nexvanta.endpoint(tenant_id,device_id) SELECT $1,gen_random_uuid() FROM generate_series(1,256)",warningTenant)
 as("manager",func(){
  var status string;var lower int;var withheld bool
  if e:=tx.QueryRowContext(ctx,"SELECT status,registered_lower_bound,registered_peers IS NULL AND positive_peers IS NULL AND historical_incident_peers IS NULL AND unavailable_peers IS NULL FROM nexvanta.review_peer_issues($1,'reliability','synthetic','EW-RESTART')",anchor).Scan(&status,&lower,&withheld);e!=nil || status!="scan_limit_exceeded" || lower!=257 || !withheld{t.Fatal("overflow",status,lower,withheld,e)}
 })
 as("manager",func(){
  v,e:=readV2IssueAssistantSnapshot(ctx,tx,anchor,"reliability","synthetic","EW-RESTART")
  if e!=nil || v.Peers!=nil || v.PeerStatus!="scan_limit_exceeded" || v.PeerLowerBound!=257{t.Fatal("assistant partial context",v,e)}
 })
 exec("UPDATE nexvanta.tenant_principal SET enabled=false WHERE role_name='nx_test_manager'")
 none(anchor,"reliability","synthetic","EW-RESTART")
 t.Log("V2_PEER_CORRELATION distinct_history=true overlapping_outcomes=true current_partition=true stale_and_dirty_blocked=true catalog_fenced=true target_excluded=true tenant_source_isolation=true overflow_suppressed=true rollback=true")
}
