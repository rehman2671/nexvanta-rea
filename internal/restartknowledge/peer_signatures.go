package restartknowledge

import "sort"

const PeerSignatureLimit = 256

type PeerSignatureInput struct {
 Device string
 Source string
 Codes []uint32
 HistoryAvailable bool
 ReviewedFinding bool
 PersistentFinding bool
 GapFinding bool
 Configuration *PeerConfiguration
}

type PeerSignatureGroup struct {
 Code uint32 `json:"code"`
 Peers int `json:"matching_peers"`
 ReviewedFindingPeers int `json:"peers_with_reviewed_restart_findings"`
 PersistentFindingPeers int `json:"peers_with_persistent_reviewed_findings"`
 GapFindingPeers int `json:"peers_with_reported_evidence_gaps"`
 HistoryUnavailablePeers int `json:"peers_without_valid_history"`
 Configuration ConfigurationContext `json:"configuration"`
 Contrast ConfigurationContrast `json:"configuration_contrast"`
}

type PeerSignatureReview struct {
 Status string `json:"status"`
 Source string `json:"source_class"`
 Compared int `json:"compared_peers"`
 Matched int `json:"distinct_matching_peers"`
 Excluded int `json:"excluded_peers"`
 Groups []PeerSignatureGroup `json:"groups"`
 Limitation string `json:"limitation"`
}

func EmptyPeerSignatureReview(status string) PeerSignatureReview {
 return PeerSignatureReview{Status:status,Groups:[]PeerSignatureGroup{},Limitation:"Same-source numeric stop codes from eligible bounded boot dossiers only. Peer history counts refer to reviewed restart-task findings, not findings linked to that code. Counts do not establish common cause, repair effectiveness, independent failures, or health. Groups overlap; no peer identities or peer-only software registrations are returned."}
}

func validPeerSignatureInput(p PeerSignatureInput)bool{
  if p.Device==""||(p.Source!="native"&&p.Source!="synthetic")||len(p.Codes)>32||(!p.HistoryAvailable&&(p.ReviewedFinding||p.PersistentFinding||p.GapFinding))||p.PersistentFinding&&!p.ReviewedFinding||p.GapFinding&&!p.ReviewedFinding{return false}
  for _,code:=range p.Codes{if code==0{return false}}
  return true
 }

// ComparePeerSignatures accepts at most one eligible observation per device.
// The caller validates the endpoint identity, source, time window and history.
func ComparePeerSignatures(target PeerSignatureInput, peers []PeerSignatureInput, excluded int) PeerSignatureReview {
 out:=EmptyPeerSignatureReview("invalid_input")
 if excluded<0||excluded>=PeerSignatureLimit||len(peers)>=PeerSignatureLimit-excluded{return out}
 if !validPeerSignatureInput(target){return out}
 seen:=map[string]bool{target.Device:true}
 for _,p:=range peers{if !validPeerSignatureInput(p)||seen[p.Device]{return out};seen[p.Device]=true}
 out.Source=target.Source;out.Excluded=excluded
 groups:=map[uint32]*PeerSignatureGroup{}
 configurations:=map[uint32][]*PeerConfiguration{}
 otherConfigurations:=map[uint32][]*PeerConfiguration{}
 for _,code:=range target.Codes{groups[code]=&PeerSignatureGroup{Code:code}}
 if len(groups)==0{out.Status="no_target_signature";return out}
 for _,p:=range peers{
  if p.Source!=target.Source{out.Excluded++;continue}
  out.Compared++
  matched:=map[uint32]bool{}
  for _,code:=range p.Codes{
   g:=groups[code];if g==nil||matched[code]{continue};matched[code]=true;g.Peers++
   configurations[code]=append(configurations[code],p.Configuration)
   if !p.HistoryAvailable{g.HistoryUnavailablePeers++}
   if p.ReviewedFinding{g.ReviewedFindingPeers++}
   if p.PersistentFinding{g.PersistentFindingPeers++}
   if p.GapFinding{g.GapFindingPeers++}
  }
  for code:=range groups{if !matched[code]{otherConfigurations[code]=append(otherConfigurations[code],p.Configuration)}}
  if len(matched)>0{out.Matched++}
 }
 for code,g:=range groups{g.Configuration=compareConfiguration(target.Configuration,configurations[code]);g.Contrast=compareCohorts(target.Configuration,configurations[code],otherConfigurations[code],g.Configuration);out.Groups=append(out.Groups,*g)}
 sort.Slice(out.Groups,func(i,j int)bool{return out.Groups[i].Code<out.Groups[j].Code})
 out.Status="no_matching_peer_observed_unverified"
 if out.Compared==0{out.Status="peer_evidence_unavailable"}
 if out.Matched>0{out.Status="matching_numeric_codes_observed"}
 return out
}
