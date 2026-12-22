package selfhealth
import("testing";"time")
func TestPreventiveRepeatAndEffectiveness(t *testing.T){
 n:=time.Date(2026,12,10,12,0,0,0,time.UTC)
 r:=preventiveRisk(n,10,200,"latency_growth")
 l,_,e:=OpenPreventive(PreventiveLedger{},r);if e!=nil{t.Fatal(e)}
 l,e=ApplyPreventive(l,1,PreventiveAction{1,"assign","ops"},r);if e!=nil{t.Fatal(e)}
 l,e=ApplyPreventive(l,1,PreventiveAction{2,"record_action",""},r);if e!=nil{t.Fatal(e)}
 if _,e=ApplyPreventive(l,1,PreventiveAction{3,"retry_action",""},r);e==nil{t.Fatal("premature repeat")}
 for rev:=uint64(3);rev<5;rev++{
  n=n.Add(4*time.Minute);r=preventiveRisk(n,200,200,"no_qualifying_growth")
  old:=l;l,e=ApplyPreventive(l,1,PreventiveAction{rev,"retry_action",""},r);if e!=nil||len(l.Active[0].Attempts)!=int(rev-2)||len(old.Active[0].Attempts)!=int(rev-3){t.Fatal(l,e)}
 }
 n=n.Add(4*time.Minute);r=preventiveRisk(n,200,200,"no_qualifying_growth")
 if _,e=ApplyPreventive(l,1,PreventiveAction{5,"retry_action",""},r);e==nil{t.Fatal("unbounded repeats")}
 r=preventiveRisk(n,10,10,"no_qualifying_growth")
 l,e=ApplyPreventive(l,1,PreventiveAction{5,"close",""},r);if e!=nil||!validPreventive(l,n)||len(l.History)!=1||len(l.History[0].Attempts)!=3{t.Fatal(l,e)}
 rows:=PreventiveEffectivenessReport(l);if len(rows)!=1||rows[0].PersistentRiskAttempts!=2||rows[0].BaselineRestoredAttempts!=1{t.Fatal(rows)}
}
func TestPreventiveEscalationMarker(t *testing.T){
 n:=time.Date(2026,12,10,12,0,0,0,time.UTC)
 l,_,e:=OpenPreventive(PreventiveLedger{},preventiveRisk(n,10,200,"latency_growth"));if e!=nil{t.Fatal(e)}
 if _,ok:=MarkPreventiveEscalated(l,1,n.Add(PreventiveDue-time.Second));ok{t.Fatal("early")}
 next,ok:=MarkPreventiveEscalated(l,1,n.Add(PreventiveDue));if !ok||next.Active[0].EscalatedAt==nil||l.Active[0].EscalatedAt!=nil||next.Active[0].Revision!=1{t.Fatal(next)}
 if _,ok=MarkPreventiveEscalated(next,1,n.Add(PreventiveDue));ok{t.Fatal("duplicate")}
}
