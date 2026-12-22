package backloghealth

import (
 "errors"
 "time"
)

const Capacity=256
const SampleLimit=31
const Interval=time.Minute
const MaxGap=90*time.Second

type Item struct {
 ID, Incident, Status, Severity string
 Created, Next time.Time
}
type Sample struct {
 At time.Time `json:"at"`
 Retained int `json:"retained"`
 Pending int `json:"pending"`
 Failed int `json:"failed"`
 Ready int `json:"ready"`
 Waiting int `json:"waiting"`
 Blocked int `json:"blocked"`
 OldestSeconds int64 `json:"oldest_pending_seconds"`
 HighDelayed int `json:"high_priority_delayed"`
 Delayed int `json:"delayed"`
}
func Measure(items []Item,now time.Time)(Sample,error){
 s:=Sample{At:now.UTC(),Retained:len(items)}
 if now.IsZero()||len(items)>Capacity{return s,errors.New("invalid queue bounds")}
 seen,prior:=map[string]bool{},map[string]bool{}
 for _,v:=range items{
  if v.ID==""||v.Incident==""||seen[v.ID]{return s,errors.New("invalid queue identity")};seen[v.ID]=true
  switch v.Status{
  case "delivered":continue
  case "failed":s.Failed++;continue
  case "pending":
  default:return s,errors.New("invalid queue status")
  }
  if v.Created.IsZero()||v.Created.After(now)||v.Next.IsZero(){return s,errors.New("invalid pending timestamp")}
  s.Pending++
  age:=int64(now.Sub(v.Created)/time.Second)
  if age>s.OldestSeconds{s.OldestSeconds=age}
  if age>=900{s.Delayed++}
  if v.Severity=="high"&&age>=300{s.HighDelayed++}
  switch{case prior[v.Incident]:s.Blocked++;case v.Next.After(now):s.Waiting++;default:s.Ready++}
  prior[v.Incident]=true
 }
 return s,nil
}
func valid(s Sample,now time.Time)bool{
 return !s.At.IsZero()&&!s.At.After(now)&&s.Retained>=0&&s.Retained<=Capacity&&s.Pending>=0&&s.Pending<=s.Retained&&s.Failed>=0&&s.Failed<=s.Retained-s.Pending&&s.Ready>=0&&s.Ready<=s.Pending&&s.Waiting>=0&&s.Waiting<=s.Pending&&s.Blocked>=0&&s.Blocked<=s.Pending&&s.Ready+s.Waiting+s.Blocked==s.Pending&&s.OldestSeconds>=0&&s.HighDelayed>=0&&s.HighDelayed<=s.Pending&&s.Delayed>=0&&s.Delayed<=s.Pending&&(s.Pending!=0||s.OldestSeconds==0)
}
func validHistory(h []Sample,now time.Time)bool{
 if len(h)>SampleLimit{return false}
 for i,s:=range h{if !valid(s,now)||(i>0&&s.At.Sub(h[i-1].At)<Interval){return false}}
 return true
}
// Record is copy-on-write and does not fabricate missing intervals.
func Record(h []Sample,s Sample)([]Sample,bool,error){
 if !valid(s,s.At)||!validHistory(h,s.At){return h,false,errors.New("invalid backlog history")}
 if len(h)>0&&s.At.Sub(h[len(h)-1].At)<Interval{return h,false,nil}
 n:=append([]Sample(nil),h...);if len(n)==SampleLimit{n=n[1:]};return append(n,s),true,nil
}
type Finding struct{Code string `json:"code"`; Priority string `json:"priority"`; Recommendation string `json:"recommendation"`}
type Report struct{
 Status string `json:"status"`
 Current Sample `json:"current"`
 Trend string `json:"trend"`
 Samples []Sample `json:"samples"`
 Findings []Finding `json:"findings"`
}
func Build(h []Sample,current Sample)Report{
 r:=Report{Status:"review_summary",Current:current,Trend:"insufficient_evidence",Samples:[]Sample{},Findings:[]Finding{}}
 if !valid(current,current.At)||!validHistory(h,current.At){r.Status="invalid_history";return r}
 r.Samples=append(r.Samples,h...)
 add:=func(c,p,m string){r.Findings=append(r.Findings,Finding{c,p,m})}
 if current.Retained-current.Failed-current.Pending<0{return r}
 if (current.Pending+current.Failed)*5>=Capacity*4{add("nonprunable_pressure","priority_review","Review failed and pending records; delivered rows alone may be pruned.")}
 if current.HighDelayed>0{add("high_priority_delay","priority_review","Review high-priority pending notifications and receiver health; verify operator awareness independently.")}
 if current.Delayed>0{add("pending_age","review","Inspect delivery ordering, retry schedule and channel health.")}
 if current.Failed>0{add("terminal_failure","review","Review failed notification audit and authorized redrive eligibility.")}
 if len(h)>=3&&current.At.Sub(h[len(h)-1].At)<=MaxGap{
  a,b,c:=h[len(h)-3],h[len(h)-2],h[len(h)-1]
  if b.At.Sub(a.At)<=MaxGap&&c.At.Sub(b.At)<=MaxGap{
   r.Trend="no_sustained_growth"
   if a.Pending<b.Pending&&b.Pending<c.Pending&&c.Pending-a.Pending>=3&&current.Pending>=c.Pending{
    r.Trend="sustained_growth";add("backlog_growth","review","Compare notification admission and delivery outcomes; inspect channel bottlenecks.")
   }
  }
 }
 return r
}
