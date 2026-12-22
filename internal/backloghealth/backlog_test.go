package backloghealth

import("testing";"time")
func TestMeasureAndTrend(t *testing.T){
 now:=time.Now().UTC();items:=[]Item{{"a","i","pending","high",now.Add(-16*time.Minute),now.Add(time.Minute)},{"b","i","pending","warning",now.Add(-time.Minute),now},{"c","j","pending","warning",now,now},{"d","k","failed","high",now,time.Time{}}}
 s,e:=Measure(items,now);if e!=nil||s.Pending!=3||s.Blocked!=1||s.Waiting!=1||s.Ready!=1||s.HighDelayed!=1||s.Delayed!=1||s.Failed!=1{t.Fatal(s,e)}
 h:=[]Sample{{At:now.Add(-2*time.Minute),Retained:1,Pending:0},{At:now.Add(-time.Minute),Retained:2,Pending:1,Ready:1},s}
 r:=Build(h,s);if r.Trend!="sustained_growth"||len(r.Findings)!=4{t.Fatal(r)}
 h[0].At=now.Add(-5*time.Minute);if r=Build(h,s);r.Trend!="insufficient_evidence"{t.Fatal(r)}
}
func TestRecordBounds(t *testing.T){
 now:=time.Now().UTC();var h []Sample
 for i:=0;i<SampleLimit+1;i++{s:=Sample{At:now.Add(time.Duration(i)*Interval)};var ok bool;var e error;h,ok,e=Record(h,s);if e!=nil||!ok{t.Fatal(ok,e)}}
 if len(h)!=SampleLimit||!h[0].At.Equal(now.Add(Interval)){t.Fatal(h)}
 if _,ok,e:=Record(h,h[len(h)-1]);ok||e!=nil{t.Fatal(ok,e)}
 if _,_,e:=Record(h,Sample{At:now});e==nil{t.Fatal("clock regression accepted")}
}
