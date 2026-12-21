package hardwarecorrelation

import (
 "encoding/json"
 "fmt"
 "testing"
)
func TestFleetAggregation(t *testing.T){
 storage,thermal:=rules[0].code,rules[1].code
 in:=[]FleetEndpoint{
  {ID:"b",Eligible:[]string{"native","synthetic"},Findings:[]Finding{{Code:storage,Source:"native",Priority:"priority_review"},{Code:storage,Source:"native",Priority:"priority_review"},{Code:thermal,Source:"synthetic",Priority:"review"}},Tasks:[]FleetTask{{"t1",storage,"native","assigned"}}},
  {ID:"a",Tasks:[]FleetTask{{"t2",storage,"native","proposed"},{"t3",storage,"native","assigned"}}},
  {ID:"c",Eligible:[]string{"native"}},
 }
 r:=AggregateFleet(in)
 if r.Current!=1||r.EligibleNoCurrent!=1||r.Unavailable!=1||r.InvalidTasks!=1||len(r.Sources)!=2{t.Fatal(r)}
 n,s:=r.Sources[0],r.Sources[1]
 if n.Current!=1||s.Current!=1||n.Retained!=2||n.HistoricalOnly!=1||n.Groups[0].Current!=1||n.Queue[0].DeviceID!="b"||n.Queue[1].Priority!="historical_task_review"{t.Fatal(r)}
 a,_:=json.Marshal(r);b,_:=json.Marshal(AggregateFleet([]FleetEndpoint{in[2],in[0],in[1]}));if string(a)!=string(b){t.Fatal("unstable result")}
 if r=AggregateFleet([]FleetEndpoint{in[0],in[0]});r.Status!="invalid_projection"{t.Fatal(r)}
}
func TestFleetBounds(t *testing.T){
 in:=[]FleetEndpoint{}
 for i:=0;i<FleetQueueLimit+3;i++{in=append(in,FleetEndpoint{ID:fmt.Sprintf("%03d",i),Findings:[]Finding{{Code:rules[0].code,Source:"native",Priority:"priority_review"}}})}
 r:=AggregateFleet(in);s:=r.Sources[0]
 if r.Current!=103||s.Groups[0].Current!=103||len(s.Groups[0].Sample)!=10||len(s.Queue)!=100||s.Omitted!=3{t.Fatal(r)}
 if r=AggregateFleet(make([]FleetEndpoint,FleetLimit+1));r.Status!="scan_limit_exceeded"||len(r.Sources)!=0{t.Fatal(r)}
}
