package main

import (
 "sort"
 "time"
)

const restartCaseMatchLimit = 10

// RestartCaseMatch is an exact numeric-code overlap, not causal equivalence.
type RestartCaseMatch struct {
 Code uint32 `json:"reported_bugcheck_code"`
 EarliestCurrentEvidence time.Time `json:"earliest_current_evidence"`
 CurrentBootRecords []uint64 `json:"current_boot_records"`
 CurrentSignatureRecords []uint64 `json:"current_signature_records"`
 MatchingCases int `json:"matching_cases"`
 Outcomes RestartCaseOutcomes `json:"retained_outcomes"`
 HistoricalChecks []RestartHistoricalCheck `json:"historical_evidence_checks"`
 Cases []RestartCase `json:"cases"`
}
// Counts cover all eligible matches for this code, not just displayed cases.
// Each case contributes exactly once; these are not success or failure rates.
type RestartCaseOutcomes struct {
 SelectedFailure int `json:"selected_failure_observed"`
 QuietUnverified int `json:"quiet_window_recorded_unverified"`
 QuietStale int `json:"quiet_window_stale_at_closure"`
 NotEstablished int `json:"not_established"`
}

func (o *RestartCaseOutcomes) add(status string) {
 switch status {
 case "selected_failure_observed":o.SelectedFailure++
 case "quiet_window_recorded_unverified":o.QuietUnverified++
 case "quiet_window_stale_at_closure":o.QuietStale++
 default:o.NotEstablished++
 }
}

type RestartCaseMatchReport struct {
 Status string `json:"status"`
 Items []RestartCaseMatch `json:"items"`
 Limitation string `json:"limitation"`
}

func matchRestartCases(d Device, r *RestartInvestigationReport, now time.Time) RestartCaseMatchReport {
 return matchRestartCasesWithHistory(d,r,now,makeRestartCaseHistory(d,now))
}

func matchRestartCasesWithHistory(d Device, r *RestartInvestigationReport, now time.Time, history RestartCaseHistory) RestartCaseMatchReport {
 out:=RestartCaseMatchReport{Status:"current_evidence_unavailable",Items:[]RestartCaseMatch{},Limitation:"Same-device, same-source numeric code overlap with retained closed-unverified cases only. Closure must precede all current supporting observations and evidence record IDs must not overlap. Historical observations are not verified fixes, causal matches or recommended actions. Outcome counts cover all eligible matches per code; at most ten case details displayed. No success rate or peer comparison. A case with multiple codes can appear in multiple rows."}
 if d.Disabled||r==nil||r.Summary.Status!="bounded_recurrence_review"||r.Summary.SourceClass!=r.SourceClass||d.Reliability==nil{return out}
 snapshot:=d.Reliability.Snapshot
 source:=""
 switch r.SourceClass {case "native":source=sourceWindows;case "synthetic":source=sourceFixture;default:return out}
 if snapshot.Source!=source||snapshot.DeviceID!=d.ID||snapshot.Truncated||snapshot.CollectedAt.IsZero()||snapshot.CollectedAt.After(now)||now.Sub(snapshot.CollectedAt)>15*time.Minute{return out}
 if history.Status=="history_incomplete"||history.Status=="history_limit_exceeded"{out.Status="history_unavailable";return out}
 if history.Status!="retained_closed_cases"{out.Status="no_retained_cases";return out}
 // Recheck evidence identity, time and marker type in the original snapshot.
 events:=map[uint64]ReliabilityEvent{}
 for _,e:=range snapshot.Events{if _,ok:=events[e.RecordID];ok||e.RecordID==0{return out};events[e.RecordID]=e}
 for _,item:=range r.Summary.Items{
  if item.Code==0||len(item.BootRecords)<2||len(item.SignatureRecords)<2{continue}
  ids:=map[uint64]bool{};var earliest time.Time;valid:=true
  check:=func(records []uint64,signature bool){
   for _,id:=range records{
    e,ok:=events[id];kind:=eventKind(e.Provider,e.EventID)
    if !ok||ids[id]||e.At.IsZero()||e.At.After(snapshot.CollectedAt)||(!signature&&kind!="boot_marker")||(signature&&(kind!="unclean_marker"&&kind!="bugcheck_marker"||e.Bugcheck==nil||*e.Bugcheck!=item.Code)){valid=false;return}
    ids[id]=true
    if earliest.IsZero()||e.At.Before(earliest){earliest=e.At}
   }
  }
  check(item.BootRecords,false);check(item.SignatureRecords,true)
  if !valid{continue}
  row:=RestartCaseMatch{Code:item.Code,EarliestCurrentEvidence:earliest,CurrentBootRecords:append([]uint64(nil),item.BootRecords...),CurrentSignatureRecords:append([]uint64(nil),item.SignatureRecords...),Cases:[]RestartCase{}}
  for _,c:=range history.Cases{
   if c.Source!=source||!c.ClosedAt.Before(earliest){continue}
   overlap:=ids[c.Resolution.RecurrenceRecord]
   for _,id:=range c.OpeningRecords{if ids[id]{overlap=true;break}}
   if overlap{continue}
   for _,code:=range c.Codes{if code==item.Code{row.MatchingCases++;row.Outcomes.add(c.Resolution.Status);if len(row.Cases)<restartCaseMatchLimit{row.Cases=append(row.Cases,c)};break}}
  }
  row.HistoricalChecks=restartHistoricalChecks(row.MatchingCases,row.Outcomes)
  out.Items=append(out.Items,row)
 }
 if len(out.Items)==0{return out}
 sort.SliceStable(out.Items,func(i,j int)bool{return out.Items[i].Code<out.Items[j].Code})
 out.Status="no_matching_cases"
 for _,item:=range out.Items{if item.MatchingCases>0{out.Status="historical_matches_for_review";break}}
 return out
}
