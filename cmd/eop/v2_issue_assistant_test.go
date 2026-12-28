package main

import (
 "strings"
 "testing"
)

func TestV2IssueAssistantContext(t *testing.T){
 for _,tc:=range []struct{kind,class,issue string;want bool}{
  {"reliability","native","EW-RESTART",true},
  {"reliability","synthetic","EW-APP",true},
  {"security","native","CVE-2099-90001",true},
  {"security","native","EW-CPU",false},
  {"reliability","native","EW-RESTART; SELECT 1",false},
  {"reliability","mixed","EW-RESTART",false},
  {"security","synthetic","CVE-2099-"+strings.Repeat("1",33),false},
 }{if validV2Issue(tc.kind,tc.class,tc.issue)!=tc.want{t.Fatal("scope validation",tc)}}
 p:=v2PeerCounts{Registered:4,Disabled:1,Positive:1,WithoutPositive:1,Unavailable:1,Historical:2,Actions:1,Persisted:1,Absent:1}
 if !validV2PeerCounts(p){t.Fatal("overlapping historical categories rejected")}
 bad:=p;bad.Unavailable=0
 if validV2PeerCounts(bad){t.Fatal("invalid current denominator accepted")}
 bad=p;bad.Absent=2
 if validV2PeerCounts(bad){t.Fatal("invalid historical denominator accepted")}
 out:=V2IssueAssistant{Kind:"reliability",Issue:"EW-RESTART",SourceClass:"synthetic",TargetState:"evaluated_recently",CurrentObservation:"present_at_evaluation",Reassessment:"not_requested",Peers:&p,PeerStatus:"bounded_peer_review",PeerLowerBound:4,HistoricalActions:1,PersistenceObservations:1,UnverifiedAbsenceObservations:1}
 composeV2IssueAssistant(&out)
 if out.RootCause!="unknown" || out.Mode!="local_deterministic" || len(out.Facts)!=4 || len(out.NextChecks)!=4{t.Fatal("assistant context",out)}
 if !strings.Contains(out.Facts[3].Statement,"overlap") || !strings.Contains(out.Limitation,"not an LLM"){t.Fatal("missing knowledge boundary")}
 out.Peers=nil;out.PeerStatus="scan_limit_exceeded";out.PeerLowerBound=257;out.TargetState="device_disabled"
 composeV2IssueAssistant(&out)
 if len(out.Facts)!=3 || out.Facts[2].Reference!="peer-review:limit" || len(out.NextChecks)!=1 || out.RootCause!="unknown"{t.Fatal("overflow or disabled target misrepresented",out)}
}
