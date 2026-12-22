package selfhealth

import (
 "testing"
 "time"
)
func TestCorrelationOrdering(t *testing.T){
 n:=time.Now().UTC();var reg Registry
 reg.Expect(Notification,n);reg.Expect(HardwareSLA,n);reg.Expect(SecuritySLA,n)
 for j:=0;j<3;j++{finish(&reg,Persistence,Failed,n)}
 l,_,err:=Evaluate(Ledger{},reg.Report(n),"epoch");if err!=nil{t.Fatal(err)}
 n=n.Add(time.Second);reg.Stop(Notification)
 finish(&reg,HardwareSLA,Blocked,n);finish(&reg,HardwareSLA,Blocked,n)
 l,_,err=Evaluate(l,reg.Report(n),"epoch");if err!=nil{t.Fatal(err)}
 r:=Correlate(l,reg.Report(n),"epoch","completed")
 if len(r.Links)!=1||r.Links[0].Classification!="possible_downstream_effect"||len(r.Queue)!=3||r.Queue[0].Component!="persistence"||r.Queue[2].Component!="hardware_sla_worker"{t.Fatal(r)}
 if r=Correlate(l,reg.Report(n),"new","completed");len(r.Links)!=0||r.Queue[0].Classification!="retained_context"{t.Fatal(r)}
 if r=Correlate(l,reg.Report(n),"epoch","stale");r.Status!="scan_unavailable"||len(r.Links)!=0{t.Fatal(r)}
 finish(&reg,Persistence,OK,n)
 if r=Correlate(l,reg.Report(n),"epoch","completed");len(r.Links)!=0{t.Fatal(r)}
}
func TestCorrelationSameTimeAndWindow(t *testing.T){
 n:=time.Now().UTC();var reg Registry;reg.Expect(Notification,n)
 for j:=0;j<3;j++{finish(&reg,Persistence,Failed,n)};reg.Stop(Notification)
 l,_,err:=Evaluate(Ledger{},reg.Report(n),"epoch");if err!=nil{t.Fatal(err)}
 r:=Correlate(l,reg.Report(n),"epoch","completed")
 if len(r.Links)!=1||r.Links[0].Classification!="co_detected_order_unknown"{t.Fatal(r)}
 l.Active[0].OpenedAt=n.Add(-CorrelationWindow-time.Second)
 if r=Correlate(l,reg.Report(n),"epoch","completed");len(r.Links)!=0{t.Fatal(r)}
 l.Active[0].OpenedAt=n.Add(time.Second)
 if r=Correlate(l,reg.Report(n),"epoch","completed");r.Status!="invalid_evidence"{t.Fatal(r)}
}
