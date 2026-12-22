package diagnosticsession

import ("testing";"time")

func TestCaseNoticeIndependentAndDurable(t *testing.T){
 l,s,n:=operationsFixture(t)
 now:=n.Add(time.Hour)
 l,s,e:=ApplyCaseOperation(l,1,CaseOperation{2,"record_escalation","","ownership"},now);if e!=nil{t.Fatal(e)}
 now=now.Add(time.Second)
 old:=l
 l,s,e=QueueCaseNotice(l,1,s.Revision,"ownership",now)
 if e!=nil||len(s.Case.Notices)!=1||len(old.Sessions[0].Case.Notices)!=0||!Validate(l,now){t.Fatal(s,e)}
 r:=ReviewCase(s,now)
 if r.Requirements[0].NoticeQueuedAt==nil||r.Requirements[0].EscalatedAt==nil{t.Fatal(r)}
 if _,_,e=QueueCaseNotice(l,1,s.Revision,"ownership",now.Add(time.Second));e==nil{t.Fatal("duplicate")}
 if _,_,e=QueueCaseNotice(l,1,s.Revision,"capture",now.Add(time.Second));e==nil{t.Fatal("not due")}
 if _,_,e=QueueCaseNotice(l,1,s.Revision-1,"capture",n.Add(3*time.Hour));e==nil{t.Fatal("stale")}
 l,s,e=Apply(l,1,Change{s.Revision,"close",""},nil,n.Add(3*time.Hour));if e!=nil{t.Fatal(e)}
 if _,_,e=QueueCaseNotice(l,1,s.Revision,"capture",n.Add(5*time.Hour));e==nil{t.Fatal("closed case")}
}
func TestCaseNoticeReopenedRequirement(t *testing.T){
 l,s,n:=operationsFixture(t)
 now:=n.Add(5*time.Hour)
 l,s,e:=QueueCaseNotice(l,1,s.Revision,"assessment",now);if e!=nil{t.Fatal(e)}
 c:=fixture(now.Add(time.Second))
 l,s,e=Apply(l,1,Change{s.Revision,"capture",""},&c,c.At);if e!=nil{t.Fatal(e)}
 l,s,e=RecordAssessment(l,1,AssessmentRequest{s.Revision,"unknown","Review evidence"},c.At.Add(time.Second));if e!=nil{t.Fatal(e)}
 c=fixture(s.UpdatedAt.Add(time.Second))
 l,s,e=Apply(l,1,Change{s.Revision,"capture",""},&c,c.At);if e!=nil{t.Fatal(e)}
 if r:=ReviewCase(s,c.At);r.Requirements[2].Status!="overdue"||r.Requirements[2].NoticeQueuedAt==nil{t.Fatal(r)}
 if _,_,e=QueueCaseNotice(l,1,s.Revision,"assessment",c.At.Add(time.Second));e==nil{t.Fatal("reopened duplicate")}
}
