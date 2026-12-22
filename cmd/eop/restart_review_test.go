package main
import ("testing";"time";"reflect")
func TestRestartReviewItems(t *testing.T){
 n:=time.Date(2026,12,14,0,0,0,0,time.UTC)
 b:=func(id uint64,minute int,code uint32)RestartBootDossier{
  return RestartBootDossier{At:n.Add(time.Duration(minute)*time.Minute),Classification:"bugcheck_associated",BootRecords:[]uint64{id},BugcheckRecords:[]uint64{id+100},SignatureStatus:"single_reported_code",Signatures:[]RestartSignatureReview{{Code:code,RecordIDs:[]uint64{id+100}}}}
 }
 r:=&RestartInvestigationReport{Status:"candidate_review",Boots:[]RestartBootDossier{b(7,90,0x124),b(1,0,0x9f),b(2,10,0x9f),b(3,30,0x9f),b(4,40,0x124),b(5,50,0x124),b(6,70,0x7e)}}
 items:=restartReviewItems(r)
 if len(items)!=2||items[0].Code!=0x9f||items[0].IntervalCount!=2||items[0].MinGapSeconds!=600||items[0].MaxGapSeconds!=1200||!reflect.DeepEqual(items[0].BootRecords,[]uint64{1,2,3})||!reflect.DeepEqual(items[0].SignatureRecords,[]uint64{101,102,103})||items[1].Code!=0x124||items[1].IntervalCount!=1||items[0].NextCheck==""{t.Fatal(items)}
 // Equal counts: the latest observed interval is reviewed first.
 r.Boots=[]RestartBootDossier{b(1,0,0x9f),b(2,10,0x9f),b(3,30,0x124),b(4,40,0x124)}
 items=restartReviewItems(r)
 if len(items)!=2||items[0].Code!=0x124{t.Fatal(items)}
 r.UnassignedRecords=[]uint64{999}
 if len(restartReviewItems(r))!=0{t.Fatal("incomplete evidence")}
 r.UnassignedRecords=nil
 r.Status="evidence_unavailable"
 if len(restartReviewItems(r))!=0||len(restartReviewItems(nil))!=0{t.Fatal("unavailable evidence")}
}
