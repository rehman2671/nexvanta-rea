package channelhealth

import (
 "errors"
 "time"
)

const EpisodeLimit = 64
const IncidentSampleLimit = 16

type Episode struct {
 Epoch uint64 `json:"receiver_epoch"`
 FirstUnavailable time.Time `json:"first_unavailable"`
 LastUnavailable time.Time `json:"last_unavailable"`
 BreakerOpenedAt *time.Time `json:"breaker_opened_at,omitempty"`
 EndedAt *time.Time `json:"ended_at,omitempty"`
 EndReason string `json:"end_reason,omitempty"`
 UnavailableAttempts uint64 `json:"unavailable_attempts"`
 IncidentSample []string `json:"incident_sample"`
 SampleTruncated bool `json:"incident_sample_truncated"`
}
type History struct {
 ReceiverKey string `json:"receiver_key,omitempty"`
 Epoch uint64 `json:"receiver_epoch"`
 LastObservation time.Time `json:"last_observation"`
 Episodes []Episode `json:"episodes,omitempty"`
 Evicted uint64 `json:"evicted_episodes"`
}
func (h History) copy() History {
 h.Episodes=append([]Episode(nil),h.Episodes...)
 return h
}
func (h History) validate(now time.Time) error {
 if now.IsZero()||len(h.Episodes)>EpisodeLimit||h.LastObservation.After(now){return errors.New("invalid channel history bounds")}
 if h.Epoch==0 {
  if h.ReceiverKey!=""||len(h.Episodes)!=0||h.Evicted!=0||!h.LastObservation.IsZero(){return errors.New("invalid unbound history")}
  return nil
 }
 if !validReceiverKey(h.ReceiverKey)||h.LastObservation.IsZero(){return errors.New("invalid channel history receiver")}
 var previousEnd time.Time
 var previousEpoch uint64
 for i,e:=range h.Episodes {
  if e.Epoch==0||e.Epoch>h.Epoch||e.Epoch<previousEpoch||e.FirstUnavailable.IsZero()||e.FirstUnavailable.Before(previousEnd)||e.LastUnavailable.Before(e.FirstUnavailable)||e.LastUnavailable.After(h.LastObservation)||e.UnavailableAttempts==0||len(e.IncidentSample)>IncidentSampleLimit{return errors.New("invalid degradation episode")}
  if e.BreakerOpenedAt!=nil&&(e.BreakerOpenedAt.Before(e.FirstUnavailable)||e.BreakerOpenedAt.After(e.LastUnavailable)){return errors.New("invalid breaker opening")}
  if e.EndedAt==nil {
   if i!=len(h.Episodes)-1||e.Epoch!=h.Epoch||e.EndReason!=""{return errors.New("invalid active episode")}
  } else {
   if e.EndedAt.Before(e.LastUnavailable)||e.EndedAt.After(h.LastObservation)||(e.EndReason!="accepted"&&e.EndReason!="receiver_rejected"&&e.EndReason!="receiver_changed"){return errors.New("invalid episode ending")}
   previousEnd=*e.EndedAt
  }
  seen:=map[string]bool{}
  for _,id:=range e.IncidentSample{if id==""||len(id)>160||seen[id]{return errors.New("invalid incident sample")};seen[id]=true}
  previousEpoch=e.Epoch
 }
 return nil
}
// BindHistory records a configuration epoch only when a worker claims an
// attempt. A receiver change ends tracking, not an observed recovery.
func BindHistory(h History,key string,now time.Time)(History,error){
 if err:=h.validate(now);err!=nil{return h,err}
 if !validReceiverKey(key){return h,errors.New("invalid receiver key")}
 if h.ReceiverKey==key{return h,nil}
 if h.Epoch==^uint64(0){return h,errors.New("history epoch exhausted")}
 h=h.copy()
 if n:=len(h.Episodes);n>0&&h.Episodes[n-1].EndedAt==nil{stamp:=now.UTC();h.Episodes[n-1].EndedAt=&stamp;h.Episodes[n-1].EndReason="receiver_changed"}
 h.ReceiverKey=key;h.Epoch++;h.LastObservation=now.UTC()
 return h,nil
}
// Observe is called only for a fenced completion that is committed together
// with the notification outcome. Local failures are not receiver observations.
func Observe(h History,key,incident string,outcome Outcome,circuit string,now time.Time)(History,error){
 if err:=h.validate(now);err!=nil{return h,err}
 if h.Epoch==0||h.ReceiverKey!=key||incident==""||len(incident)>160{return h,errors.New("channel history identity mismatch")}
 if outcome==NotSent{return h,nil}
 if outcome!=Accepted&&outcome!=Rejected&&outcome!=Unavailable{return h,errors.New("invalid channel observation")}
 h=h.copy()
 h.LastObservation=now.UTC()
 n:=len(h.Episodes)
 active:=n>0&&h.Episodes[n-1].EndedAt==nil
 if outcome==Accepted||outcome==Rejected{
  if active{stamp:=now.UTC();h.Episodes[n-1].EndedAt=&stamp;h.Episodes[n-1].EndReason=string(outcome)}
  return h,nil
 }
 if !active {
  if n==EpisodeLimit{if h.Evicted==^uint64(0){return h,errors.New("episode counter exhausted")};h.Episodes=h.Episodes[1:];h.Evicted++}
  h.Episodes=append(h.Episodes,Episode{Epoch:h.Epoch,FirstUnavailable:now.UTC(),IncidentSample:[]string{}})
 }
 e:=&h.Episodes[len(h.Episodes)-1]
 if e.UnavailableAttempts==^uint64(0){return h,errors.New("episode attempt counter exhausted")}
 e.UnavailableAttempts++;e.LastUnavailable=now.UTC()
 if circuit=="open"&&e.BreakerOpenedAt==nil{stamp:=now.UTC();e.BreakerOpenedAt=&stamp}
 for _,id:=range e.IncidentSample{if id==incident{return h,nil}}
 if len(e.IncidentSample)==IncidentSampleLimit{e.SampleTruncated=true;return h,nil}
 e.IncidentSample=append(append([]string(nil),e.IncidentSample...),incident)
 return h,nil
}
type EpisodeView struct {
 Episode
 ObservationSpanSeconds int64 `json:"observation_span_seconds"`
}
type HistoryReport struct {
 Status string `json:"status"`
 AsOf time.Time `json:"as_of"`
 Epoch uint64 `json:"receiver_epoch"`
 Evicted uint64 `json:"evicted_episodes"`
 AcceptedRecoveries int `json:"accepted_recoveries"`
 ReachableRejections int `json:"reachable_rejections"`
 ReceiverChanges int `json:"receiver_changes"`
 Active int `json:"active_episodes"`
 Episodes []EpisodeView `json:"episodes"`
 Limitation string `json:"limitation"`
}
func BuildHistory(h History,now time.Time) HistoryReport {
 r:=HistoryReport{Status:"review_summary",AsOf:now,Epoch:h.Epoch,Evicted:h.Evicted,Episodes:[]EpisodeView{},Limitation:"Observed intervals between committed unavailable outcomes and subsequent receiver evidence; not measured downtime or an uptime SLA. No active polling, historical backfill or raw receiver URL. Incident samples identify unavailable attempts, not confirmed incident causes. Receiver changes end observation without proving recovery."}
 if h.validate(now)!=nil{r.Status="invalid_history";return r}
 if len(h.Episodes)==0{r.Status="no_retained_episodes";return r}
 for i:=len(h.Episodes)-1;i>=0;i--{
  e:=h.Episodes[i];end:=e.LastUnavailable
  switch e.EndReason{case "accepted":r.AcceptedRecoveries++;end=*e.EndedAt;case "receiver_rejected":r.ReachableRejections++;end=*e.EndedAt;case "receiver_changed":r.ReceiverChanges++;default:r.Active++}
  r.Episodes=append(r.Episodes,EpisodeView{e,int64(end.Sub(e.FirstUnavailable)/time.Second)})
 }
 return r
}
