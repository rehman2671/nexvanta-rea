package selfhealth
import("testing";"time")
func preventiveRisk(n time.Time,baseline,recent float64,status string)RiskReport{
 r:=RiskReport{AsOf:n,WindowEnd:n.Truncate(RiskWindow)}
 for _,name:=range names{r.Rows=append(r.Rows,RiskRow{Component:name})}
 r.Rows[Persistence].Baseline=RiskWindowStats{Work:2,Successful:2,MeanMS:&baseline};r.Rows[Persistence].Recent=RiskWindowStats{Work:2,Successful:2,MeanMS:&recent};r.Rows[Persistence].LatencyStatus=status;return r
}
func TestPreventiveLifecycle(t *testing.T){
 n:=time.Date(2026,12,10,12,0,0,0,time.UTC);r:=preventiveRisk(n,10,200,"latency_growth")
 l,changed,e:=OpenPreventive(PreventiveLedger{},r);if e!=nil||!changed||len(l.Active)!=1{t.Fatal(l,e)}
 if _,changed,e=OpenPreventive(l,r);e!=nil||changed{t.Fatal(changed,e)}
 original:=l;l,e=ApplyPreventive(l,1,PreventiveAction{1,"assign","ops"},r);if e!=nil||original.Active[0].Stage!="proposed"{t.Fatal(l,e)}
 if _,e=ApplyPreventive(l,1,PreventiveAction{1,"record_action",""},r);e==nil{t.Fatal("stale accepted")}
 l,e=ApplyPreventive(l,1,PreventiveAction{2,"record_action",""},r);if e!=nil{t.Fatal(e)}
 r=preventiveRisk(n.Add(3*time.Minute),10,10,"no_qualifying_growth");if ReassessPreventive(l.Active[0],r)!="awaiting_fresh_window"{t.Fatal("premature")}
 r=preventiveRisk(n.Add(4*time.Minute),200,200,"no_qualifying_growth");if ReassessPreventive(l.Active[0],r)!="risk_persists_or_elevated"{t.Fatal("plateau treated as recovery")}
 r=preventiveRisk(n.Add(4*time.Minute),10,10,"insufficient_evidence");if _,e=ApplyPreventive(l,1,PreventiveAction{3,"close",""},r);e==nil{t.Fatal("closed on missing evidence")}
 r=preventiveRisk(n.Add(4*time.Minute),10,10,"no_qualifying_growth");l,e=ApplyPreventive(l,1,PreventiveAction{3,"close",""},r);if e!=nil||len(l.Active)!=0||len(l.History)!=1{t.Fatal(l,e)}
}
func TestPreventiveOverdue(t *testing.T){n:=time.Now().UTC();l,_,e:=OpenPreventive(PreventiveLedger{},preventiveRisk(n,10,200,"latency_growth"));if e!=nil{t.Fatal(e)};rows,e:=PreventiveRows(l,preventiveRisk(n.Add(PreventiveDue),10,200,"latency_growth"));if e!=nil||len(rows)!=1||!rows[0].Overdue{t.Fatal(rows,e)}}
