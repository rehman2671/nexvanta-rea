package managementqueue

// RestartHistorySummary describes distinct audited action revisions, not
// incidents, crashes, or repairs. Both observed categories may coexist.
type RestartHistorySummary struct {
 Actions int `json:"action_revisions"`
 Persistent int `json:"actions_with_persistent_signal"`
 NoSignal int `json:"actions_with_no_signal_unverified"`
 Both int `json:"actions_with_both_outcomes"`
 LaterPersistent int `json:"actions_with_later_persistent_observation"`
 Pending int `json:"actions_without_eligible_observation"`
 Legacy int `json:"actions_without_legacy_baseline"`
 Limitation string `json:"limitation"`
}

// Only called after makeHistory has validated all rows and ordering.
// LaterPersistent compares first observed outcome times within one action;
// equal timestamps do not establish ordering.
func summarizeRestartHistory(h History) *RestartHistorySummary {
 if h.Kind!="reliability" || h.Issue!="EW-RESTART" {return nil}
 s:=&RestartHistorySummary{Limitation:"Same endpoint, restart rule and source only. Counts are distinct audited action revisions; outcome categories overlap. Later persistence compares first recorded observation times, not failure onset or an independent recurrence. No historical stop code, verified fix, effectiveness rate or current health is established."}
 for i:=0;i<len(h.Rows); {
  j:=i+1
  for j<len(h.Rows)&&h.Rows[j].Revision==h.Rows[i].Revision{j++}
  s.Actions++
  var persistent,quiet *HistoryRow
  for k:=i;k<j;k++ {
   r:=&h.Rows[k]
   switch r.Outcome {
   case "signal_persists":persistent=r;s.Persistent++
   case "no_current_signal_unverified":quiet=r;s.NoSignal++
   case "no_recorded_eligible_observation":s.Pending++
   case "legacy_baseline_unavailable":s.Legacy++
   }
  }
  if persistent!=nil&&quiet!=nil{
   s.Both++
   if persistent.ObservedAt!=nil&&quiet.ObservedAt!=nil&&persistent.ObservedAt.After(*quiet.ObservedAt){s.LaterPersistent++}
  }
  i=j
 }
 return s
}
