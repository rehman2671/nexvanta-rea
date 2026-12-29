package restartknowledge

import (
 "sort"
 "time"
)

// Match the existing early-warning policy, but end the review strictly
// before the boot observation rather than at the latest device sample.
const PriorPressureWindow = 10*time.Minute
const pressureThreshold = 9000
const pressureMinSamples = 6
const pressureMinSpan = 5*time.Minute
const pressureMaxGap = 2*time.Minute

type PressureRun struct {
 Start time.Time `json:"start"`
 End time.Time `json:"end"`
 Samples int `json:"samples"`
 SpanSeconds int64 `json:"span_seconds"`
 Peak int `json:"peak_bp"`
}

type PressureMetric struct {
 Status string `json:"status"`
 HighSamples int `json:"high_samples"`
 LatestQualifyingRun *PressureRun `json:"latest_qualifying_run,omitempty"`
}

type PriorPressureReview struct {
 Status string `json:"status"`
 SampleCount int `json:"sample_count"`
 Gaps int `json:"gaps_over_two_minutes"`
 CPU PressureMetric `json:"cpu"`
 RAM PressureMetric `json:"ram"`
 Limitation string `json:"limitation"`
}

// Called only after BuildTemporalTimeline validates samples. Work on a copy
// and never bridge a low reading or a gap larger than the permitted cadence.
func priorPressure(boot time.Time, samples []TimedResource, eligible bool) PriorPressureReview {
 out:=PriorPressureReview{Status:"resource_evidence_unavailable",CPU:PressureMetric{Status:"unavailable"},RAM:PressureMetric{Status:"unavailable"},Limitation:"Ten-minute window strictly before the boot observation. Six or more samples at or above 90%, spanning at least five minutes, with gaps at most two minutes. Sampled pressure is not continuous coverage, failure onset, or a verified cause."}
 if !eligible{return out}
 rows:=[]TimedResource{}
 for _,s:=range samples{if s.At.Before(boot)&&!s.At.Before(boot.Add(-PriorPressureWindow)){rows=append(rows,s)}}
 sort.Slice(rows,func(i,j int)bool{return rows[i].At.Before(rows[j].At)})
 out.SampleCount=len(rows)
 if len(rows)==0{out.Status="no_prior_samples";return out}
 out.Status="prior_samples_observed"
 for i:=1;i<len(rows);i++{if rows[i].At.Sub(rows[i-1].At)>pressureMaxGap{out.Gaps++}}
 evaluate:=func(value func(TimedResource)int)PressureMetric{
  m:=PressureMetric{Status:"no_high_samples_observed_unverified"}
  var run PressureRun
  for _,s:=range rows{
   v:=value(s)
   if v<pressureThreshold{run=PressureRun{};continue}
   m.HighSamples++
   if run.Samples==0||s.At.Sub(run.End)>pressureMaxGap{run=PressureRun{Start:s.At}}
   run.End=s.At;run.Samples++;run.SpanSeconds=int64(run.End.Sub(run.Start)/time.Second)
   if v>run.Peak{run.Peak=v}
   if run.Samples>=pressureMinSamples&&run.End.Sub(run.Start)>=pressureMinSpan{copyRun:=run;m.LatestQualifyingRun=&copyRun}
  }
  if m.HighSamples>0{m.Status="high_samples_without_qualifying_run"}
  if m.LatestQualifyingRun!=nil{m.Status="sustained_high_samples_observed"}
  return m
 }
 out.CPU=evaluate(func(s TimedResource)int{return s.CPU})
 out.RAM=evaluate(func(s TimedResource)int{return s.RAM})
 return out
}
