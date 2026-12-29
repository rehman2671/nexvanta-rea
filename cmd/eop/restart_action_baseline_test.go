package main

import (
 "encoding/json"
 "testing"
 "time"
)

func TestRestartActionBaselineCaptureAndComparison(t *testing.T){
 n:=time.Now().UTC()
 id:=uuid()
 code:=uint32(159)
 at:=n.Add(-10*time.Minute)
 m:=unclean(2,at);m.Bugcheck=&code
 d:=Device{ID:id,Reliability:&StoredReliability{ReliabilitySnapshot{id,sourceFixture,n,[]ReliabilityEvent{boot(1,at),m},false},n}}
 task:=MaintenanceTask{Opening:EarlyWarningSignal{Rule:"EW-RESTART",SourceClass:"synthetic"}}
 baseline:=captureRestartActionBaseline(d,task,n)
 if baseline==nil||len(baseline.Signatures)!=1||baseline.Signatures[0].Code!=159||baseline.Signatures[0].BootRecord!=1{t.Fatal(baseline)}
 raw,e:=json.Marshal(MaintenanceEvent{Action:"record_action",At:n,RestartBaseline:baseline});if e!=nil{t.Fatal(e)}
 var saved MaintenanceEvent
 if e=json.Unmarshal(raw,&saved);e!=nil||!validRestartActionBaseline(saved.RestartBaseline,"EW-RESTART","synthetic",saved.Action,saved.At){t.Fatal(e,saved)}
 reviewed:=n.Add(49*time.Hour);now:=reviewed.Add(time.Minute)
 later:=unclean(4,now);later.Bugcheck=&code
 d.Reliability=&StoredReliability{ReliabilitySnapshot{id,sourceFixture,now,[]ReliabilityEvent{boot(3,now),later},false},now}
 r:=makeUnifiedDiagnostics(d,now).RestartInvestigation
 status,matches:=compareRestartActionBaseline(d,r,saved.RestartBaseline,reviewed,now)
 if status!="later_same_numeric_code_observed"||len(matches)!=1||matches[0].BootRecord!=3{t.Fatal(status,matches)}
 r.UnassignedRecords=[]uint64{99}
 if status,matches=compareRestartActionBaseline(d,r,saved.RestartBaseline,reviewed,now);status!="comparison_unavailable"||len(matches)!=0{t.Fatal(status,matches)}
 if validRestartActionBaseline(saved.RestartBaseline,"EW-APP","synthetic","record_action",n)||validRestartActionBaseline(saved.RestartBaseline,"EW-RESTART","native","record_action",n)||validRestartActionBaseline(saved.RestartBaseline,"EW-RESTART","synthetic","resume",n){t.Fatal("invalid baseline accepted")}
 if status,_=compareRestartActionBaseline(d,r,nil,reviewed,now);status!="baseline_unavailable"{t.Fatal(status)}
}

func TestApplyMaintenanceRetainsRestartActionBaseline(t *testing.T){
 n:=time.Now().UTC()
 id,taskID:=uuid(),uuid()
 at:=n.Add(-10*time.Minute)
 code:=uint32(159)
 marker:=unclean(2,at);marker.Bugcheck=&code
 d:=Device{ID:id,Reliability:&StoredReliability{ReliabilitySnapshot{id,sourceFixture,n,[]ReliabilityEvent{boot(1,at),marker},false},n}}
 task:=MaintenanceTask{ID:taskID,Opening:EarlyWarningSignal{Rule:"EW-RESTART",SourceClass:"synthetic"},OpenedAt:n.Add(-time.Hour),Stage:"investigating",Revision:2,Assignee:"team-1",History:[]MaintenanceEvent{{Revision:1,At:n.Add(-time.Hour),Actor:"lab-admin",Action:"assign",Assignee:"team-1"},{Revision:2,At:n.Add(-time.Minute),Actor:"lab-admin",Action:"start",Assignee:"team-1"}}}
 d.MaintenanceTasks=[]MaintenanceTask{task}
 s:=State{Devices:map[string]Device{id:d}}
 next,got,status:=applyMaintenance(s,id,taskID,MaintenanceRequest{ExpectedRevision:2,Action:"record_action",Disposition:"maintenance_attempt_reported"},n)
 if status!=200||len(got.History)!=3||got.History[2].RestartBaseline==nil||len(got.History[2].RestartBaseline.Signatures)!=1||got.History[2].RestartBaseline.Signatures[0].Code!=159{t.Fatal(status,got)}
 if _,ok:=knowledgeAttempts(got,n);!ok{t.Fatal("retained action baseline invalidated maintenance history")}
 if next.Devices[id].MaintenanceTasks[0].History[2].RestartBaseline==nil{t.Fatal("baseline not retained in state")}
}
