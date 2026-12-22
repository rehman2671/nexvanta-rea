package diagnosticsession

import (
 "testing"
 "time"
)
func TestCaseLinkAssessmentContinuity(t *testing.T){
 n:=time.Date(2026,12,10,12,0,0,0,time.UTC)
 l,_,err:=Open(Ledger{},"persistence",fixture(n));if err!=nil{t.Fatal(err)}
 link:=CaseLink{IncidentID:9,Component:"persistence",IncidentRule:"repeated_failure",IncidentOpenedAt:n.Add(-time.Minute),LinkedAt:n.Add(time.Second)}
 wrong:=link;wrong.Component="ingestion"
 if _,_,err=AttachCase(l,1,1,wrong,link.LinkedAt);err==nil{t.Fatal("wrong component")}
 l,s,err:=AttachCase(l,1,1,link,link.LinkedAt);if err!=nil||s.Revision!=2||!Validate(l,link.LinkedAt){t.Fatal(s,err)}
 if _,_,err=RecordAssessment(l,1,AssessmentRequest{2,"unknown","Missing data"},n.Add(2*time.Second));err==nil{t.Fatal("pre-link capture accepted")}
 c:=fixture(n.Add(2*time.Second));l,s,err=Apply(l,1,Change{2,"capture",""},&c,c.At);if err!=nil{t.Fatal(err)}
 if _,_,err=RecordAssessment(l,1,AssessmentRequest{3,"confirmed","Not proven"},n.Add(3*time.Second));err==nil{t.Fatal("confirmed cause accepted")}
 old:=l;l,s,err=RecordAssessment(l,1,AssessmentRequest{3,"suspected_dependency","Review storage evidence"},n.Add(3*time.Second));if err!=nil||len(old.Sessions[0].Case.Assessments)!=0||!s.Case.Assessments[0].CaptureAt.Equal(c.At){t.Fatal(s,err)}
 l,s,err=Apply(l,1,Change{4,"close",""},nil,n.Add(4*time.Second));if err!=nil||s.ClosedAt==nil||!Validate(l,n.Add(4*time.Second)){t.Fatal(s,err)}
}
func TestCaseDuplicateAndRetention(t *testing.T){
 n:=time.Now().UTC();l,_,e:=Open(Ledger{},"all",fixture(n));if e!=nil{t.Fatal(e)}
 l,_,e=Open(l,"persistence",fixture(n));if e!=nil{t.Fatal(e)}
 link:=CaseLink{IncidentID:1,Component:"persistence",IncidentRule:"repeated_failure",IncidentOpenedAt:n,LinkedAt:n.Add(time.Second)}
 l,s,e:=AttachCase(l,1,1,link,link.LinkedAt);if e!=nil{t.Fatal(e)}
 if _,_,e=AttachCase(l,2,1,link,link.LinkedAt);e==nil{t.Fatal("duplicate active case")}
 c:=fixture(n.Add(2*time.Second));l,s,e=Apply(l,1,Change{s.Revision,"capture",""},&c,c.At);if e!=nil{t.Fatal(e)}
 l,s,e=RecordAssessment(l,1,AssessmentRequest{s.Revision,"unknown","Need independent evidence"},n.Add(3*time.Second));if e!=nil{t.Fatal(e)}
 for i:=0;i<MaxCaptures;i++{c=fixture(n.Add(time.Duration(4+i)*time.Second));l,s,e=Apply(l,1,Change{s.Revision,"capture",""},&c,c.At);if e!=nil{t.Fatal(e)}}
 if !s.Case.Assessments[0].CaptureAt.Before(s.Captures[0].At)||!Validate(l,c.At){t.Fatal(s)}
}
