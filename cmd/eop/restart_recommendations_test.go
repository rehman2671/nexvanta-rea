package main

import (
 "testing"
 "time"
 "strings"
)

func TestRestartRecommendations(t *testing.T) {
 n:=time.Date(2026,12,14,0,0,0,0,time.UTC)
 b:=func(id uint64, minute int, code uint32) RestartBootDossier {
  return RestartBootDossier{At:n.Add(time.Duration(minute)*time.Minute),Classification:"bugcheck_associated",BootRecords:[]uint64{id},BugcheckRecords:[]uint64{id+100},SignatureStatus:"single_reported_code",Signatures:[]RestartSignatureReview{{Code:code,RecordIDs:[]uint64{id+100}}}}
 }
 for _,tc:=range []struct{code uint32; area, evidence string}{
  {0x9f,"driver_power_transition","Sleep/resume"},
  {0x124,"hardware_error_reporting","WHEA"},
  {0x116,"graphics_timeout","Graphics dump"},
  {0x1a,"memory_management","Approved memory"},
  {0x133,"kernel_latency","DPC/interrupt"},
  {0x7e,"kernel_exception","Exception parameters"},
  {0xfedcba,"unclassified","Official stop-code"},
 } {
  r:=&RestartInvestigationReport{Status:"candidate_review",Boots:[]RestartBootDossier{b(1,0,tc.code),b(2,30,tc.code)}}
  got:=restartRecommendations(r)
  if len(got)!=1||got[0].Code!=tc.code||got[0].ReviewArea!=tc.area||!strings.Contains(strings.Join(got[0].RequestedEvidence," "),tc.evidence)||len(got[0].BootRecords)!=2||len(got[0].SignatureRecords)!=2||got[0].SignatureRecords[0]!=101||got[0].NextCheck==""||got[0].Limitation=="" {t.Fatal(tc,got)}
  if (tc.area=="unclassified")!=(got[0].Reference==""){t.Fatal("unexpected reference",got)}
  r.UnassignedRecords=[]uint64{9}
  if len(restartRecommendations(r))!=0 {t.Fatal("incomplete evidence")}
  r.UnassignedRecords=nil
  r.Boots[1].SignatureStatus="multiple_reported_codes_unresolved"
  if len(restartRecommendations(r))!=0 {t.Fatal("ambiguous evidence")}
 }
 if len(restartRecommendations(nil))!=0{t.Fatal("nil report")}
}
