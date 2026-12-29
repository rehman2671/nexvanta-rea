package main

import (
 "bytes"
 "strings"
 "testing"
 "time"
)

func restartHistoryFixture(n time.Time,source string) MaintenanceTask {
 opened:=n.Add(-96*time.Hour)
 action:=n.Add(-72*time.Hour)
 reviewed:=n.Add(-time.Hour)
 return MaintenanceTask{
  ID:uuid(),Opening:EarlyWarningSignal{Rule:"EW-RESTART",SourceClass:source},OpenedAt:opened,Stage:"investigating",Revision:4,Assignee:"team-1",
  History:[]MaintenanceEvent{
   {Revision:1,At:opened,Actor:"lab-admin",Action:"assign",Assignee:"team-1"},
   {Revision:2,At:opened,Actor:"lab-admin",Action:"start",Assignee:"team-1"},
   {Revision:3,At:action,Actor:"lab-admin",Action:"record_action",Assignee:"team-1",Disposition:"maintenance_attempt_reported"},
   {Revision:4,At:reviewed,Actor:"lab-admin",Action:"resume",Assignee:"team-1",Outcome:"no_current_signal_unverified"},
  },
 }
}

func TestRestartMaintenanceContextIntegrated(t *testing.T){
 n:=time.Now().UTC()
 id:=uuid()
 at:=n.Add(-10*time.Minute)
 code:=uint32(159)
 m:=unclean(2,at);m.Bugcheck=&code
 s:=&StoredReliability{ReliabilitySnapshot{id,sourceFixture,n,[]ReliabilityEvent{boot(1,at),m},false},n}
 syntheticTask:=restartHistoryFixture(n,"synthetic")
 actionAt:=syntheticTask.History[2].At
 syntheticTask.History[2].RestartBaseline=&RestartActionBaseline{SourceClass:"synthetic",CollectedAt:actionAt.Add(-time.Minute),ReceivedAt:actionAt.Add(-time.Minute),Signatures:[]RestartBaselineSignature{{Code:159,BootRecord:100,EvidenceRecords:[]uint64{101}}}}
 d:=Device{ID:id,Reliability:s,MaintenanceTasks:[]MaintenanceTask{syntheticTask,restartHistoryFixture(n,"native")}}
 u:=makeUnifiedDiagnostics(d,n)
 r:=u.RestartInvestigation
 if r==nil||r.MaintenanceContext==nil{t.Fatal(r)}
 h:=r.MaintenanceContext
 if h.Status!="retained_rule_history"||h.TaskID!=d.MaintenanceTasks[0].ID||len(h.Attempts)!=1{t.Fatal(h)}
 a:=h.Attempts[0]
 if a.Verified||a.Outcome!="no_current_signal_unverified"||len(a.LaterBootRecords)!=1||a.LaterBootRecords[0]!=1||a.SignatureComparison!="later_same_numeric_code_observed"||len(a.LaterSameCode)!=1{t.Fatal(a)}
 var html bytes.Buffer
 if err:=unifiedDiagnosticTemplate.Execute(&html,u);err!=nil||!strings.Contains(html.String(),"Historical restart maintenance context")||!strings.Contains(html.String(),"no_current_signal_unverified"){t.Fatal(err)}
 d.MaintenanceTasks=d.MaintenanceTasks[1:]
 h=makeUnifiedDiagnostics(d,n).RestartInvestigation.MaintenanceContext
 if h.Status!="history_not_available_in_input"||len(h.Attempts)!=0{t.Fatal(h)}
 d.Disabled=true
 if makeUnifiedDiagnostics(d,n).RestartInvestigation!=nil{t.Fatal("disabled endpoint leaked history")}
}

func TestRestartMaintenanceContextEvidenceGates(t *testing.T){
 n:=time.Now().UTC()
 task:=restartHistoryFixture(n,"synthetic")
 d:=Device{ID:uuid(),MaintenanceTasks:[]MaintenanceTask{task}}
 r:=&RestartInvestigationReport{SourceClass:"synthetic",Status:"candidate_review",Boots:[]RestartBootDossier{
  {At:n.Add(-2*time.Hour),Classification:"bugcheck_associated",BootRecords:[]uint64{1}},
  {At:n.Add(-time.Hour),Classification:"unclean_associated",BootRecords:[]uint64{2}},
  {At:n.Add(-time.Minute),Classification:"ambiguous_boot_anchors",BootRecords:[]uint64{3,4}},
  {At:n.Add(-time.Minute),Classification:"unclean_associated",BootRecords:[]uint64{5}},
  {At:n.Add(time.Minute),Classification:"unclean_associated",BootRecords:[]uint64{6}},
 }}
 h:=makeRestartMaintenanceContext(d,r,n)
 if len(h.Attempts)!=1||len(h.Attempts[0].LaterBootRecords)!=1||h.Attempts[0].LaterBootRecords[0]!=5{t.Fatal(h)}
 r.UnassignedRecords=[]uint64{99}
 h=makeRestartMaintenanceContext(d,r,n)
 if len(h.Attempts)!=1||len(h.Attempts[0].LaterBootRecords)!=0{t.Fatal(h)}
 r.SourceClass="unknown"
 h=makeRestartMaintenanceContext(d,r,n)
 if h.Status!="source_unavailable"||len(h.Attempts)!=0{t.Fatal(h)}
 r.SourceClass="synthetic"
 d.MaintenanceTasks=append(d.MaintenanceTasks,task)
 h=makeRestartMaintenanceContext(d,r,n)
 if h.Status!="history_invalid"||len(h.Attempts)!=0{t.Fatal(h)}
 d.MaintenanceTasks=d.MaintenanceTasks[:1]
 d.MaintenanceTasks[0].History[3].Outcome="verified_fix"
 h=makeRestartMaintenanceContext(d,r,n)
 if h.Status!="history_invalid"||len(h.Attempts)!=0{t.Fatal(h)}
}
