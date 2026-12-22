package selfhealth

import("testing";"time")

func TestPlaybookGovernanceAndEvidence(t *testing.T){
 l,r:=governedFixture(t)
 for _,id:=range []string{"","unknown","ingestion-review-v1"}{
  if _,_,err:=CreatePlaybookProposal(ActionLedger{},l,PlaybookProposalRequest{1,2,"record_action",id},r);err==nil{t.Fatal("invalid selection accepted",id)}
 }
 a,p,err:=CreatePlaybookProposal(ActionLedger{},l,PlaybookProposalRequest{1,2,"record_action","persistence-review-v1"},r)
 if err!=nil||p.PlaybookID!="persistence-review-v1"{t.Fatal(p,err)}
 if _,_,_,err=AdvanceProposal(a,l,1,ProposalTransition{1,"apply"},r);err==nil{t.Fatal("approval bypass")}
 a,l,_,err=AdvanceProposal(a,l,1,ProposalTransition{1,"approve"},r);if err!=nil{t.Fatal(err)}
 a,l,p,err=AdvanceProposal(a,l,1,ProposalTransition{2,"apply"},r);if err!=nil||p.Status!="applied"{t.Fatal(p,err)}
 v:=BuildPlaybookReport(a,l,r)
 if len(v.Evidence)!=1||v.Evidence[0].Attribution!="recorded_selection"||v.Catalog[0].Awaiting!=1{t.Fatal(v)}
 r=preventiveRisk(r.AsOf.Add(4*time.Minute),10,10,"no_qualifying_growth")
 a,p,err=CreateProposal(a,l,ProposalRequest{1,3,"close"},r);if err!=nil{t.Fatal(err)}
 a,l,_,err=AdvanceProposal(a,l,p.ID,ProposalTransition{1,"approve"},r);if err!=nil{t.Fatal(err)}
 a,l,_,err=AdvanceProposal(a,l,p.ID,ProposalTransition{2,"apply"},r);if err!=nil{t.Fatal(err)}
 v=BuildPlaybookReport(a,l,r)
 if len(v.Evidence)!=1||v.Catalog[0].Restored!=1||v.Catalog[0].Assessed!=1||v.Catalog[0].Awaiting!=0{t.Fatal(v)}
 // History can be evicted; a missing match cannot be guessed.
 missing:=a;missing.History=append([]ActionProposal(nil),a.History[1:]...);missing.Evicted++
 v=BuildPlaybookReport(missing,l,r);if v.Unclassified!=1||v.Catalog[0].Restored!=0{t.Fatal(v)}
 dup:=a;duplicate:=a.History[0];duplicate.ID=a.Sequence+1;dup.Sequence++;dup.History=append(append([]ActionProposal(nil),a.History...),duplicate)
 v=BuildPlaybookReport(dup,l,r);if v.Unclassified!=1||v.Evidence[0].Attribution!="ambiguous"{t.Fatal(v)}
}
func TestPlaybookLegacyAndInvalidHistory(t *testing.T){
 l,r:=governedFixture(t)
 l,err:=ApplyPreventive(l,1,PreventiveAction{2,"record_action",""},r);if err!=nil{t.Fatal(err)}
 v:=BuildPlaybookReport(ActionLedger{},l,r);if v.Unclassified!=1||v.Evidence[0].Attribution!="missing_or_untagged"{t.Fatal(v)}
 bad:=ActionLedger{Sequence:1,Active:[]ActionProposal{{ID:1}}}
 v=BuildPlaybookReport(bad,l,r);if v.Status!="invalid_action_history"||len(v.Evidence)!=0||len(v.Tasks)!=1{t.Fatal(v)}
}
