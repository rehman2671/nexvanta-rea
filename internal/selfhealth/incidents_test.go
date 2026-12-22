package selfhealth

import (
 "encoding/json"
 "testing"
 "time"
)
func finish(r *Registry,c Component,o Outcome,n time.Time){r.Begin(c,n);r.Finish(c,o,n,n)}
func TestIncidentLifecycleAndFreshRecovery(t *testing.T){
 n:=time.Now().UTC();var r Registry
 for j:=0;j<3;j++{finish(&r,Persistence,Failed,n)}
 l,changed,err:=Evaluate(Ledger{},r.Report(n),"epoch1")
 if err!=nil||!changed||len(l.Active)!=1||l.Active[0].Rule!="repeated_failure"{t.Fatal(l,changed,err)}
 old:=l
 if _,changed,err=Evaluate(l,r.Report(n),"epoch1");err!=nil||changed{t.Fatal(changed,err)}
 n=n.Add(time.Second);finish(&r,Persistence,OK,n)
 if _,changed,err=Evaluate(l,r.Report(n),"epoch1");err!=nil||changed{t.Fatal(changed,err)}
 n=n.Add(time.Second);finish(&r,Persistence,OK,n)
 l,changed,err=Evaluate(l,r.Report(n),"epoch1")
 if err!=nil||!changed||len(l.Active)!=0||len(l.History)!=1||l.History[0].RecoveredAt==nil||old.Active[0].RecoveredAt!=nil{t.Fatal(l,changed,err)}
}
func TestIncidentRestartAndUnconfigured(t *testing.T){
 n:=time.Now().UTC();var r Registry;r.Expect(Notification,n);r.Stop(Notification)
 l,_,err:=Evaluate(Ledger{},r.Report(n),"old");if err!=nil||len(l.Active)!=1{t.Fatal(l,err)}
 raw,err:=json.Marshal(l);if err!=nil{t.Fatal(err)}
 var restored Ledger;if err=json.Unmarshal(raw,&restored);err!=nil{t.Fatal(err)}
 var fresh Registry;n=n.Add(time.Second)
 if _,changed,err:=Evaluate(restored,fresh.Report(n),"new");err!=nil||changed{t.Fatal(changed,err)}
 fresh.Expect(Notification,n)
 finish(&fresh,Notification,Idle,n)
 if _,changed,err:=Evaluate(restored,fresh.Report(n),"new");err!=nil||changed{t.Fatal(changed,err)}
 n=n.Add(time.Second);finish(&fresh,Notification,Idle,n)
 l,changed,err:=Evaluate(restored,fresh.Report(n),"new");if err!=nil||!changed||len(l.Active)!=0||len(l.History)!=1{t.Fatal(l,changed,err)}
}
func TestIncidentStaleBlockedAndRejected(t *testing.T){
 n:=time.Now().UTC();var r Registry;r.Expect(HardwareSLA,n);r.Expect(Notification,n)
 finish(&r,HardwareSLA,Blocked,n);finish(&r,HardwareSLA,Blocked,n)
 for j:=0;j<5;j++{finish(&r,Ingestion,Rejected,n)}
 l,_,err:=Evaluate(Ledger{},r.Report(n.Add(11*time.Second)),"epoch")
 if err!=nil||len(l.Active)!=2||l.Active[0].Rule!="worker_stale"||l.Active[1].Rule!="repeated_blocked"{t.Fatal(l,err)}
}
func TestIncidentHistoryBound(t *testing.T){
 n:=time.Now().UTC();var r Registry;var l Ledger
 for j:=0;j<IncidentHistoryLimit+1;j++{
  for k:=0;k<3;k++{finish(&r,Persistence,Failed,n)}
  var err error;l,_,err=Evaluate(l,r.Report(n),"epoch");if err!=nil{t.Fatal(err)}
  n=n.Add(time.Second);finish(&r,Persistence,OK,n);finish(&r,Persistence,OK,n)
  l,_,err=Evaluate(l,r.Report(n),"epoch");if err!=nil{t.Fatal(err)}
  n=n.Add(time.Second)
 }
 if len(l.History)!=IncidentHistoryLimit||l.Evicted!=1||l.Sequence!=IncidentHistoryLimit+1{t.Fatal(l)}
}
