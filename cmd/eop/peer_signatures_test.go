package main

import (
 "bytes"
 "encoding/json"
 "strings"
 "testing"
 "time"

 "eop.local/s1lab/internal/restartknowledge"
)

func TestPeerSignatureKnowledgeReport(t *testing.T){
 n:=time.Now().UTC()
 makeDevice:=func(code uint32,source string)Device{
  id:=uuid();at:=n.Add(-10*time.Minute)
  e:=unclean(2,at);e.Bugcheck=&code
  return Device{ID:id,Reliability:&StoredReliability{ReliabilitySnapshot{id,source,n,[]ReliabilityEvent{boot(1,at),e},false},n}}
 }
 target:=makeDevice(159,sourceFixture)
 peer:=makeDevice(159,sourceFixture)
 task:=restartHistoryFixture(n,"synthetic")
 task.History[2].Finding=&restartknowledge.TechnicianFinding{Kind:"evidence_gap_reported",Source:"synthetic"}
 task.History[3].Outcome="signal_persists"
 peer.MaintenanceTasks=[]MaintenanceTask{task}
 other:=makeDevice(292,sourceFixture)
 foreign:=makeDevice(159,sourceWindows)
 disabled:=makeDevice(159,sourceFixture);disabled.Disabled=true
 stale:=makeDevice(159,sourceFixture);stale.Reliability.Snapshot.CollectedAt=n.Add(-time.Hour)
 s:=State{Devices:map[string]Device{target.ID:target,peer.ID:peer,other.ID:other,foreign.ID:foreign,disabled.ID:disabled,stale.ID:stale}}
 report:=makeEndpointKnowledge(s,target.ID,n)
 r:=report.PeerSignatures
 if r==nil||r.Status!="matching_numeric_codes_observed"||r.Compared!=2||r.Matched!=1||r.Excluded!=3||len(r.Groups)!=1{t.Fatal(r)}
 g:=r.Groups[0]
 if g.Code!=159||g.Peers!=1||g.ReviewedFindingPeers!=1||g.PersistentFindingPeers!=1||g.GapFindingPeers!=1||g.HistoryUnavailablePeers!=0{t.Fatal(g)}
 raw,e:=json.Marshal(r);if e!=nil||strings.Contains(string(raw),peer.ID){t.Fatal(string(raw),e)}
 var b bytes.Buffer
 if e:=endpointKnowledgeTemplate.Execute(&b,report);e!=nil||!strings.Contains(b.String(),"Cross-endpoint numeric stop-code context"){t.Fatal(e)}
 peer.MaintenanceTasks=append(peer.MaintenanceTasks,task);s.Devices[peer.ID]=peer
 r=makePeerSignatureReview(s,target.ID,n)
 if r.Matched!=1||r.Groups[0].ReviewedFindingPeers!=0||r.Groups[0].HistoryUnavailablePeers!=1{t.Fatal(r)}
 target.Reliability.Snapshot.Truncated=true;s.Devices[target.ID]=target
 if r=makePeerSignatureReview(s,target.ID,n);r.Status!="target_evidence_unavailable"{t.Fatal(r)}
 target.Disabled=true;s.Devices[target.ID]=target
 if makeEndpointKnowledge(s,target.ID,n).PeerSignatures!=nil{t.Fatal("disabled endpoint exposed peer context")}
}

func TestPeerSignatureScanLimit(t *testing.T){
 n:=time.Now().UTC();id:=uuid()
 s:=State{Devices:map[string]Device{id:{ID:id}}}
 for len(s.Devices)<=restartknowledge.PeerSignatureLimit{pid:=uuid();s.Devices[pid]=Device{ID:pid}}
 r:=makePeerSignatureReview(s,id,n)
 if r==nil||r.Status!="scan_limit_exceeded"||len(r.Groups)!=0{t.Fatal(r)}
}

func TestPeerConfigurationCoverage(t *testing.T){
 n:=time.Now().UTC()
 makeDevice:=func()Device{
  id:=uuid();at:=n.Add(-10*time.Minute);code:=uint32(159)
  e:=unclean(2,at);e.Bugcheck=&code
  return Device{ID:id,Reliability:&StoredReliability{ReliabilitySnapshot{id,sourceFixture,n,[]ReliabilityEvent{boot(1,at),e},false},n},
   Inventory:&StoredInventory{InventorySnapshot{id,sourceFixture,n,8,16<<30,256<<30},n},
   Drivers:&StoredDrivers{DriverSnapshot{id,sourceFixture,n,true,[]DriverTuple{{"oem1.inf","1.2"}}},n},
   Software:&StoredSoftware{SoftwareSnapshot{id,sourceFixture,n,true,[]SoftwareTuple{{"Editor","Vendor","1.2"}}},n}}
 }
 target,peer:=makeDevice(),makeDevice()
 s:=State{Devices:map[string]Device{target.ID:target,peer.ID:peer}}
 r:=makeEndpointKnowledge(s,target.ID,n)
 if r.PeerSignatures==nil||len(r.PeerSignatures.Groups)!=1{t.Fatal(r.PeerSignatures)}
 c:=r.PeerSignatures.Groups[0].Configuration
 if c.InventoryCompared!=1||c.SameProfile!=1||c.SoftwareCompared!=1||c.SharedTotal!=1||c.DriverEligiblePeers!=1{t.Fatal(c)}
 var b bytes.Buffer
 if e:=endpointKnowledgeTemplate.Execute(&b,r);e!=nil||!strings.Contains(b.String(),"Configuration context")||!strings.Contains(b.String(),"Editor"){t.Fatal(e,b.String())}
 peer.Inventory.Snapshot.Source=inventoryWindows
 peer.Software.Snapshot.Complete=false
 peer.Drivers.Snapshot.CollectedAt=n.Add(-25*time.Hour)
 s.Devices[peer.ID]=peer
 c=makePeerSignatureReview(s,target.ID,n).Groups[0].Configuration
 if c.InventoryCompared!=0||c.SoftwareCompared!=0||c.SharedTotal!=0||c.DriverEligiblePeers!=0{t.Fatal(c)}
}

func TestPeerConfigurationContrastReport(t *testing.T){
 n:=time.Now().UTC()
 makeDevice:=func(code uint32,cpus int,version string)Device{
  id:=uuid();at:=n.Add(-10*time.Minute)
  e:=unclean(2,at);e.Bugcheck=&code
  return Device{ID:id,Reliability:&StoredReliability{ReliabilitySnapshot{id,sourceFixture,n,[]ReliabilityEvent{boot(1,at),e},false},n},
   Inventory:&StoredInventory{InventorySnapshot{id,sourceFixture,n,cpus,16<<30,256<<30},n},
   Software:&StoredSoftware{SoftwareSnapshot{id,sourceFixture,n,true,[]SoftwareTuple{{"Editor","Vendor",version}}},n}}
 }
 target,matching,other,missing:=makeDevice(159,8,"1"),makeDevice(159,8,"1"),makeDevice(292,4,"2"),makeDevice(292,8,"1")
 missing.Inventory=nil;missing.Software=nil
 s:=State{Devices:map[string]Device{target.ID:target,matching.ID:matching,other.ID:other,missing.ID:missing}}
 report:=makeEndpointKnowledge(s,target.ID,n)
 if report.PeerSignatures==nil||len(report.PeerSignatures.Groups)!=1{t.Fatal(report.PeerSignatures)}
 g:=report.PeerSignatures.Groups[0];v:=g.Contrast
 if v.Status!="descriptive_comparison_available"||v.MatchingPeers!=1||v.OtherPeers!=2||g.Configuration.InventoryCompared!=1||v.Other.InventoryCompared!=1||g.Configuration.SameProfile!=1||v.Other.SameProfile!=0||v.Other.SoftwareCompared!=1||len(v.Registrations)!=1||v.Registrations[0].Matching!=1||v.Registrations[0].Other!=0{t.Fatal(g)}
 var b bytes.Buffer
 if e:=endpointKnowledgeTemplate.Execute(&b,report);e!=nil||!strings.Contains(b.String(),"Comparative configuration context")||!strings.Contains(b.String(),"Code not observed"){t.Fatal(e,b.String())}
}
