package endpointreview

import (
 "sort"
 "time"
)

const TimelineLimit=100
const TimelineInputLimit=2048

// References are zero-based indices into the same report's findings. A
// counterexample can also support a narrower interpretation of a hypothesis.
func ValidReferences(sources []string,source string,support,counter []int)bool{
 if source!="native"&&source!="synthetic"||len(support)==0{return false}
 for _,refs:=range [][]int{support,counter}{
  seen:=map[int]bool{}
  for _,i:=range refs{if i<0||i>=len(sources)||sources[i]!=source||seen[i]{return false};seen[i]=true}
 }
 return true
}
type EvidenceEvent struct{
 At time.Time `json:"at"`
 Source string `json:"source"`
 Kind string `json:"kind"`
 Reference string `json:"reference"`
}
type Timeline struct{
 Status string `json:"status"`
 Events []EvidenceEvent `json:"events"`
 Rejected int `json:"rejected"`
 Omitted int `json:"omitted"`
}
// Sort a copy; keep the most recent bounded suffix. Missing timestamps are
// never reconstructed. Equal timestamps do not imply event ordering or cause.
func BuildTimeline(in []EvidenceEvent,now time.Time)Timeline{
 out:=Timeline{Status:"review_summary",Events:[]EvidenceEvent{}}
 if now.IsZero()||len(in)>TimelineInputLimit{out.Status="unavailable";return out}
 type key struct{at time.Time;source,kind,ref string}
 seen:=map[key]bool{}
 for _,e:=range in{
  if e.At.IsZero()||e.At.After(now)||(e.Source!="native"&&e.Source!="synthetic")||e.Kind==""||e.Reference==""||len(e.Kind)>96||len(e.Reference)>96{out.Rejected++;continue}
  e.At=e.At.UTC();k:=key{e.At,e.Source,e.Kind,e.Reference};if seen[k]{continue};seen[k]=true
  out.Events=append(out.Events,e)
 }
 sort.Slice(out.Events,func(i,j int)bool{a,b:=out.Events[i],out.Events[j];if !a.At.Equal(b.At){return a.At.Before(b.At)};if a.Source!=b.Source{return a.Source<b.Source};if a.Kind!=b.Kind{return a.Kind<b.Kind};return a.Reference<b.Reference})
 if len(out.Events)>TimelineLimit{out.Omitted=len(out.Events)-TimelineLimit;out.Events=out.Events[out.Omitted:]}
 if out.Rejected>0{out.Status="partial"};if len(out.Events)==0&&out.Rejected==0{out.Status="no_timestamped_evidence"}
 return out
}
