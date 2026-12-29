package restartknowledge

import (
 "sort"
 "time"
)

const TemporalWindow = 5*time.Minute
const temporalBootLimit = 32
const temporalApplicationLimit = 8

type TimedRecord struct {
 At time.Time `json:"at"`
 Record uint64 `json:"record_id"`
}
type TimedResource struct {
 At time.Time `json:"at"`
 CPU int `json:"cpu_bp"`
 RAM int `json:"ram_bp"`
}
type NearbyApplication struct {
 TimedRecord
 Relation string `json:"relation"`
}
type BootTimeline struct {
 Boot TimedRecord `json:"boot"`
 PriorPressure PriorPressureReview `json:"prior_pressure"`
 Before *TimedResource `json:"nearest_sample_before,omitempty"`
 Equal *TimedResource `json:"sample_at_same_time,omitempty"`
 After *TimedResource `json:"nearest_sample_after,omitempty"`
 Applications []NearbyApplication `json:"nearby_application_markers"`
 ApplicationTotal int `json:"application_total"`
 ApplicationTruncated bool `json:"application_truncated"`
}
type TemporalTimeline struct {
 Status string `json:"status"`
 ResourceEligible bool `json:"resource_eligible"`
 ApplicationEligible bool `json:"application_eligible"`
 Total int `json:"boot_total"`
 Truncated bool `json:"boot_truncated"`
 Boots []BootTimeline `json:"boots"`
 RecurringContext *RecurringContext `json:"recurring_context,omitempty"`
 Limitation string `json:"limitation"`
}

// BuildTemporalTimeline receives only validated, same-source observations.
// Proximity is a review aid; a record may appear near more than one boot.
func BuildTemporalTimeline(boots, apps []TimedRecord, samples []TimedResource, resourceEligible, applicationEligible bool) TemporalTimeline {
 out:=TemporalTimeline{Status:"invalid_evidence",ResourceEligible:resourceEligible,ApplicationEligible:applicationEligible,Boots:[]BootTimeline{},Limitation:"Five-minute window around a boot observation, not failure onset. Equal timestamps do not establish order. Nearby markers may repeat across boot windows; no event assignment, continuous coverage, or cause is established."}
 if len(boots)>100||len(apps)>100||len(samples)>256||(!resourceEligible&&len(samples)>0)||(!applicationEligible&&len(apps)>0){return out}
 validRecords:=func(rows []TimedRecord)bool{
  seen:=map[uint64]bool{}
  for _,v:=range rows{if v.Record==0||v.At.IsZero()||seen[v.Record]{return false};seen[v.Record]=true}
  return true
 }
 if !validRecords(boots)||!validRecords(apps){return out}
 times:=map[time.Time]bool{}
 for _,v:=range samples{at:=v.At.UTC();if at.IsZero()||times[at]||v.CPU<0||v.CPU>10000||v.RAM<0||v.RAM>10000{return out};times[at]=true}
 bs:=append([]TimedRecord{},boots...);as:=append([]TimedRecord{},apps...)
 sort.Slice(bs,func(i,j int)bool{if bs[i].At.Equal(bs[j].At){return bs[i].Record<bs[j].Record};return bs[i].At.After(bs[j].At)})
 sort.Slice(as,func(i,j int)bool{if as[i].At.Equal(as[j].At){return as[i].Record<as[j].Record};return as[i].At.Before(as[j].At)})
 out.Total=len(bs);out.Truncated=len(bs)>temporalBootLimit
 if out.Truncated{bs=bs[:temporalBootLimit]}
 out.Status="no_boot_candidates"
 if len(bs)>0{out.Status="review_available"}
 for _,b:=range bs{
  row:=BootTimeline{Boot:b,PriorPressure:priorPressure(b.At,samples,resourceEligible),Applications:[]NearbyApplication{}}
  for _,s:=range samples{
   delta:=s.At.Sub(b.At);if delta < -TemporalWindow||delta>TemporalWindow{continue}
   v:=s
   switch{case delta<0:if row.Before==nil||v.At.After(row.Before.At){row.Before=&v};case delta==0:row.Equal=&v;default:if row.After==nil||v.At.Before(row.After.At){row.After=&v}}
  }
  for _,a:=range as{
   delta:=a.At.Sub(b.At);if delta < -TemporalWindow||delta>TemporalWindow{continue}
   row.ApplicationTotal++
   if len(row.Applications)>=temporalApplicationLimit{continue}
   relation:="same_timestamp";if delta<0{relation="before_boot_observation"}else if delta>0{relation="after_boot_observation"}
   row.Applications=append(row.Applications,NearbyApplication{a,relation})
  }
  row.ApplicationTruncated=row.ApplicationTotal>len(row.Applications)
  out.Boots=append(out.Boots,row)
 }
 recurrence:=recurringContext(out)
 out.RecurringContext=&recurrence
 return out
}
