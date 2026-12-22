package problemmanagement

import("testing";"time")
func TestAnalyticsOutcomesAndFollowup(t *testing.T){
 l,v,n:=lifecycleFixture(t)
 end:=Sample{n.Add(time.Hour),"epoch",14,8,0,n.Add(time.Hour)}
 l,e:=FinishObjective(l,1,1,end,true);if e!=nil{t.Fatal(e)}
 later:=end.At.Add(time.Hour);v.Start.At=later;v.Start.LastFinished=later
 l,e=StartObjective(l,v,later);if e!=nil{t.Fatal(e)}
 l,e=StopObjective(l,2,1,"cancelled","administrator_cancelled",later.Add(time.Second));if e!=nil{t.Fatal(e)}
 v.Start.At=later.Add(time.Minute);v.Start.LastFinished=v.Start.At
 l,e=StartObjective(l,v,v.Start.At);if e!=nil{t.Fatal(e)}
 now:=v.Start.At.Add(ObservationTimeout)
 inc:=[]Incident{{4,"persistence","repeated_failure",later,nil}}
 r:=BuildAnalytics(inc,true,0,l,now)
 c:=r.Totals.Outcomes;f:=r.Totals.Followups
 if c.Retained!=3||c.Compared!=1||c.Improvement!=1||c.Cancelled!=1||c.Observing!=1||c.TimedOutPending!=1||f.SameSymptom!=1||len(r.Review)!=2||r.Review[0].ObjectiveID!=1||r.Review[1].ObjectiveID!=3||r.Totals.Incidents.Active!=1{t.Fatal(r,c,f)}
 if len(r.Components)!=6||r.Components[4].Outcomes.Retained!=3||l.Records[2].Status!="observing"{t.Fatal(r)}
}
func TestAnalyticsIndependentInvalidSources(t *testing.T){
 l,_,n:=lifecycleFixture(t);end:=Sample{n.Add(time.Hour),"epoch",14,8,0,n.Add(time.Hour)}
 l,e:=FinishObjective(l,1,1,end,true);if e!=nil{t.Fatal(e)}
 r:=BuildAnalytics(nil,false,0,l,end.At)
 if r.Totals.Incidents!=nil||r.IncidentEvicted!=nil||r.Totals.Outcomes.Improvement!=1||r.Totals.Followups.Unavailable!=1{t.Fatal(r)}
 l.Sequence++
 r=BuildAnalytics(nil,true,0,l,end.At)
 if r.Totals.Incidents==nil||r.Totals.Outcomes!=nil||r.Totals.Followups!=nil||r.ObjectiveEvicted!=nil||r.ObjectiveStatus!="invalid_source"{t.Fatal(r)}
 r=BuildAnalytics(nil,true,0,Objectives{},end.At)
 if r.Totals.Outcomes==nil||r.Totals.Outcomes.Compared!=0||r.Totals.Incidents.Retained!=0{t.Fatal(r)}
}
