package problemmanagement

import ("testing";"time")
func TestRecurrenceAndReviewedClosure(t *testing.T){
 n:=time.Date(2026,12,10,12,0,0,0,time.UTC);a:=n.Add(-8*24*time.Hour);b:=a.Add(time.Hour);c:=b.Add(RecurrenceWindow);d:=c.Add(time.Hour);review:=b.Add(time.Minute)
 inc:=[]Incident{{3,"persistence","repeated_failure",d,nil},{1,"persistence","repeated_failure",a,&b},{2,"persistence","repeated_failure",c,&d}}
 cases:=[]Case{{1,1,"persistence","repeated_failure",a,&review,&b,7,"observed_baseline_restored"},{2,1,"persistence","repeated_failure",a,&review,&b,7,"observed_baseline_restored"}}
 r:=Build(inc,true,cases,true,n);if len(r.Families)!=1{t.Fatal(r)};f:=r.Families[0]
 if f.Retained!=3||f.Active!=1||f.Reviewed!=1||len(f.Recurrences)!=1||f.Recurrences[0].IncidentID!=2||!f.Recurrences[0].AfterReviewedClosure||f.Recurrences[0].GapSeconds!=604800||len(f.CorrectiveLinks)!=2{t.Fatal(f)}
 if inc[0].ID!=3{t.Fatal("input mutated")}
}
func TestNearestPriorAndNoCrossRule(t *testing.T){
 n:=time.Now().UTC();a:=n.Add(-5*time.Hour);b:=a.Add(time.Hour);c:=b.Add(time.Hour);d:=c.Add(time.Hour);e:=d.Add(time.Hour)
 inc:=[]Incident{{1,"persistence","repeated_failure",a,&b},{2,"persistence","repeated_failure",c,&d},{3,"persistence","repeated_failure",e,nil},{4,"persistence","worker_stale",a,&b}}
 r:=Build(inc,true,nil,true,n);if len(r.Families)!=2||len(r.Families[0].Recurrences)!=2||r.Families[0].Recurrences[1].PriorIncidentID!=2||len(r.Families[1].Recurrences)!=0{t.Fatal(r)}
}
func TestIndependentSourceCoverage(t *testing.T){
 n:=time.Now().UTC();a:=n.Add(-time.Hour);inc:=[]Incident{{1,"persistence","repeated_failure",a,nil}}
 c:=Case{ID:1,IncidentID:1,Component:"ingestion",Rule:"repeated_failure",Opened:a,TaskID:2,TaskStatus:"assigned"}
 r:=Build(inc,true,[]Case{c},true,n);if r.UnmatchedCases!=1||len(r.Families[0].CorrectiveLinks)!=0{t.Fatal(r)}
 r=Build(inc,true,[]Case{c,c},true,n);if r.CaseStatus!="invalid_source"||len(r.Families)!=1{t.Fatal(r)}
 r=Build(append(inc,inc[0]),true,nil,true,n);if r.IncidentStatus!="invalid_source"||len(r.Families)!=0{t.Fatal(r)}
}
