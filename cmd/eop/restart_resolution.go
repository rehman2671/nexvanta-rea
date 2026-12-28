package main

import "time"

// RestartResolutionReview reports retained observations after the last reported
// action, not a verified repair or a causal assessment.
type RestartResolutionReview struct {
 Status string `json:"status"`
 LastReceived *time.Time `json:"last_received,omitempty"`
 RecurrenceRecord uint64 `json:"recurrence_record_id,omitempty"`
 RecurrenceCode uint32 `json:"recurrence_reported_bugcheck,omitempty"`
 SignatureRelation string `json:"signature_relation,omitempty"`
 Samples int `json:"samples,omitempty"`
 Verified bool `json:"verified_resolution"`
}

func restartResolutionReview(v DiagnosticIncident, row RestartCase) RestartResolutionReview {
 r:=RestartResolutionReview{Status:"not_established"}
 q:=v.Recovery
 if q==nil||q.ActionRevision!=row.ActionRevision||!q.ActionAt.Equal(row.ActionAt)||row.ActionAt.IsZero()||!q.LastReceived.After(row.ActionAt)||q.LastReceived.After(row.ClosedAt){return r}
 stamp:=q.LastReceived
 switch q.Status {
 case "recurrence_observed":
  if q.Samples!=0||!q.FirstAt.IsZero()||!q.LastAt.IsZero()||!q.FirstReceived.IsZero(){return r}
  e:=q.Recurrence
  if e==nil||e.RecordID==0||!e.At.After(row.ActionAt)||e.At.After(stamp){return r}
  for _,id:=range row.OpeningRecords{if id==e.RecordID{return r}}
  kind:=eventKind(e.Provider,e.EventID)
  if kind!="unclean_marker"&&kind!="unclean_shutdown_marker"&&kind!="bugcheck_marker"{return r}
  r.Status="selected_failure_observed"
  r.RecurrenceRecord=e.RecordID
  r.SignatureRelation="numeric_comparison_unavailable"
  if (kind=="unclean_marker"||kind=="bugcheck_marker")&&e.Bugcheck!=nil&&*e.Bugcheck!=0{
   r.RecurrenceCode=*e.Bugcheck
   if len(row.Codes)>0{r.SignatureRelation="different_reported_code"}
   for _,code:=range row.Codes{if code==r.RecurrenceCode{r.SignatureRelation="matching_reported_code";break}}
  }
 case "quiet_window_observed":
  if q.Recurrence!=nil||q.Samples!=recoveryMinSamples||!q.FirstAt.After(row.ActionAt)||!q.FirstReceived.After(row.ActionAt)||q.FirstReceived.Before(q.FirstAt)||q.LastReceived.Before(q.LastAt)||q.FirstReceived.Sub(q.FirstAt)>recoveryFresh||q.LastReceived.Sub(q.LastAt)>recoveryFresh||q.LastAt.Sub(q.FirstAt)<recoveryWindow||q.LastReceived.Sub(q.FirstReceived)<recoveryWindow{return r}
  r.Status="quiet_window_recorded_unverified"
  if row.ClosedAt.Sub(stamp)>recoveryGap{r.Status="quiet_window_stale_at_closure"}
  r.Samples=q.Samples
 default:return r
 }
 r.LastReceived=&stamp
 return r
}
