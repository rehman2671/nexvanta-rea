package endpointreview

import "sort"

const FleetLimit=10000
const QueueLimit=100

type Signal struct {
 Domain string `json:"domain"`
 Source string `json:"source"`
 Code string `json:"code"`
 Evidence string `json:"evidence"`
 Priority int `json:"priority"`
}
type Device struct {
 ID string `json:"device_id"`
 Heartbeat string `json:"heartbeat"`
 Coverage [6]string `json:"coverage"`
 Security string `json:"security_assessment"`
 Signals []Signal `json:"signals"`
}
type Row struct {
 Device
 Priority int `json:"priority"`
 NativeDomains int `json:"native_positive_domains"`
 SyntheticDomains int `json:"synthetic_positive_domains"`
 Gaps int `json:"coverage_gaps"`
}
type Report struct {
 Status string `json:"status"`
 Evaluated int `json:"evaluated"`
 Attention int `json:"attention"`
 NoReview int `json:"no_qualifying_review"`
 NativePositive int `json:"native_positive_devices"`
 SyntheticPositive int `json:"synthetic_positive_devices"`
 MultiNative int `json:"multiple_native_domains"`
 MultiSynthetic int `json:"multiple_synthetic_domains"`
 CoverageGaps int `json:"devices_with_coverage_gaps"`
 Omitted int `json:"omitted_rows"`
 Rows []Row `json:"rows"`
}
func rank(a,b int)int{if a==0||b<a{return b};return a}
// Positive observations are grouped by source and broad domain, not by
// number of matching rules. Co-occurrence does not imply causation.
func Build(in []Device)Report{
 bad:=Report{Status:"invalid_projection",Rows:[]Row{}}
 if len(in)>FleetLimit{bad.Status="scan_limit_exceeded";return bad}
 out:=Report{Status:"review_summary",Rows:[]Row{}}
 seen:=map[string]bool{}
 for _,d:=range in{
  if d.ID==""||seen[d.ID]||len(d.Signals)>64{return bad};seen[d.ID]=true
  r:=Row{Device:d};r.Signals=[]Signal{}
  switch d.Heartbeat{case "recent":case "missing","stale_or_future":r.Priority=2;default:return bad}
  for _,q:=range d.Coverage{switch q{case "native","synthetic":case "missing","stale","invalid","incomplete":r.Gaps++;default:return bad}}
  switch d.Security{case "assessed_match","assessed_no_match":case "unavailable":r.Gaps++;default:return bad}
  if r.Gaps>0{out.CoverageGaps++;r.Priority=rank(r.Priority,3)}
  domains:=map[string]map[string]bool{"native":{},"synthetic":{}}
  keys:=map[[4]string]bool{}
  for _,s:=range d.Signals{
   switch s.Domain{case "reliability","resource","hardware","security","maintenance":default:return bad}
   if s.Code==""||len(s.Code)>96||s.Priority<1||s.Priority>3{return bad}
   switch s.Source{case "native","synthetic","unknown":default:return bad}
   switch s.Evidence{case "positive":if s.Source=="unknown"{return bad};domains[s.Source][s.Domain]=true
   case "context","retained":default:return bad}
   k:=[4]string{s.Domain,s.Source,s.Code,s.Evidence};if keys[k]{continue};keys[k]=true
   r.Signals=append(r.Signals,s);r.Priority=rank(r.Priority,s.Priority)
  }
  r.NativeDomains=len(domains["native"]);r.SyntheticDomains=len(domains["synthetic"])
  if r.NativeDomains>0{out.NativePositive++};if r.SyntheticDomains>0{out.SyntheticPositive++}
  if r.NativeDomains>1{out.MultiNative++};if r.SyntheticDomains>1{out.MultiSynthetic++}
  out.Evaluated++
  if r.Priority==0{out.NoReview++;continue}
  out.Attention++
  sort.Slice(r.Signals,func(i,j int)bool{a,b:=r.Signals[i],r.Signals[j];if a.Priority!=b.Priority{return a.Priority<b.Priority};if a.Source!=b.Source{return a.Source<b.Source};if a.Domain!=b.Domain{return a.Domain<b.Domain};if a.Code!=b.Code{return a.Code<b.Code};return a.Evidence<b.Evidence})
  out.Rows=append(out.Rows,r)
 }
 sort.Slice(out.Rows,func(i,j int)bool{a,b:=out.Rows[i],out.Rows[j];if a.Priority!=b.Priority{return a.Priority<b.Priority};return a.ID<b.ID})
 if len(out.Rows)>QueueLimit{out.Omitted=len(out.Rows)-QueueLimit;out.Rows=out.Rows[:QueueLimit]}
 return out
}
