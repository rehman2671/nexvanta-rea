package remediationknowledge
import("testing";"time")
func TestWorkerPatterns(t *testing.T){
 r:=Workers([]Worker{{1,"worker_stopped_again"},{2,"worker_progress_observed"},{3,"worker_stopped_again"},{4,"verification_timed_out"},{5,"verification_timed_out"},{6,"restart_authorized"}},true)
 if r.Progress!=1||r.Stopped!=2||r.Timeout!=2||r.Pending!=1||len(r.Recommendations)!=3{t.Fatal(r)}
 if r=Workers([]Worker{{1,"worker_progress_observed"},{1,"worker_stopped_again"}},true);r.Status!="invalid_history"||r.Progress!=0{t.Fatal(r)}
 if r=Workers(nil,false);r.Status!="invalid_history"{t.Fatal(r)}
}
func TestTaskRecurrenceAndOrdinal(t *testing.T){
 n:=time.Date(2026,12,10,12,0,0,0,time.UTC);closed:=n.Add(-48*time.Hour);legacy:=n.Add(-24*time.Hour)
 rows:=[]Task{{3,"persistence","latency_growth",n,nil,[]string{"risk_persists_or_elevated"}},{1,"persistence","latency_growth",closed.Add(-time.Hour),&closed,[]string{"risk_persists_or_elevated","observed_baseline_restored"}},{2,"persistence","latency_growth",legacy.Add(-time.Hour),&legacy,nil},{4,"ingestion","latency_growth",n,nil,nil}}
 r:=Tasks(rows,true,n);if len(r.Groups)!=2{t.Fatal(r)};g:=r.Groups[1]
 if len(g.Recurrences)!=2||g.Recurrences[1].PriorTaskID!=1||g.Attempts[0].Assessed!=2||g.Attempts[0].Persistent!=2||g.Attempts[1].Restored!=1||g.LegacyClosures!=1||g.Active!=1||len(g.Recommendations)!=2{t.Fatal(g)}
 if rows[0].ID!=3{t.Fatal("input mutated")}
 if r=Tasks(rows,false,n);r.Status!="invalid_history"||len(r.Groups)!=0{t.Fatal(r)}
}
func TestRecurrenceWindow(t *testing.T){
 n:=time.Now().UTC();closed:=n.Add(-RecurrenceWindow-time.Second)
 r:=Tasks([]Task{{1,"persistence","latency_growth",closed.Add(-time.Hour),&closed,[]string{"observed_baseline_restored"}},{2,"persistence","latency_growth",n,nil,nil}},true,n)
 if len(r.Groups)!=1||len(r.Groups[0].Recurrences)!=0{t.Fatal(r)}
}
