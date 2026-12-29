package restartknowledge

import (
 "encoding/json"
 "strings"
 "testing"
)

func TestComparePeerSignatures(t *testing.T){
 target:=PeerSignatureInput{Device:"target-secret",Source:"native",Codes:[]uint32{292,159,159}}
 peers:=[]PeerSignatureInput{
  {Device:"peer-secret-1",Source:"native",Codes:[]uint32{159,159,292},HistoryAvailable:true,ReviewedFinding:true,PersistentFinding:true},
  {Device:"peer-secret-2",Source:"native",Codes:[]uint32{159},HistoryAvailable:true,ReviewedFinding:true,GapFinding:true},
  {Device:"peer-secret-3",Source:"synthetic",Codes:[]uint32{159},HistoryAvailable:true,ReviewedFinding:true},
  {Device:"peer-secret-4",Source:"native",Codes:[]uint32{292}},
  {Device:"peer-secret-5",Source:"native",Codes:[]uint32{26}},
 }
 r:=ComparePeerSignatures(target,peers,2)
 if r.Status!="matching_numeric_codes_observed"||r.Source!="native"||r.Compared!=4||r.Matched!=3||r.Excluded!=3||len(r.Groups)!=2{t.Fatal(r)}
 a,b:=r.Groups[0],r.Groups[1]
 if a.Code!=159||a.Peers!=2||a.ReviewedFindingPeers!=2||a.PersistentFindingPeers!=1||a.GapFindingPeers!=1||a.HistoryUnavailablePeers!=0||b.Code!=292||b.Peers!=2||b.ReviewedFindingPeers!=1||b.HistoryUnavailablePeers!=1{t.Fatal(a,b)}
 raw,e:=json.Marshal(r);if e!=nil||strings.Contains(string(raw),"secret"){t.Fatal(string(raw),e)}
 if target.Codes[0]!=292||peers[0].Codes[0]!=159{t.Fatal("mutated source")}
 for _,tc:=range []struct{name string;target PeerSignatureInput;peers []PeerSignatureInput;excluded int;status string}{
  {"no peers",target,nil,0,"peer_evidence_unavailable"},
  {"other source",target,peers[2:3],0,"peer_evidence_unavailable"},
  {"different code",target,peers[4:],0,"no_matching_peer_observed_unverified"},
  {"no target code",PeerSignatureInput{Device:"t",Source:"native"},nil,0,"no_target_signature"},
  {"duplicate device",target,[]PeerSignatureInput{peers[0],peers[0]},0,"invalid_input"},
  {"self match",target,[]PeerSignatureInput{target},0,"invalid_input"},
  {"invalid code",target,[]PeerSignatureInput{{Device:"p",Source:"native",Codes:[]uint32{0}}},0,"invalid_input"},
  {"bad source",target,[]PeerSignatureInput{{Device:"p",Source:"mixed"}},0,"invalid_input"},
  {"history unavailable",target,[]PeerSignatureInput{{Device:"p",Source:"native",ReviewedFinding:true}},0,"invalid_input"},
  {"invalid persistence",target,[]PeerSignatureInput{{Device:"p",Source:"native",HistoryAvailable:true,PersistentFinding:true}},0,"invalid_input"},
  {"limit",target,nil,PeerSignatureLimit,"invalid_input"},
  {"negative excluded",target,nil,-1,"invalid_input"},
 }{t.Run(tc.name,func(t *testing.T){v:=ComparePeerSignatures(tc.target,tc.peers,tc.excluded);if v.Status!=tc.status||v.Groups==nil{t.Fatal(v)};if tc.status=="invalid_input"&&(len(v.Groups)!=0||v.Compared!=0||v.Matched!=0){t.Fatal(v)}})}
}
