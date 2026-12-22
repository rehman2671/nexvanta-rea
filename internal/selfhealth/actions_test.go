package selfhealth

import ("testing";"time")

func governedFixture(t *testing.T)(PreventiveLedger,RiskReport){
 t.Helper();n:=time.Date(2026,12,10,12,0,0,0,time.UTC);r:=preventiveRisk(n,10,200,"latency_growth")
 l,_,e:=OpenPreventive(PreventiveLedger{},r);if e!=nil{t.Fatal(e)}
 l,e=ApplyPreventive(l,1,PreventiveAction{1,"assign","ops"},r);if e!=nil{t.Fatal(e)}
 return l,r
}
func TestGovernedProposalApprovalAndReplay(t *testing.T){
 l,r:=governedFixture(t)
 a,p,e:=CreateProposal(ActionLedger{},l,ProposalRequest{1,2,"record_action"},r);if e!=nil||p.Status!="proposed"{t.Fatal(p,e)}
 if _,_,e=CreateProposal(a,l,ProposalRequest{1,2,"record_action"},r);e==nil{t.Fatal("duplicate")}
 if _,_,_,e=AdvanceProposal(a,l,1,ProposalTransition{1,"apply"},r);e==nil{t.Fatal("unapproved")}
 a,l,p,e=AdvanceProposal(a,l,1,ProposalTransition{1,"approve"},r);if e!=nil||p.Status!="approved"||l.Active[0].Revision!=2{t.Fatal(p,e)}
 if _,_,_,e=AdvanceProposal(a,l,1,ProposalTransition{1,"apply"},r);e==nil{t.Fatal("stale")}
 before:=l
 a,l,p,e=AdvanceProposal(a,l,1,ProposalTransition{2,"apply"},r);if e!=nil||p.Status!="applied"||l.Active[0].Revision!=3||before.Active[0].Revision!=2||!ValidateActionLedger(a,r.AsOf){t.Fatal(p,l,e)}
 if _,_,_,e=AdvanceProposal(a,l,1,ProposalTransition{2,"apply"},r);e==nil{t.Fatal("replay")}
 if _,_,e=CreateProposal(a,l,ProposalRequest{1,3,"close"},r);e==nil{t.Fatal("premature closure")}
}
func TestGovernedExpiryAndTaskRevision(t *testing.T){
 l,r:=governedFixture(t)
 a,_,e:=CreateProposal(ActionLedger{},l,ProposalRequest{1,2,"record_action"},r);if e!=nil{t.Fatal(e)}
 a,_,_,e=AdvanceProposal(a,l,1,ProposalTransition{1,"approve"},r);if e!=nil{t.Fatal(e)}
 changed,e:=ApplyPreventive(l,1,PreventiveAction{2,"record_action",""},r);if e!=nil{t.Fatal(e)}
 if _,_,_,e=AdvanceProposal(a,changed,1,ProposalTransition{2,"apply"},r);e==nil{t.Fatal("changed target")}
 r=preventiveRisk(r.AsOf.Add(ApprovalTTL),10,200,"latency_growth")
 if _,_,_,e=AdvanceProposal(a,l,1,ProposalTransition{2,"apply"},r);e==nil{t.Fatal("expired approval")}
 a,_,p,e:=AdvanceProposal(a,l,1,ProposalTransition{2,"cancel"},r);if e!=nil||p.Status!="expired"||len(a.Active)!=0||!ValidateActionLedger(a,r.AsOf){t.Fatal(a,p,e)}
}

func TestActionLedgerRetentionAccounting(t *testing.T) {
 l,r:=governedFixture(t)
 valid,_,err:=CreateProposal(ActionLedger{},l,ProposalRequest{1,2,"record_action"},r)
 if err!=nil||!ValidateActionLedger(valid,r.AsOf){t.Fatal(valid,err)}
 bad:=valid
 bad.Sequence++
 if ValidateActionLedger(bad,r.AsOf){t.Fatal("accepted missing retained proposal")}
 bad=valid
 bad.Evicted++
 if ValidateActionLedger(bad,r.AsOf){t.Fatal("accepted impossible eviction count")}
}
