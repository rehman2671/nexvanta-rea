package selfhealth

import (
 "sort"
 "time"
)

const CorrelationWindow = 2*time.Minute

type Dependency struct {
 Upstream string `json:"upstream"`
 Downstream string `json:"downstream"`
 Description string `json:"description"`
}
func dependencies() []Dependency {
 return []Dependency{
  {"persistence","ingestion","Accepted ingestion can require a state save."},
  {"persistence","notification_worker","Delivery claims and outcomes require state saves."},
  {"persistence","security_sla_worker","Queued security SLA transitions require state saves."},
  {"persistence","hardware_sla_worker","Queued hardware SLA transitions require state saves."},
  {"persistence","backlog_worker","New backlog samples require state saves."},
 }
}
type CorrelationLink struct {
 UpstreamID uint64 `json:"upstream_id"`
 DownstreamID uint64 `json:"downstream_id"`
 Downstream string `json:"downstream"`
 DetectionGapSeconds int64 `json:"detection_gap_seconds"`
 Classification string `json:"classification"`
}
type Investigation struct {
 ID uint64 `json:"id"`
 Component string `json:"component"`
 Classification string `json:"classification"`
 CurrentStatus string `json:"current_status"`
 NextCheck string `json:"next_check"`
}
type CorrelationReport struct {
 Status string `json:"status"`
 AsOf time.Time `json:"as_of"`
 Dependencies []Dependency `json:"dependencies"`
 Links []CorrelationLink `json:"links"`
 Queue []Investigation `json:"investigation_order"`
 Limitation string `json:"limitation"`
}
// Correlate uses observed detection times, not inferred failure start times.
// Active incidents from earlier process epochs cannot establish a current cascade.
func Correlate(l Ledger, health Report, epoch, scanStatus string) CorrelationReport {
 r:=CorrelationReport{Status:"review_summary",AsOf:health.AsOf,Dependencies:dependencies(),Links:[]CorrelationLink{},Queue:[]Investigation{},Limitation:"Static lab save dependencies; no distributed tracing. Opening times are detection times, not failure onset. Links are hypotheses, not causal proof. No alert suppression, automatic repair or historical backfill."}
 if scanStatus!="completed"{r.Status="scan_unavailable";return r}
 if validateLedger(l,health.AsOf)!=nil||epoch==""||len(epoch)>64||len(health.Rows)!=int(componentCount){r.Status="invalid_evidence";return r}
 rows:=map[string]Row{}
 for i,v:=range health.Rows{if v.Component!=names[i]{r.Status="invalid_evidence";return r};rows[v.Component]=v}
 var upstream *Incident
 for _,i:=range l.Active{if i.Component=="persistence"&&i.Rule=="repeated_failure"&&i.OpeningEpoch==epoch&&rows[i.Component].Status=="last_cycle_failed"&&rows[i.Component].FailureStreak>=3{v:=i;upstream=&v}}
 classes:=map[uint64]string{}
 for _,i:=range l.Active{
  v:=rows[i.Component]
  rule,_,_:=trigger(v)
  classes[i.ID]="independent_review"
  if i.OpeningEpoch!=epoch||rule==""{classes[i.ID]="retained_context";continue}
  if upstream==nil||i.Component=="persistence"||i.Rule!=rule{continue}
  if rule!="repeated_failure"&&rule!="worker_stale"&&rule!="worker_stopped"{continue}
  gap:=i.OpenedAt.Sub(upstream.OpenedAt)
  if gap<0||gap>CorrelationWindow{continue}
  classification:="possible_downstream_effect"
  if gap==0{classification="co_detected_order_unknown"}
  r.Links=append(r.Links,CorrelationLink{upstream.ID,i.ID,i.Component,int64(gap/time.Second),classification})
  classes[i.ID]=classification
 }
 if len(r.Links)>0{classes[upstream.ID]="shared_dependency_candidate"}
 rank:=func(c string)int{switch c{case "shared_dependency_candidate":return 0;case "possible_downstream_effect","co_detected_order_unknown":return 1;case "independent_review":return 2;default:return 3}}
 for _,i:=range l.Active{_,_,check:=trigger(rows[i.Component]);if check==""{check="Review retained incident and obtain fresh component evidence."};if i.OpeningEpoch!=epoch{check="Review retained incident and obtain fresh component evidence."};r.Queue=append(r.Queue,Investigation{i.ID,i.Component,classes[i.ID],rows[i.Component].Status,check})}
 sort.Slice(r.Links,func(i,j int)bool{return r.Links[i].DownstreamID<r.Links[j].DownstreamID})
 sort.Slice(r.Queue,func(i,j int)bool{a,b:=r.Queue[i],r.Queue[j];if rank(a.Classification)!=rank(b.Classification){return rank(a.Classification)<rank(b.Classification)};return a.ID<b.ID})
 if len(r.Queue)==0{r.Status="no_retained_active_incidents"}
 return r
}
