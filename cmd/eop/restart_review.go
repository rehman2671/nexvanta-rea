package main

import (
 "sort"
 "time"
)

// RestartReviewItem orders investigation work, not root-cause probability or severity.
type RestartReviewItem struct {
 Code uint32 `json:"reported_bugcheck_code"`
 IntervalCount int `json:"interval_count"`
 BootRecords []uint64 `json:"boot_records"`
 SignatureRecords []uint64 `json:"signature_records"`
 LatestAt time.Time `json:"latest_boot_at"`
 MinGapSeconds int64 `json:"min_gap_seconds"`
 MaxGapSeconds int64 `json:"max_gap_seconds"`
 NextCheck string `json:"next_check"`
}

// Derive review order exclusively from the same validated intervals as the report.
// Disconnected runs are not joined into an inferred continuous failure sequence.
func restartReviewItems(r *RestartInvestigationReport) []RestartReviewItem {
 out := []RestartReviewItem{}
 type group struct {
  item RestartReviewItem
  boots, signatures map[uint64]bool
 }
 groups := map[uint32]*group{}
 for _, v := range restartRecurrenceIntervals(r) {
  g := groups[v.Code]
  if g == nil {
   g = &group{item:RestartReviewItem{Code:v.Code, MinGapSeconds:v.GapSeconds, MaxGapSeconds:v.GapSeconds, NextCheck:lookupRestartSignature(v.Code).NextCheck},boots:map[uint64]bool{},signatures:map[uint64]bool{}}
   groups[v.Code] = g
  }
  g.item.IntervalCount++
  if v.LaterAt.After(g.item.LatestAt) { g.item.LatestAt = v.LaterAt }
  if v.GapSeconds < g.item.MinGapSeconds { g.item.MinGapSeconds = v.GapSeconds }
  if v.GapSeconds > g.item.MaxGapSeconds { g.item.MaxGapSeconds = v.GapSeconds }
  g.boots[v.EarlierRecord],g.boots[v.LaterRecord] = true,true
  for _, id := range v.EarlierSignatureRecords { g.signatures[id] = true }
  for _, id := range v.LaterSignatureRecords { g.signatures[id] = true }
 }
 for _, g := range groups {
  for id := range g.boots { g.item.BootRecords = append(g.item.BootRecords,id) }
  for id := range g.signatures { g.item.SignatureRecords = append(g.item.SignatureRecords,id) }
  sort.Slice(g.item.BootRecords,func(i,j int)bool{return g.item.BootRecords[i]<g.item.BootRecords[j]})
  sort.Slice(g.item.SignatureRecords,func(i,j int)bool{return g.item.SignatureRecords[i]<g.item.SignatureRecords[j]})
  out = append(out,g.item)
 }
 sort.Slice(out,func(i,j int)bool{
  a,b:=out[i],out[j]
  if a.IntervalCount!=b.IntervalCount{return a.IntervalCount>b.IntervalCount}
  if !a.LatestAt.Equal(b.LatestAt){return a.LatestAt.After(b.LatestAt)}
  return a.Code<b.Code
 })
 return out
}
