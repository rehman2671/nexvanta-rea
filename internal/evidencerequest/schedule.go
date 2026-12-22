package evidencerequest

import (
 "sync"
 "time"
)

// Mailbox is shared by the heartbeat poll and the six existing collector
// jobs. It carries only fixed stream jobs, with no extra collection worker.
type Mailbox struct{
 mu sync.Mutex
 pending map[string]Job
 busy map[string]bool
}
var streams=[]string{"performance","system","application","inventory","drivers","software"}
func(m *Mailbox) Ready(now time.Time)[]string{
 m.mu.Lock();defer m.mu.Unlock()
 out:=[]string{}
 for _,s:=range streams{
  if j,ok:=m.pending[s];ok&&!j.ExpiresAt.After(now){delete(m.pending,s)}
  if _,ok:=m.pending[s];!ok&&!m.busy[s]{out=append(out,s)}
 };return out
}
func(m *Mailbox) Offer(j Job,device string,now time.Time)bool{
 if !ValidJob(j,device,j.Stream,now){return false}
 m.mu.Lock();defer m.mu.Unlock()
 if m.pending==nil{m.pending=map[string]Job{}}
 if old,ok:=m.pending[j.Stream];ok&&old.ExpiresAt.After(now){return false}
 m.pending[j.Stream]=j;return true
}
// Begin serializes scheduled and requested work in the same stream. A job
// received while normal work is busy is retained until the next tick.
func(m *Mailbox) Begin(stream string,now time.Time,due bool)(*Job,bool){
 m.mu.Lock();defer m.mu.Unlock()
 if !Allowed("coverage_gap",stream)||m.busy[stream]{return nil,false}
 j,ok:=m.pending[stream];delete(m.pending,stream)
 if ok&&!j.ExpiresAt.After(now){ok=false}
 if !due&&!ok{return nil,false}
 if m.busy==nil{m.busy=map[string]bool{}};m.busy[stream]=true
 if ok{return &j,true};return nil,true
}
func(m *Mailbox) Done(stream string){m.mu.Lock();defer m.mu.Unlock();delete(m.busy,stream)}

// Local retry scheduling is independent of poll results. A successful
// requested refresh also satisfies the next regular collection interval.
type Schedule struct{Next time.Time; failures int}
func(s *Schedule) Due(now time.Time)bool{return s.Next.IsZero()||!now.Before(s.Next)}
func(s *Schedule) Finish(now time.Time,interval time.Duration,ok bool){
 if ok{s.failures=0;s.Next=now.Add(interval);return}
 if s.failures<3{s.failures++}
 delay:=30*time.Second*time.Duration(1<<(s.failures-1));if delay>interval{delay=interval};s.Next=now.Add(delay)
}
