package selfhealth

import "time"

const RiskWindow = time.Minute
const RiskBuckets = 5
const riskCountLimit = 1000000
const riskDurationLimitMS = 600000

type riskBucket struct {
 At time.Time
 Work, Failed, Successful uint64
 DurationMS uint64
 Invalid bool
}
type riskSeries struct {
 Latest time.Time
 Buckets [RiskBuckets]riskBucket
}
func (s *riskSeries) observe(outcome Outcome,start,now time.Time){
 if now.IsZero()||now.Before(start)||start.IsZero(){return}
 at:=now.UTC().Truncate(RiskWindow)
 if !s.Latest.IsZero()&&at.Before(s.Latest){*s=riskSeries{}}
 s.Latest=at
 idx:=int((at.Unix()/60%RiskBuckets+RiskBuckets)%RiskBuckets)
 b:=&s.Buckets[idx]
 if !b.At.Equal(at){*b=riskBucket{At:at}}
 if outcome!=OK&&outcome!=Failed&&outcome!=Blocked{return}
 if b.Work>=riskCountLimit{b.Invalid=true;return}
 b.Work++
 if outcome==Failed{b.Failed++}
 if outcome==OK{
  ms:=now.Sub(start).Milliseconds()
  if ms>riskDurationLimitMS{b.Invalid=true;return}
  b.Successful++;b.DurationMS+=uint64(ms)
 }
}
func(s riskSeries) at(at time.Time)riskBucket{
 idx:=int((at.Unix()/60%RiskBuckets+RiskBuckets)%RiskBuckets)
 b:=s.Buckets[idx];if !b.At.Equal(at){return riskBucket{At:at}}
 return b
}
type RiskWindowStats struct {
 Work uint64 `json:"work"`
 Failed uint64 `json:"failed"`
 Successful uint64 `json:"successful"`
 MeanMS *float64 `json:"mean_success_ms,omitempty"`
}
type RiskRow struct {
 Component string `json:"component"`
 Baseline RiskWindowStats `json:"baseline"`
 Recent RiskWindowStats `json:"recent"`
 FailureStatus string `json:"failure_status"`
 LatencyStatus string `json:"latency_status"`
 NextCheck string `json:"next_check,omitempty"`
}
type RiskReport struct {
 AsOf time.Time `json:"as_of"`
 WindowEnd time.Time `json:"window_end"`
 Rows []RiskRow `json:"components"`
 Limitation string `json:"limitation"`
}
var riskFloor=[componentCount]float64{50,100,250,100,100,100}
func stats(a,b riskBucket)RiskWindowStats{
 v:=RiskWindowStats{Work:a.Work+b.Work,Failed:a.Failed+b.Failed,Successful:a.Successful+b.Successful}
 if v.Successful>0{m:=float64(a.DurationMS+b.DurationMS)/float64(v.Successful);v.MeanMS=&m}
 return v
}
// Risk compares two completed two-minute windows, never the partial current minute.
// Each minute needs actual work evidence; idle/rejected cycles are excluded.
func(r *Registry) Risk(now time.Time)RiskReport{
 r.mu.Lock();defer r.mu.Unlock()
 return r.riskLocked(now)
}
func(r *Registry) riskLocked(now time.Time)RiskReport{
 end:=now.UTC().Truncate(RiskWindow)
 out:=RiskReport{AsOf:now.UTC(),WindowEnd:end,Rows:[]RiskRow{},Limitation:"Process-local observed completion windows, reset on restart. Idle and rejected cycles excluded; latency includes successful work only. Thresholds are provisional, not failure probabilities or uptime guarantees. No missing windows reconstructed."}
 for i,v:=range r.records{
  row:=RiskRow{Component:names[i],FailureStatus:"insufficient_evidence",LatencyStatus:"insufficient_evidence"}
  if now.IsZero()||v.risk.Latest.After(end)|| (i>=int(Notification)&&!v.expected){out.Rows=append(out.Rows,row);continue}
  a,b,c,d:=v.risk.at(end.Add(-4*RiskWindow)),v.risk.at(end.Add(-3*RiskWindow)),v.risk.at(end.Add(-2*RiskWindow)),v.risk.at(end.Add(-RiskWindow))
  row.Baseline=stats(a,b);row.Recent=stats(c,d)
  if a.Invalid||b.Invalid||c.Invalid||d.Invalid{row.FailureStatus="invalid_window";row.LatencyStatus="invalid_window";out.Rows=append(out.Rows,row);continue}
  if a.Work>0&&b.Work>0&&c.Work>0&&d.Work>0{
   row.FailureStatus="no_qualifying_growth"
   prev:=float64(row.Baseline.Failed)/float64(row.Baseline.Work);recent:=float64(row.Recent.Failed)/float64(row.Recent.Work)
   if row.Recent.Failed>=2&&recent-prev>=0.2&&recent>=2*prev{row.FailureStatus="failure_frequency_growth";row.NextCheck="Review recent internal failures and shared persistence dependencies."}
  }
  if a.Successful>0&&b.Successful>0&&c.Successful>0&&d.Successful>0{
   row.LatencyStatus="no_qualifying_growth"
   prev,recent:=*row.Baseline.MeanMS,*row.Recent.MeanMS
   if recent>=riskFloor[i]&&recent>=2*prev&&recent-prev>=riskFloor[i]/2{row.LatencyStatus="latency_growth";if row.NextCheck!=""{row.NextCheck+=" "};row.NextCheck+="Inspect processing duration, workload changes and storage contention."}
  }
  out.Rows=append(out.Rows,row)
 }
 return out
}
