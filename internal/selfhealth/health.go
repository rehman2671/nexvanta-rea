package selfhealth

import (
 "sync"
 "time"
)

type Component int
const (
 Persistence Component = iota
 Ingestion
 Notification
 SecuritySLA
 HardwareSLA
 Backlog
 componentCount
)
type Outcome string
const (
 OK Outcome="ok"
 Idle Outcome="idle"
 Blocked Outcome="blocked"
 Failed Outcome="failed"
 Rejected Outcome="request_rejected"
)
var names=[componentCount]string{"persistence","ingestion","notification_worker","security_sla_worker","hardware_sla_worker","backlog_worker"}
var freshness=[componentCount]time.Duration{0,0,10*time.Second,150*time.Second,150*time.Second,150*time.Second}
type record struct {
 expected, stopped bool
 expectedAt, lastStart, lastFinish time.Time
 active, completed, failures, blocked, rejected uint64
 failureStreak, blockedStreak, goodStreak uint64
 outcome Outcome
 lastMS, maxMS int64
 risk riskSeries
}
type Registry struct { mu sync.Mutex; records [componentCount]record }
func inc(v *uint64){if *v!=^uint64(0){*v++}}
func (r *Registry) Expect(c Component,now time.Time){if c<Notification||c>=componentCount{return};r.mu.Lock();defer r.mu.Unlock();v:=&r.records[c];if !v.expected{v.expected=true;v.expectedAt=now}}
func (r *Registry) Begin(c Component,now time.Time){if c<0||c>=componentCount{return};r.mu.Lock();defer r.mu.Unlock();v:=&r.records[c];inc(&v.active);v.lastStart=now}
func (r *Registry) Finish(c Component,outcome Outcome,start,now time.Time){if c<0||c>=componentCount{return};r.mu.Lock();defer r.mu.Unlock();v:=&r.records[c];if v.active==0{return};v.active--;v.risk.observe(outcome,start,now);inc(&v.completed);switch outcome{case Failed:inc(&v.failures);case Blocked:inc(&v.blocked);case Rejected:inc(&v.rejected)};switch outcome{case Failed:inc(&v.failureStreak);v.blockedStreak=0;v.goodStreak=0;case Blocked:inc(&v.blockedStreak);v.failureStreak=0;v.goodStreak=0;case OK,Idle:inc(&v.goodStreak);v.failureStreak=0;v.blockedStreak=0;default:v.failureStreak=0;v.blockedStreak=0;v.goodStreak=0};v.lastFinish=now;v.outcome=outcome;v.lastMS=now.Sub(start).Milliseconds();if v.lastMS<0{v.lastMS=0};if v.lastMS>v.maxMS{v.maxMS=v.lastMS}}
func (r *Registry) Stop(c Component){if c<Notification||c>=componentCount{return};r.mu.Lock();defer r.mu.Unlock();r.records[c].stopped=true}
type Row struct {
 Component string `json:"component"`
 Status string `json:"status"`
 LastOutcome Outcome `json:"last_outcome,omitempty"`
 LastStarted *time.Time `json:"last_started,omitempty"`
 LastFinished *time.Time `json:"last_finished,omitempty"`
 Active uint64 `json:"active"`
 Completed uint64 `json:"completed"`
 Failures uint64 `json:"failures"`
 FailureStreak uint64 `json:"failure_streak"`
 BlockedStreak uint64 `json:"blocked_streak"`
 GoodStreak uint64 `json:"good_streak"`
 Blocked uint64 `json:"blocked"`
 Rejected uint64 `json:"rejected"`
 LastDurationMS int64 `json:"last_duration_ms"`
 MaxDurationMS int64 `json:"max_duration_ms"`
}
type Report struct { AsOf time.Time `json:"as_of"`; Rows []Row `json:"components"`; Limitation string `json:"limitation"` }
func stamp(t time.Time)*time.Time{if t.IsZero(){return nil};v:=t.UTC();return &v}
func (r *Registry) Report(now time.Time)Report{
 r.mu.Lock();defer r.mu.Unlock()
 return r.reportLocked(now)
}
// Snapshot uses one registry lock and reference time for both projections.
func (r *Registry) Snapshot()(Report,RiskReport){
 r.mu.Lock();defer r.mu.Unlock()
 now:=time.Now().UTC()
 return r.reportLocked(now),r.riskLocked(now)
}
func (r *Registry) reportLocked(now time.Time)Report{
 out:=Report{AsOf:now.UTC(),Rows:[]Row{},Limitation:"Process-local observations reset on restart. Idle work is not receiver availability. Rejected ingestion requests are not internal failures. No independent liveness probe or persistence integrity guarantee."}
 for c,v:=range r.records{
  row:=Row{Component:names[c],Status:"not_observed",LastOutcome:v.outcome,LastStarted:stamp(v.lastStart),LastFinished:stamp(v.lastFinish),Active:v.active,Completed:v.completed,Failures:v.failures,FailureStreak:v.failureStreak,BlockedStreak:v.blockedStreak,GoodStreak:v.goodStreak,Blocked:v.blocked,Rejected:v.rejected,LastDurationMS:v.lastMS,MaxDurationMS:v.maxMS}
  baseline:=v.lastFinish;if baseline.IsZero()||v.expectedAt.After(baseline){baseline=v.expectedAt}
  switch {
  case v.stopped:row.Status="stopped"
  case c>=int(Notification)&&!v.expected:row.Status="not_configured"
  case now.Before(v.lastStart)||now.Before(v.lastFinish):row.Status="clock_conflict"
  case freshness[c]>0&&!baseline.IsZero()&&now.Sub(baseline)>freshness[c]:row.Status="stale"
  case v.outcome==Failed:row.Status="last_cycle_failed"
  case v.outcome==Blocked:row.Status="blocked"
  case v.active>0:row.Status="processing"
  case v.completed>0:row.Status="observed"
  }
  out.Rows=append(out.Rows,row)
 }
 return out
}

// ResumeNotification is reserved for the supervised, fully exited worker.
// Preserve historical counters, but require new successful completions.
func(r *Registry) ResumeNotification(now time.Time)bool{
 r.mu.Lock();defer r.mu.Unlock()
 v:=&r.records[Notification]
 if now.IsZero()||!v.expected||!v.stopped||v.active!=0||now.Before(v.lastFinish){return false}
 v.stopped=false;v.expectedAt=now;v.goodStreak=0
 return true
}
