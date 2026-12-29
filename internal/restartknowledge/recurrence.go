package restartknowledge



// PatternEvidence describes observed context on distinct, non-overlapping
// candidate windows. It does not establish independent crashes or a cause.
type PatternEvidence struct {
 Kind string `json:"kind"`
 Reviewable int `json:"reviewable_windows"`
 Observed int `json:"observed_windows"`
 BootRecords []uint64 `json:"boot_records"`
 Status string `json:"status"`
}

type RecurringContext struct {
 Status string `json:"status"`
 IndependentWindows int `json:"non_overlapping_windows"`
 OverlappingWindows int `json:"overlapping_windows_excluded"`
 Patterns []PatternEvidence `json:"patterns"`
 Limitation string `json:"limitation"`
}

// Called only on the validated temporal timeline. Exclude BOTH members of
// every overlapping or touching [-10m,+5m] window, rather than selecting
// favorable observations. Display truncation prevents a complete comparison.
func recurringContext(t TemporalTimeline) RecurringContext {
 out:=RecurringContext{Status:"insufficient_independent_windows",Patterns:[]PatternEvidence{},Limitation:"Distinct non-overlapping boot observation windows only; not independent confirmed crashes, a shared cause, a failure rate or a prediction. Application markers need not have the same signature. Missing context does not establish absence."}
 if t.Truncated {out.Status="boot_limit_exceeded";return out}
 if t.Status!="review_available" {return out}
 patterns:=[]PatternEvidence{{Kind:"prior_sustained_cpu",BootRecords:[]uint64{}},{Kind:"prior_sustained_ram",BootRecords:[]uint64{}},{Kind:"prior_application_marker",BootRecords:[]uint64{}}}
 for i,b:=range t.Boots{
  overlap:=false
  for j,other:=range t.Boots{
   if i==j{continue}
   gap:=other.Boot.At.Sub(b.Boot.At)
   if gap>=-(PriorPressureWindow+TemporalWindow)&&gap<=PriorPressureWindow+TemporalWindow{overlap=true;break}
  }
  if overlap{out.OverlappingWindows++;continue}
  out.IndependentWindows++
  mark:=func(index int,reviewable,observed bool){
   if !reviewable{return}
   p:=&patterns[index];p.Reviewable++
   if observed{p.Observed++;p.BootRecords=append(p.BootRecords,b.Boot.Record)}
  }
  resource:=t.ResourceEligible&&b.PriorPressure.Status=="prior_samples_observed"&&b.PriorPressure.SampleCount>0
  mark(0,resource,b.PriorPressure.CPU.LatestQualifyingRun!=nil)
  mark(1,resource,b.PriorPressure.RAM.LatestQualifyingRun!=nil)
  prior:=false
  for _,a:=range b.Applications{if a.Relation=="before_boot_observation"&&a.At.Before(b.Boot.At)&&b.Boot.At.Sub(a.At)<=TemporalWindow{prior=true;break}}
  mark(2,t.ApplicationEligible&&!b.ApplicationTruncated,prior)
 }
 if out.IndependentWindows>=2{out.Status="insufficient_reviewable_windows"}
 for i:=range patterns{
  p:=&patterns[i];p.Status="insufficient_reviewable_windows"
  if p.Reviewable>=2{p.Status="no_repeated_context_established";if out.Status=="insufficient_reviewable_windows"{out.Status="no_repeated_context_established"}}
  if p.Observed>=2{p.Status="repeated_context_observed";out.Status="repeated_context_observed"}
 }
 out.Patterns=patterns
 return out
}
