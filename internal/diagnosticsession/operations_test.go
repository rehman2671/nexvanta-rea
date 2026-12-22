package diagnosticsession

import (
 "testing"
 "time"
)
func operationsFixture(t *testing.T)(Ledger,Session,time.Time){
 t.Helper();n:=time.Date(2026,12,10,12,0,0,0,time.UTC)
 l,_,e:=Open(Ledger{},"persistence",fixture(n));if e!=nil{t.Fatal(e)}
 n=n.Add(time.Second);l,s,e:=AttachCase(l,1,1,CaseLink{IncidentID:1,Component:"persistence",IncidentRule:"repeated_failure",IncidentOpenedAt:n.Add(-time.Minute),LinkedAt:n},n);if e!=nil{t.Fatal(e)};return l,s,n
}
func TestCaseOperationsDeadlineAndOwnership(t *testing.T){
 l,s,n:=operationsFixture(t);r:=ReviewCase(s,n.Add(time.Hour-time.Nanosecond));if r.Priority!=1||r.Overdue!=0{t.Fatal(r)}
 now:=n.Add(time.Hour);r=ReviewCase(s,now);if r.Overdue!=1{t.Fatal(r)}
 if _,_,e:=ApplyCaseOperation(l,1,CaseOperation{2,"record_escalation","","capture"},now);e==nil{t.Fatal("early escalation")}
 l,s,e:=ApplyCaseOperation(l,1,CaseOperation{2,"record_escalation","","ownership"},now);if e!=nil||s.Revision!=3{t.Fatal(s,e)}
 if _,_,e=ApplyCaseOperation(l,1,CaseOperation{3,"record_escalation","","ownership"},now.Add(time.Second));e==nil{t.Fatal("duplicate escalation")}
 old:=l;l,s,e=ApplyCaseOperation(l,1,CaseOperation{3,"assign","ops",""},now.Add(time.Second));if e!=nil||len(old.Sessions[0].Case.Owners)!=0{t.Fatal(s,e)}
 r=ReviewCase(s,now.Add(time.Second));if r.Owner!="ops"||r.Overdue!=0||r.Requirements[0].EscalatedAt==nil||!r.Requirements[0].DueAt.Equal(now){t.Fatal(r)}
 if _,_,e=ApplyCaseOperation(l,1,CaseOperation{3,"assign","other",""},now.Add(2*time.Second));e==nil{t.Fatal("stale revision")}
}
func TestCaseOperationsEvidenceAndClosure(t *testing.T){
 l,s,n:=operationsFixture(t);now:=n.Add(5*time.Hour);c:=fixture(now);c.Status="evidence_unavailable"
 l,s,e:=Apply(l,1,Change{2,"capture",""},&c,now);if e!=nil{t.Fatal(e)}
 if r:=ReviewCase(s,now);r.Overdue!=3{t.Fatal(r)}
 c=fixture(now.Add(time.Second));l,s,e=Apply(l,1,Change{3,"capture",""},&c,c.At);if e!=nil{t.Fatal(e)}
 l,s,e=RecordAssessment(l,1,AssessmentRequest{4,"unknown","Need more evidence"},c.At.Add(time.Second));if e!=nil{t.Fatal(e)}
 if r:=ReviewCase(s,s.UpdatedAt);r.Overdue!=1||r.Requirements[2].Status!="recorded"{t.Fatal(r)}
 c=fixture(s.UpdatedAt.Add(time.Second));l,s,e=Apply(l,1,Change{5,"capture",""},&c,c.At);if e!=nil{t.Fatal(e)}
 if r:=ReviewCase(s,c.At);r.Overdue!=2{t.Fatal(r)}
 l,s,e=Apply(l,1,Change{6,"close",""},nil,c.At.Add(time.Second));if e!=nil{t.Fatal(e)}
 if q,ok:=CaseQueue(l,s.UpdatedAt);!ok||len(q)!=0{t.Fatal(q,ok)}
 if r:=ReviewCase(s,s.UpdatedAt);r.Requirements[2].Status!="closed_unmet"{t.Fatal(r)}
}
