package restartknowledge

import (
 "sort"
 "time"
)

const HistoryCheckLimit = 8

type ActionObservation struct {
 Revision int
 Outcome string
 ObservedAt *time.Time
}

type HistoryCheck struct {
 Kind string `json:"kind"`
 Revision int `json:"action_revision"`
 Check string `json:"check"`
}

type HistoryGuidance struct {
 Status string `json:"status"`
 Total int `json:"total"`
 Truncated bool `json:"truncated"`
 Checks []HistoryCheck `json:"checks"`
 Limitation string `json:"limitation"`
}

// ReviewHistory accepts only validated, same-scope audit observations from the
// management reader. It neither interprets raw telemetry nor proposes repairs.
func ReviewHistory(enabled bool, rows []ActionObservation) HistoryGuidance {
 out := HistoryGuidance{Status:"no_retained_history", Checks:[]HistoryCheck{}, Limitation:"Historical rule outcomes only; no stop-code match, current diagnosis, verified repair or failure prediction. Checks require independent evidence."}
 if !enabled { out.Status="disabled_history_only"; return out }
 if len(rows)==0 { return out }
 out.Status="invalid_history"
 if len(rows)>64 { return out }
 type group struct { persistent, quiet *time.Time; missing string }
 groups:=map[int]group{}
 for _,r:=range rows {
  if r.Revision<1||r.Revision>32 {return out}
  g:=groups[r.Revision]
  switch r.Outcome {
  case "signal_persists", "no_current_signal_unverified":
   if r.ObservedAt==nil||r.ObservedAt.IsZero()||g.missing!="" {return out}
   if r.Outcome=="signal_persists" {if g.persistent!=nil{return out};g.persistent=r.ObservedAt} else {if g.quiet!=nil{return out};g.quiet=r.ObservedAt}
  case "legacy_baseline_unavailable", "no_recorded_eligible_observation":
   if r.ObservedAt!=nil||g.missing!=""||g.persistent!=nil||g.quiet!=nil{return out};g.missing=r.Outcome
  default:return out
  }
  groups[r.Revision]=g
 }
 revisions:=make([]int,0,len(groups));for rev:=range groups {revisions=append(revisions,rev)};sort.Sort(sort.Reverse(sort.IntSlice(revisions)))
 var lanes [3][]HistoryCheck
 for _,rev:=range revisions {
  g:=groups[rev]
  c:=HistoryCheck{Revision:rev}
  switch {
  case g.persistent!=nil&&g.quiet!=nil&&g.persistent.After(*g.quiet):
   c.Kind="review_later_persistence";c.Check="Compare the earlier unverified no-signal observation with the later persistent signal and authorized crash evidence.";lanes[0]=append(lanes[0],c)
  case g.persistent!=nil:
   c.Kind="review_persistent_signal";c.Check="Review the retained persistent signal and previous reported action before repeating maintenance. Current state is unknown.";lanes[1]=append(lanes[1],c)
  case g.missing!="":
   c.Kind="obtain_missing_observation";c.Check="Obtain eligible baseline or post-action evidence before interpreting this maintenance outcome.";lanes[2]=append(lanes[2],c)
  }
 }
 out.Status="review_available"
 for _,lane:=range lanes {out.Checks=append(out.Checks,lane...)}
 out.Total=len(out.Checks);if out.Total==0{out.Status="no_additional_checks"}
 if out.Total>HistoryCheckLimit{out.Truncated=true;out.Checks=out.Checks[:HistoryCheckLimit]}
 return out
}
