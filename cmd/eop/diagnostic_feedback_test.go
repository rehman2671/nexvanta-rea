package main

import (
 "bytes"
 "strings"
 "testing"
 "time"
)

func TestReviewedFeedbackScope(t *testing.T){
 n:=time.Now().UTC()
 task:=restartHistoryFixture(n,"synthetic")
 attempts,ok:=knowledgeAttempts(task,n)
 if !ok||len(attempts)!=1{t.Fatal(attempts)}
 signals:=[]EarlyWarningSignal{{Rule:"EW-CPU",SourceClass:"synthetic",At:n},{Rule:"EW-RESTART",SourceClass:"native",At:n},{Rule:"EW-RESTART",SourceClass:"synthetic",At:attempts[0].ReviewedAt}}
 r:=makeReviewedFeedback(task,attempts,signals,n)
 if r.Status!="no_additional_checks"||r.Reviewed!=1||len(r.Checks)!=0{t.Fatal(r)}
 signals=append(signals,EarlyWarningSignal{Rule:"EW-RESTART",SourceClass:"synthetic",At:n})
 r=makeReviewedFeedback(task,attempts,signals,n)
 if r.Status!="review_available"||len(r.Checks)!=1||r.Checks[0].Kind!="later_signal_after_quiet"{t.Fatal(r)}
 var b bytes.Buffer
 if e:=endpointKnowledgeTemplate.Execute(&b,EndpointKnowledgeReport{Tasks:[]DiagnosticKnowledgeTask{{Feedback:r}}});e!=nil||!strings.Contains(b.String(),"Reviewed maintenance feedback")||!strings.Contains(b.String(),"Action revision 3"){t.Fatal(e,b.String())}
 b.Reset()
 if e:=unifiedDiagnosticTemplate.Execute(&b,UnifiedDiagnosticReport{RestartInvestigation:&RestartInvestigationReport{MaintenanceContext:&RestartMaintenanceContext{Feedback:r}}});e!=nil||!strings.Contains(b.String(),"Reviewed maintenance feedback"){t.Fatal(e,b.String())}
}
