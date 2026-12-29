package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"eop.local/s1lab/internal/restartknowledge"
)

func TestFleetDiagnosticClusterReport(t *testing.T) {
	n := time.Now().UTC()
	makeDevice := func(source string) Device {
		id := uuid()
		at := n.Add(-10*time.Minute)
		code := uint32(159)
		e := unclean(2,at); e.Bugcheck=&code
		return Device{ID:id,Reliability:&StoredReliability{ReliabilitySnapshot{id,source,n,[]ReliabilityEvent{boot(1,at),e},false},n},Inventory:&StoredInventory{InventorySnapshot{id,source,n,8,16<<30,256<<30},n},Software:&StoredSoftware{SoftwareSnapshot{id,source,n,true,[]SoftwareTuple{{"PrivateEditor","Vendor","1"}}},n}}
	}
	a,b,foreign,disabled:=makeDevice(sourceFixture),makeDevice(sourceFixture),makeDevice(sourceWindows),makeDevice(sourceFixture)
	disabled.Disabled=true
	task:=restartHistoryFixture(n,"synthetic")
	task.History[2].Finding=&restartknowledge.TechnicianFinding{Kind:"evidence_gap_reported",Source:"synthetic"}
	task.History[3].Outcome="signal_persists"
	a.MaintenanceTasks=[]MaintenanceTask{task}
	s:=State{Devices:map[string]Device{a.ID:a,b.ID:b,foreign.ID:foreign,disabled.ID:disabled}}
	r:=makeFleetProactive(s,n)
	v:=r.DiagnosticClusters
	if v==nil||v.Status!="clusters_observed"||v.Registered!=4||v.Excluded!=1||len(v.Sources)!=2||v.Sources[0].Total!=0||v.Sources[1].Total!=1{t.Fatal(v)}
	g:=v.Sources[1].Clusters[0]
	if g.Code!=159||g.Devices!=2||g.InventoryEligible!=2||g.ProfileTotal!=1||g.SoftwareEligible!=2||g.SharedRegistrations!=1||g.ReviewedFinding!=1||g.PersistentFinding!=1||g.GapFinding!=1{t.Fatal(g)}
	q:=v.Sources[1].Investigation
	if q.Status!="review_available"||q.Candidates!=1||len(q.Items)!=1||q.Items[0].Code!=159||q.Items[0].Persistent!=1||q.Items[0].ReportedGaps!=1||q.Items[0].MissingDrivers!=2||len(q.Items[0].Checks)!=4{t.Fatal(q)}
	raw,e:=json.Marshal(v);if e!=nil||strings.Contains(string(raw),a.ID)||strings.Contains(string(raw),"PrivateEditor"){t.Fatal(string(raw),e)}
	var html bytes.Buffer
	if e:=fleetProactiveTemplate.Execute(&html,r);e!=nil||!strings.Contains(html.String(),"Fleet diagnostic clusters")||!strings.Contains(html.String(),"Prioritized cluster investigation"){t.Fatal(e,html.String())}
	b.Reliability.Snapshot.Truncated=true;s.Devices[b.ID]=b
	if v=makeFleetProactive(s,n).DiagnosticClusters;v.Status!="no_repeated_code_cluster_observed_unverified"||v.Excluded!=2{t.Fatal(v)}
}

func TestFleetDiagnosticClusterScanGuard(t *testing.T){
	n:=time.Now().UTC()
	s:=State{Devices:map[string]Device{}}
	for i:=0;i<=restartknowledge.PeerSignatureLimit;i++{id:=uuid();s.Devices[id]=Device{ID:id}}
	r:=makeFleetProactive(s,n)
	if r.Status!="review_summary"||r.DiagnosticClusters==nil||r.DiagnosticClusters.Status!="scan_limit_exceeded"||len(r.DiagnosticClusters.Sources)!=0{t.Fatal(r)}
}
