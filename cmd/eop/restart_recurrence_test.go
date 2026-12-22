package main

import (
 "testing"
 "time"
 "bytes"
 "strings"
)

func TestRestartRecurrenceTimeline(t *testing.T) {
 n:=time.Date(2026,12,14,0,0,0,0,time.UTC)
 makeBoot:=func(id uint64, mins int, code uint32) RestartBootDossier {
  return RestartBootDossier{At:n.Add(time.Duration(mins)*time.Minute),Classification:"bugcheck_associated",BootRecords:[]uint64{id},BugcheckRecords:[]uint64{id+100},SignatureStatus:"single_reported_code",Signatures:[]RestartSignatureReview{{Code:code,RecordIDs:[]uint64{id+100}}}}
 }
 a,b,c:=makeBoot(1,0,0x9f),makeBoot(2,10,0x9f),makeBoot(3,30,0x9f)
 r:=&RestartInvestigationReport{Status:"candidate_review",Boots:[]RestartBootDossier{c,a,b}}
 x:=restartRecurrenceIntervals(r)
 if len(x)!=2 || x[0].GapSeconds!=600 || x[1].GapSeconds!=1200 || x[0].EarlierRecord!=1 || x[1].LaterRecord!=3 || r.Boots[0].BootRecords[0]!=3 {t.Fatal(x)}
 r.RecurrenceIntervals=x
 var html bytes.Buffer
 if err:=unifiedDiagnosticTemplate.Execute(&html,UnifiedDiagnosticReport{RestartInvestigation:r});err!=nil || !strings.Contains(html.String(),"600 seconds"){t.Fatal(err,html.String())}
 b.Signatures=[]RestartSignatureReview{{Code:0x124,RecordIDs:[]uint64{102}}}
 r.Boots=[]RestartBootDossier{a,b,c}
 if len(restartRecurrenceIntervals(r))!=0 {t.Fatal("bridged different signature")}
 b.SignatureStatus="multiple_reported_codes_unresolved"
 r.Boots=[]RestartBootDossier{a,b,c}
 if len(restartRecurrenceIntervals(r))!=0 {t.Fatal("bridged ambiguous boot")}
 r.Boots=[]RestartBootDossier{a,c}
 r.UnassignedRecords=[]uint64{9}
 if len(restartRecurrenceIntervals(r))!=0 {t.Fatal("incomplete evidence")}
 r.UnassignedRecords=nil
 r.Status="evidence_unavailable"
 if len(restartRecurrenceIntervals(r))!=0 {t.Fatal("unavailable evidence")}
 r.Status="candidate_review"
 b=makeBoot(2,0,0x9f)
 r.Boots=[]RestartBootDossier{a,b,c}
 if len(restartRecurrenceIntervals(r))!=0 {t.Fatal("tied anchors")}
}
