package main

import "time"

// RestartActiveRecovery describes retained post-action evidence, never a verified fix.
type RestartActiveRecovery struct {
 Status string `json:"status"`
 Freshness string `json:"receipt_freshness"`
 LastReceived *time.Time `json:"last_received,omitempty"`
 Samples int `json:"retained_samples,omitempty"`
 RecurrenceRecord uint64 `json:"recurrence_record_id,omitempty"`
 RecurrenceCode uint32 `json:"recurrence_reported_bugcheck,omitempty"`
 Verified bool `json:"verified_resolution"`
}

func restartActiveRecovery(v DiagnosticIncident, row RestartProgressItem, now time.Time) RestartActiveRecovery {
 r:=RestartActiveRecovery{Status:"not_established",Freshness:"unknown"}
 if row.Stage!="awaiting_verification"{r.Status="inactive";return r}
 q:=v.Recovery
 if q==nil||row.LastActionRevision==0||row.LastActionRevision!=row.Revision||q.ActionRevision!=row.LastActionRevision||row.UpdatedAt.IsZero()||!q.ActionAt.Equal(row.UpdatedAt)||row.UpdatedAt.After(now){return r}
 emptyWindow:=q.Samples==0&&q.FirstAt.IsZero()&&q.LastAt.IsZero()&&q.FirstReceived.IsZero()
 if q.Status=="awaiting_observations"&&q.LastReceived.IsZero()&&q.Recurrence==nil&&emptyWindow{r.Status="awaiting_observations";return r}
 if !q.LastReceived.After(q.ActionAt)||q.LastReceived.After(now){return r}
 switch q.Status {
 case "recurrence_observed":
  e:=q.Recurrence
  if !emptyWindow||e==nil||e.RecordID==0||!e.At.After(q.ActionAt)||e.At.After(q.LastReceived){return r}
  for _,old:=range v.Evidence{if old.RecordID==e.RecordID{return r}}
  kind:=eventKind(e.Provider,e.EventID)
  if kind!="unclean_marker"&&kind!="unclean_shutdown_marker"&&kind!="bugcheck_marker"{return r}
  r.Status="selected_failure_observed"
  r.RecurrenceRecord=e.RecordID
  if (kind=="unclean_marker"||kind=="bugcheck_marker")&&e.Bugcheck!=nil{r.RecurrenceCode=*e.Bugcheck}
 case "insufficient_evidence":
  if !emptyWindow||q.Recurrence!=nil{return r}
  r.Status="insufficient_evidence"
 case "observing","quiet_window_observed":
  if q.Recurrence!=nil||q.Samples<1||q.Samples>recoveryMinSamples||!q.FirstAt.After(q.ActionAt)||q.LastAt.Before(q.FirstAt)||q.FirstReceived.Before(q.FirstAt)||q.LastReceived.Before(q.FirstReceived)||q.LastReceived.Before(q.LastAt)||q.FirstReceived.Sub(q.FirstAt)>recoveryFresh||q.LastReceived.Sub(q.LastAt)>recoveryFresh{return r}
  if q.Samples==1&&(!q.FirstAt.Equal(q.LastAt)||!q.FirstReceived.Equal(q.LastReceived)){return r}
  if q.Samples>1&&(!q.LastAt.After(q.FirstAt)||!q.LastReceived.After(q.FirstReceived)){return r}
  quiet:=q.Samples==recoveryMinSamples&&q.LastAt.Sub(q.FirstAt)>=recoveryWindow&&q.LastReceived.Sub(q.FirstReceived)>=recoveryWindow
  if (q.Status=="quiet_window_observed")!=quiet{return r}
  r.Status="observing"
  if quiet{r.Status="quiet_window_recorded_unverified"}
  r.Samples=q.Samples
 default:return r
 }
 stamp:=q.LastReceived;r.LastReceived=&stamp;r.Freshness="within_receipt_window"
 if now.Sub(stamp)>recoveryGap{
  r.Freshness="stale"
  if r.Status!="selected_failure_observed"{r.Status="stale_observations"}
 }
 return r
}
