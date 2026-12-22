package main

import ("reflect";"testing")

func TestRestartEvidenceQuality(t *testing.T){
 r:=&RestartInvestigationReport{Status:"candidate_review",SourceClass:"synthetic",Boots:[]RestartBootDossier{{BootRecords:[]uint64{3,1,1},BugcheckRecords:[]uint64{4,2},Signatures:[]RestartSignatureReview{{Code:159,RecordIDs:[]uint64{4,2,99}}},MissingEvidence:[]string{"Crash dump","Crash dump"}}}}
 q:=restartEvidenceQuality(r)
 if q.Status!="bounded_observations"||q.RootCauseStatus!="unverified"||q.SourceClass!="synthetic"||!reflect.DeepEqual(q.BootRecords,[]uint64{1,3})||!reflect.DeepEqual(q.SignatureRecords,[]uint64{2,4})||len(q.UnverifiedChecks)!=2{t.Fatal(q)}
 r.Boots[0].SignatureStatus="multiple_reported_codes_unresolved"
 q=restartEvidenceQuality(r)
 if q.Status!="conflicting_observations"||!reflect.DeepEqual(q.ConflictRecords,[]uint64{1,2,3,4}){t.Fatal(q)}
 r.UnassignedRecords=[]uint64{8,7,8}
 q=restartEvidenceQuality(r)
 if q.Status!="association_incomplete"||!reflect.DeepEqual(q.UnassignedRecords,[]uint64{7,8})||len(q.ConflictRecords)!=4{t.Fatal(q)}
 for _,status:=range []string{"evidence_unavailable","stale_or_future_snapshot","incomplete_snapshot"}{r.Status=status;q=restartEvidenceQuality(r);if q.Status!="evidence_unavailable"||len(q.BootRecords)!=0||len(q.SignatureRecords)!=0||len(q.ConflictRecords)!=0{t.Fatal(q)}}
 r.Status="candidate_review";r.SourceClass="unknown"
 if q=restartEvidenceQuality(r);q.Status!="evidence_unavailable"||len(q.BootRecords)!=0{t.Fatal(q)}
 r.SourceClass="native";r.Boots=nil;r.UnassignedRecords=nil
 if q=restartEvidenceQuality(r);q.Status!="no_eligible_boot_observations"||q.RootCauseStatus!="unverified"{t.Fatal(q)}
 if q=restartEvidenceQuality(nil);q.Status!="evidence_unavailable"{t.Fatal(q)}
}
