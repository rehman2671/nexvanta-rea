package endpointreview

import (
 "fmt"
 "testing"
 "time"
)

func TestWorkbenchReferences(t *testing.T){
 sources:=[]string{"native","synthetic","native"}
 if !ValidReferences(sources,"native",[]int{0,2},[]int{2}){t.Fatal("valid overlapping roles rejected")}
 for _,refs:=range [][]int{{},{-1},{3},{1},{0,0}}{if ValidReferences(sources,"native",refs,nil){t.Fatal("invalid support accepted",refs)}}
 if ValidReferences(sources,"native",[]int{0},[]int{1})||ValidReferences(sources,"unknown",[]int{0},nil){t.Fatal("cross-source evidence accepted")}
}
func TestWorkbenchTimeline(t *testing.T){
 now:=time.Now().UTC();events:=[]EvidenceEvent{}
 for i:=0;i<105;i++{events=append(events,EvidenceEvent{now.Add(-time.Duration(i)*time.Second),"native","boot",fmt.Sprint(i)})}
 events=append(events,events[0],EvidenceEvent{now.Add(time.Second),"native","future","future"},EvidenceEvent{time.Time{},"synthetic","missing","missing"})
 r:=BuildTimeline(events,now)
 if r.Status!="partial"||r.Rejected!=2||r.Omitted!=5||len(r.Events)!=100||r.Events[0].Reference!="99"||r.Events[99].Reference!="0"||events[0].Reference!="0"{t.Fatal(r)}
 if BuildTimeline(nil,now).Status!="no_timestamped_evidence"||BuildTimeline(make([]EvidenceEvent,TimelineInputLimit+1),now).Status!="unavailable"{t.Fatal("invalid coverage status")}
 tied:=BuildTimeline([]EvidenceEvent{{now,"synthetic","boot","2"},{now,"native","boot","1"}},now)
 if tied.Events[0].Source!="native"||len(tied.Events)!=2{t.Fatal(tied)}
}
