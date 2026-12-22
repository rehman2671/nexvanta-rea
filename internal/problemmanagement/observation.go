package problemmanagement

import (
 "errors"
 "time"
)

const ObservationWindow=time.Hour
const ObservationLimit=24

type Sample struct {
 At time.Time `json:"at"`
 Epoch string `json:"epoch"`
 Completed uint64 `json:"completed"`
 GoodStreak uint64 `json:"good_streak"`
 IncidentEvicted uint64 `json:"incident_evicted"`
 LastFinished time.Time `json:"last_finished"`
}
type Objective struct {
 ID uint64 `json:"id"`
 Revision uint64 `json:"revision"`
 Component string `json:"component"`
 Rule string `json:"rule"`
 Owner string `json:"owner"`
 CaseID uint64 `json:"case_id"`
 TaskID uint64 `json:"task_id"`
 IncidentID uint64 `json:"incident_id"`
 TaskRestoredAt time.Time `json:"task_restored_at"`
 Start Sample `json:"start"`
 End *Sample `json:"end,omitempty"`
 EndSourceClear bool `json:"end_source_clear"`
 Status string `json:"status"`
 StoppedAt *time.Time `json:"stopped_at,omitempty"`
 StopReason string `json:"stop_reason,omitempty"`
}
type Objectives struct {
 Sequence uint64 `json:"sequence"`
 Evicted uint64 `json:"evicted"`
 Records []Objective `json:"records"`
}
func ownerValid(s string)bool{
 if len(s)==0||len(s)>48{return false};for _,c:=range s{if !(c>='a'&&c<='z'||c>='A'&&c<='Z'||c>='0'&&c<='9'||c=='.'||c=='-'||c=='_'){return false}};return true
}
func sampleValid(s Sample,now time.Time)bool{return !s.At.IsZero()&&!s.At.After(now)&&s.Epoch!=""&&len(s.Epoch)<=64&&s.Completed>=s.GoodStreak&&s.GoodStreak>=2&&!s.LastFinished.IsZero()&&!s.LastFinished.After(s.At)&&s.At.Sub(s.LastFinished)<=2*time.Minute}
// A successful interval has observed work and a same-process uninterrupted
// good completion streak. It is not continuous uptime or proof of repair.
func observed(a,b Sample)bool{return b.At.Sub(a.At)>=ObservationWindow&&a.Epoch==b.Epoch&&a.IncidentEvicted==b.IncidentEvicted&&b.Completed>a.Completed&&b.Completed-a.Completed>=2&&b.GoodStreak>=b.Completed-a.Completed&&b.LastFinished.After(a.At)}
func ValidateObjectives(l Objectives,now time.Time)bool{
 if now.IsZero()||len(l.Records)>ObservationLimit||l.Sequence<uint64(len(l.Records))||l.Sequence-uint64(len(l.Records))!=l.Evicted{return false}
 active:=map[string]bool{}
 var last uint64
 for _,v:=range l.Records{
  if v.ID<=last||v.ID>l.Sequence||v.CaseID==0||v.TaskID==0||v.IncidentID==0||!ownerValid(v.Owner)||!validIncidents([]Incident{{ID:v.IncidentID,Component:v.Component,Rule:v.Rule,Opened:v.TaskRestoredAt}},now)||!sampleValid(v.Start,now)||!v.Start.At.After(v.TaskRestoredAt){return false}
  last=v.ID
  switch v.Status{
  case "observing":k:=v.Component+":"+v.Rule;if active[k]||v.Revision!=1||v.End!=nil||v.EndSourceClear||v.StoppedAt!=nil||v.StopReason!=""{return false};active[k]=true
  case "sampled_improvement","not_verified":if v.Revision!=2||v.StoppedAt!=nil||v.StopReason!=""||v.End==nil||!sampleValid(*v.End,now)||v.End.At.Sub(v.Start.At)<ObservationWindow||((v.Status=="sampled_improvement")!=(v.EndSourceClear&&observed(v.Start,*v.End))){return false}
  case "cancelled","interrupted":if v.Revision!=2||v.End!=nil||v.EndSourceClear||v.StoppedAt==nil||!v.StoppedAt.After(v.Start.At)||v.StoppedAt.After(now)||!validStop(v.Status,v.StopReason)|| (v.StopReason=="observation_timeout"&&v.StoppedAt.Sub(v.Start.At)<ObservationTimeout){return false}
  default:return false
  }
 };return true
}
// Caller validates the linked case, maintenance and incident sources.
func StartObjective(l Objectives,v Objective,now time.Time)(Objectives,error){
 if !ValidateObjectives(l,now)||l.Sequence==^uint64(0)||!v.Start.At.Equal(now){return l,errors.New("objective unavailable")}
 v.ID=l.Sequence+1;v.Revision=1;v.Status="observing";v.End=nil;v.EndSourceClear=false;v.StoppedAt=nil;v.StopReason=""
 next:=l;next.Records=append([]Objective{},l.Records...)
 if len(next.Records)==ObservationLimit{
  i:=-1;for j,old:=range next.Records{if old.Status!="observing"{i=j;break}}
  if i<0{return l,errors.New("active objective capacity exhausted")}
  next.Records=append(next.Records[:i],next.Records[i+1:]...);next.Evicted++
 }
 next.Sequence++;next.Records=append(next.Records,v)
 if !ValidateObjectives(next,now){return l,errors.New("invalid objective")};return next,nil
}
// A valid but unsuccessful comparison is retained; early or unavailable
// observations are rejected without changing the record.
func FinishObjective(l Objectives,id,revision uint64,end Sample,sourceClear bool)(Objectives,error){
 if !ValidateObjectives(l,end.At)||!sampleValid(end,end.At){return l,errors.New("invalid evidence")}
 for i,v:=range l.Records{if v.ID==id{
  if v.Revision!=revision||v.Status!="observing"||end.At.Sub(v.Start.At)<ObservationWindow||end.At.Sub(v.Start.At)>=ObservationTimeout{return l,errors.New("objective not eligible")}
  v.Revision++;v.Status="not_verified";if sourceClear&&observed(v.Start,end){v.Status="sampled_improvement"};v.End=&end;v.EndSourceClear=sourceClear
  next:=l;next.Records=append([]Objective{},l.Records...);next.Records[i]=v;return next,nil
 }};return l,errors.New("objective not found")
}
