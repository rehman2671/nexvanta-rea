package hardwarecorrelation

import (
 "testing"
 "time"
)
func TestRulesAndSourceIsolation(t *testing.T){
 n:=time.Date(2026,12,9,0,0,0,0,time.UTC)
 s:=[]Signal{{"native","storage_provider",n,1,0,"warning"},{"native","storage_event",n.Add(-time.Minute),10,0,"storage_io_review"},{"native","thermal_zone",n,2,0,"near_passive_trip"},{"synthetic","cpu_pressure",n,1,0,"cpu"},{"native","whea_event",n.Add(-2*time.Minute),11,12,"whea_18_review"},{"native","unexpected_boot",n.Add(-time.Minute),12,12,"unclean_associated"}}
 r:=Evaluate(n,s)
 if r.Status!="correlated_review_findings"||len(r.Findings)!=2||r.Findings[0].Code!="storage_provider_and_io_markers"||r.Findings[1].Code!="whea_and_unexpected_boot"{t.Fatal(r)}
 s[3].Source="native";r=Evaluate(n,s)
 if len(r.Findings)!=3||r.Findings[1].Code!="thermal_and_cpu_pressure"{t.Fatal(r)}
 s[4].Boot=13;s[1].At=n.Add(-31*time.Minute);s[3].At=n.Add(-6*time.Minute)
 if r=Evaluate(n,s);r.Status!="no_supported_pair"||len(r.Findings)!=0{t.Fatal(r)}
}
func TestFreshnessBoundsAndClosestPair(t *testing.T){
 n:=time.Now().UTC()
 s:=[]Signal{{"native","storage_provider",n,1,0,"warning"},{"native","storage_event",n.Add(-2*time.Minute),2,0,"io"},{"native","storage_event",n.Add(-time.Minute),3,0,"io"},{"native","storage_event",n.Add(-time.Minute),4,0,"io"}}
 r:=Evaluate(n,s);if len(r.Findings)!=1||r.Findings[0].Evidence[1].Ref!=3{t.Fatal(r)}
 s[0].At=n.Add(-16*time.Minute);if r=Evaluate(n,s);len(r.Findings)!=0{t.Fatal(r)}
 s[0].At=n.Add(time.Second);if r=Evaluate(n,s);len(r.Findings)!=0{t.Fatal(r)}
 if r=Evaluate(n,make([]Signal,MaxSignals+1));r.Status!="evidence_unavailable"{t.Fatal(r)}
}
