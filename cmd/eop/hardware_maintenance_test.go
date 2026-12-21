package main

import (
 "encoding/json"
 "testing"
 "time"
 "eop.local/s1lab/internal/thermal"
)
func hardwareMaintenanceFixture(t *testing.T,n time.Time,id string)Device{
 t.Helper()
 zones,_,e:=thermal.Parse([]byte(`[{"active":true,"current_deci_k":3482,"passive_deci_k":3532,"critical_deci_k":3732}]`));if e!=nil{t.Fatal(e)}
 p:=PerformanceSnapshot{id,sourceFixture,n,[]PerformanceSample{{n.Add(-3*time.Minute),9400,1000,1000},{n.Add(-2*time.Minute),9500,1000,1000},{n.Add(-time.Minute),9600,1000,1000}}}
 return Device{ID:id,Performance:&StoredPerformance{p,n},ThermalHealth:&StoredThermalHealth{ThermalHealthSnapshot{id,sourceFixture,n,false,zones},n}}
}
func TestHardwareMaintenanceLifecycle(t *testing.T){
 n:=time.Now().UTC();id:=uuid()
 d:=hardwareMaintenanceFixture(t,n,id)
 if v:=retainHardwareMaintenance(d,"system",n);len(v.MaintenanceTasks)!=0{t.Fatal("unrelated stream")}
 d=retainHardwareMaintenance(d,"thermal",n)
 if len(d.MaintenanceTasks)!=1||d.MaintenanceTasks[0].Opening.Rule!="HW-THERMAL"||d.MaintenanceTasks[0].HardwareOpening==nil{t.Fatal(d.MaintenanceTasks)}
 task:=d.MaintenanceTasks[0].ID
 d=retainHardwareMaintenance(d,"performance",n)
 if len(d.MaintenanceTasks)!=1||d.MaintenanceTasks[0].ID!=task{t.Fatal("duplicate task")}
 s:=State{Devices:map[string]Device{id:d}}
 for _,in:=range []MaintenanceRequest{{0,"assign","team-1",""},{1,"start","",""},{2,"record_action","","inspection_reported"}}{
  var code int;s,_,code=applyMaintenance(s,id,task,in,n);if code!=200{t.Fatal(code)}
 }
 d=s.Devices[id];v:=d.MaintenanceTasks[0]
 if got:=hardwareMaintenanceReassessment(d,v,n);got!="awaiting_post_action_observation"{t.Fatal(got)}
 fresh:=hardwareMaintenanceFixture(t,n.Add(5*time.Minute),id)
 d.Performance=fresh.Performance;d.ThermalHealth=fresh.ThermalHealth
 now:=n.Add(5*time.Minute)
 if got:=hardwareMaintenanceReassessment(d,v,now);got!="signal_persists"{t.Fatal(got)}
 s.Devices[id]=d
 r:=makeMaintenanceReport(s,id,now)
 if r.Total!=1||r.Persists!=1||!r.Tasks[0].CurrentSignal||r.Tasks[0].Verified{t.Fatal(r)}
 var code int;s,v,code=applyMaintenance(s,id,task,MaintenanceRequest{3,"resume","",""},now)
 if code!=200||v.History[3].Outcome!="signal_persists"||v.HardwareOpening==nil{t.Fatal(code,v)}
 raw,e:=json.Marshal(s);if e!=nil{t.Fatal(e)}
 var restored State
 if e=json.Unmarshal(raw,&restored);e!=nil||restored.Devices[id].MaintenanceTasks[0].HardwareOpening==nil{t.Fatal(e)}
}
func TestHardwareMaintenanceNoFalseResolution(t *testing.T){
 n:=time.Now().UTC();d:=retainHardwareMaintenance(hardwareMaintenanceFixture(t,n,uuid()),"thermal",n)
 if len(d.MaintenanceTasks)!=1{t.Fatal(d.MaintenanceTasks)}
 v:=d.MaintenanceTasks[0];v.Stage="awaiting_reassessment";v.ActionAt=&n
 now:=n.Add(5*time.Minute);fresh:=hardwareMaintenanceFixture(t,now,d.ID)
 d.Performance=fresh.Performance;d.ThermalHealth=fresh.ThermalHealth
 for i:=range d.Performance.Snapshot.Samples{d.Performance.Snapshot.Samples[i].CPU=1000}
 if got:=hardwareMaintenanceReassessment(d,v,now);got!="insufficient_post_action_coverage"{t.Fatal(got)}
 d.ThermalHealth.Snapshot.Source=thermalSource
 if got:=hardwareMaintenanceReassessment(d,v,now);got!="evidence_unavailable"{t.Fatal(got)}
 d.Disabled=true
 if got:=hardwareMaintenanceReassessment(d,v,now);got!="evidence_unavailable"{t.Fatal(got)}
}
func TestHardwareMaintenanceSeparateCapacity(t *testing.T){
 n:=time.Now().UTC();d:=hardwareMaintenanceFixture(t,n,uuid())
 for i:=0;i<maintenanceTaskLimit;i++{d.MaintenanceTasks=append(d.MaintenanceTasks,MaintenanceTask{ID:uuid()})}
 d=retainHardwareMaintenance(d,"thermal",n)
 if len(d.MaintenanceTasks)!=maintenanceTaskLimit+1{t.Fatal(len(d.MaintenanceTasks))}
 if got:=proposeMaintenance(d,EarlyWarningSignal{Rule:"EW-CPU",SourceClass:"synthetic"},n);len(got.MaintenanceTasks)!=len(d.MaintenanceTasks){t.Fatal("legacy capacity bypass")}
}
