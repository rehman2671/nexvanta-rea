package selfhealth

import("testing";"time")
func riskFinish(r *Registry,c Component,o Outcome,at time.Time,d time.Duration){r.Begin(c,at.Add(-d));r.Finish(c,o,at.Add(-d),at)}
func TestRiskGrowthAndIncompleteWindows(t *testing.T){
 var r Registry;n:=time.Date(2026,12,10,12,0,0,0,time.UTC)
 for i:=0;i<4;i++{at:=n.Add(time.Duration(i)*time.Minute+10*time.Second);d:=10*time.Millisecond;if i>=2{d=200*time.Millisecond;riskFinish(&r,Persistence,Failed,at,time.Millisecond)};riskFinish(&r,Persistence,OK,at,d)}
 v:=r.Risk(n.Add(4*time.Minute)).Rows[Persistence]
 if v.LatencyStatus!="latency_growth"||v.FailureStatus!="failure_frequency_growth"||v.Recent.Failed!=2||*v.Recent.MeanMS!=200{t.Fatal(v)}
 riskFinish(&r,Persistence,OK,n.Add(4*time.Minute+time.Second),time.Millisecond)
 if v=r.Risk(n.Add(4*time.Minute+2*time.Second)).Rows[Persistence];v.Recent.Work!=4{t.Fatal("partial minute included",v)}
 if v=r.Risk(n.Add(6*time.Minute)).Rows[Persistence];v.FailureStatus!="insufficient_evidence"||v.LatencyStatus!="insufficient_evidence"{t.Fatal(v)}
}
func TestRiskIdleRejectedAndClockRegression(t *testing.T){
 var r Registry;n:=time.Date(2026,12,10,12,0,0,0,time.UTC);r.Expect(Notification,n)
 for i:=0;i<4;i++{at:=n.Add(time.Duration(i)*time.Minute+time.Second);riskFinish(&r,Notification,Idle,at,time.Millisecond);riskFinish(&r,Notification,Rejected,at,time.Millisecond)}
 v:=r.Risk(n.Add(4*time.Minute)).Rows[Notification];if v.Recent.Work!=0||v.LatencyStatus!="insufficient_evidence"{t.Fatal(v)}
 riskFinish(&r,Notification,OK,n,time.Millisecond)
 if v=r.Risk(n.Add(4*time.Minute)).Rows[Notification];v.Baseline.Work!=1||v.Recent.Work!=0{t.Fatal(v)}
}
func TestRiskInvalidDuration(t *testing.T){var r Registry;n:=time.Date(2026,12,10,12,0,0,0,time.UTC);riskFinish(&r,Persistence,OK,n,11*time.Minute);v:=r.Risk(n.Add(time.Minute)).Rows[Persistence];if v.LatencyStatus!="invalid_window"{t.Fatal(v)}}
