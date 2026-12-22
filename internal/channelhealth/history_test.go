package channelhealth

import (
 "encoding/json"
 "strings"
 "testing"
 "time"
)
func TestHistoryRecoveryAndReceiverChange(t *testing.T){
 now:=time.Now().UTC();key:=strings.Repeat("a",64)
 h,err:=BindHistory(History{},key,now);if err!=nil{t.Fatal(err)}
 h,err=Observe(h,key,"incident-a",Unavailable,"closed",now);if err!=nil{t.Fatal(err)}
 before:=h
 h,err=Observe(h,key,"incident-b",Unavailable,"open",now.Add(time.Second));if err!=nil{t.Fatal(err)}
 if len(before.Episodes[0].IncidentSample)!=1||before.Episodes[0].UnavailableAttempts!=1{t.Fatal("mutated old state")}
 h,err=Observe(h,key,"incident-b",NotSent,"open",now.Add(2*time.Second));if err!=nil{t.Fatal(err)}
 h,err=Observe(h,key,"incident-b",Rejected,"closed",now.Add(3*time.Second));if err!=nil{t.Fatal(err)}
 r:=BuildHistory(h,now.Add(3*time.Second))
 if r.ReachableRejections!=1||r.AcceptedRecoveries!=0||r.Episodes[0].ObservationSpanSeconds!=3||r.Episodes[0].BreakerOpenedAt==nil{t.Fatal(r)}
 h,err=Observe(h,key,"incident-a",Unavailable,"open",now.Add(4*time.Second));if err!=nil{t.Fatal(err)}
 h,err=BindHistory(h,strings.Repeat("b",64),now.Add(5*time.Second));if err!=nil{t.Fatal(err)}
 raw,err:=json.Marshal(h);if err!=nil{t.Fatal(err)}
 var restored History;if err=json.Unmarshal(raw,&restored);err!=nil{t.Fatal(err)}
 r=BuildHistory(restored,now.Add(5*time.Second))
 if r.Epoch!=2||r.ReceiverChanges!=1||r.Active!=0||r.Episodes[0].ObservationSpanSeconds!=0{t.Fatal(r)}
 if _,err=Observe(restored,key,"incident-a",Accepted,"closed",now.Add(6*time.Second));err==nil{t.Fatal("old receiver accepted")}
}
func TestHistoryBounds(t *testing.T){
 now:=time.Now().UTC();key:=strings.Repeat("a",64)
 h,err:=BindHistory(History{},key,now);if err!=nil{t.Fatal(err)}
 for i:=0;i<EpisodeLimit+1;i++{
  h,err=Observe(h,key,"i",Unavailable,"open",now);if err!=nil{t.Fatal(err)}
  h,err=Observe(h,key,"i",Accepted,"closed",now);if err!=nil{t.Fatal(err)}
 }
 r:=BuildHistory(h,now);if len(r.Episodes)!=EpisodeLimit||r.Evicted!=1||r.AcceptedRecoveries!=EpisodeLimit{t.Fatal(r)}
}
