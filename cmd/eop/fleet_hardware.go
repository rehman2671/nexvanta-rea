package main

import (
 "html/template"
 "net/http"
 "time"
 "eop.local/s1lab/internal/hardwarecorrelation"
)

type FleetHardwareReport struct{
 hardwarecorrelation.FleetReport
 AsOf time.Time `json:"as_of"`
 Registered int `json:"registered_devices"`
 Enabled int `json:"enabled_devices"`
 Disabled int `json:"disabled_devices"`
 InvalidIdentity int `json:"invalid_identity_devices"`
 ExcludedTasks int `json:"excluded_invalid_hardware_tasks"`
 Limitation string `json:"limitation"`
}
func makeFleetHardware(s State,now time.Time)FleetHardwareReport{
 r:=FleetHardwareReport{AsOf:now,Registered:len(s.Devices),Limitation:"Read-only bounded lab scan. Source labels are assertions, not attestation. Current counts require a qualifying pair; eligible context may be only one stream. Invalid identities excluded from current/eligible/unavailable counts. Native and synthetic source rows and rule groups can overlap. Retained tasks are historical workflow records, not necessarily current faults. Review order is not a calibrated risk score. No common component inference, automatic repair, task creation on read, or verified recovery. Queue capped at 100 rows per source; group samples capped at 10."}
 r.Sources=[]hardwarecorrelation.FleetSource{}
 if len(s.Devices)>fleetMaxDevices||len(s.Devices)>hardwarecorrelation.FleetLimit{r.Status="scan_limit_exceeded";return r}
 endpoints:=[]hardwarecorrelation.FleetEndpoint{}
 for id,d:=range s.Devices{
  if d.Disabled{r.Disabled++;continue}
  r.Enabled++
  if d.ID!=id||!uuidRE.MatchString(id){r.InvalidIdentity++;continue}
  u:=makeUnifiedDiagnostics(d,now)
  x:=hardwarecorrelation.FleetEndpoint{ID:id}
  eligible:=map[string]bool{}
  for _,c:=range u.Coverage{if c.Stream=="system"||c.Stream=="performance"{eligible[c.Status]=true}}
  if v:=u.StorageHealth;v!=nil&&v.Status=="observations_available"&&!v.Truncated{eligible[hardwareSensorClass(v.Source,storageHealthSource)]=true}
  if v:=u.ThermalHealth;v!=nil&&v.Status=="observations_available"&&!v.Truncated{eligible[hardwareSensorClass(v.Source,thermalSource)]=true}
  for _,source:=range []string{"native","synthetic"}{if eligible[source]{x.Eligible=append(x.Eligible,source)}}
  if u.HardwareCorrelation!=nil{x.Findings=u.HardwareCorrelation.Findings}
  if len(d.MaintenanceTasks)>maintenanceTaskLimit+hardwareMaintenanceLimit{
   r.ExcludedTasks+=len(d.MaintenanceTasks)
  }else{
   for _,t:=range d.MaintenanceTasks{
    f:=t.HardwareOpening
    if f==nil{continue}
    if hardwareMaintenanceRule(f.Code)==""||hardwareMaintenanceRule(f.Code)!=t.Opening.Rule||f.Source!=t.Opening.SourceClass||(f.Source!="native"&&f.Source!="synthetic")||!uuidRE.MatchString(t.ID){r.ExcludedTasks++;continue}
    x.Tasks=append(x.Tasks,hardwarecorrelation.FleetTask{ID:t.ID,Code:f.Code,Source:f.Source,Stage:t.Stage})
   }
  }
  endpoints=append(endpoints,x)
 }
 r.FleetReport=hardwarecorrelation.AggregateFleet(endpoints)
 return r
}
func(a *app)readFleetHardware(w http.ResponseWriter,r *http.Request)(FleetHardwareReport,bool){
 if !a.admin(w,r){return FleetHardwareReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 return makeFleetHardware(a.s.s,time.Now().UTC()),true
}
func(a *app)getFleetHardware(w http.ResponseWriter,r *http.Request){
 if v,ok:=a.readFleetHardware(w,r);ok{jsonOut(w,200,v)}
}
var fleetHardwareTemplate=template.Must(template.New("fleet-hardware").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Fleet hardware review</title><style>body{font:16px system-ui;max-width:1100px;margin:2rem auto;padding:1rem;color:#172337}table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.6rem;border-bottom:1px solid #ddd;overflow-wrap:anywhere}th{background:#e8edf4}section{margin-top:2rem}.scroll{overflow:auto}p{line-height:1.5}</style><nav><a href="/lab/fleet-proactive-report">Fleet proactive review</a> · <a href="/lab/maintenance-report">Maintenance</a> · <a href="/lab/fleet-hardware">JSON</a></nav><h1>Fleet hardware review</h1><p>{{.AsOf}} · {{.Status}}</p><p>{{.Limitation}}</p><p>Registered {{.Registered}}</p>{{if eq .Status "review_summary"}}<p>Enabled {{.Enabled}} · Disabled {{.Disabled}} · Invalid identity {{.InvalidIdentity}}</p><p>Distinct current devices {{.Current}} · Eligible without current pair {{.EligibleNoCurrent}} · No eligible context {{.Unavailable}}</p><p>Excluded task rows {{.ExcludedTasks}} · Invalid or duplicate projected task rows {{.InvalidTasks}}</p>{{range .Sources}}<section><h2>{{.Source}}</h2><p>Eligible {{.Eligible}} · Current {{.Current}} · Retained tasks {{.Retained}} · Devices with tasks but no current pair {{.HistoricalOnly}}</p><h3>Hardware review categories</h3><div class="scroll"><table><tr><th>Category</th><th>Current devices</th><th>Retained tasks</th><th>Example current device IDs</th></tr>{{range .Groups}}<tr><td>{{.Code}}</td><td>{{.Current}}</td><td>{{.Retained}}</td><td>{{range .Sample}}<a href="/lab/unified-diagnostics-report/{{.}}">{{.}}</a> {{end}}</td></tr>{{else}}<tr><td colspan="4">No qualifying category; not proof of health.</td></tr>{{end}}</table></div><h3>Prioritized review queue</h3><p>Omitted rows {{.Omitted}}</p><div class="scroll"><table><tr><th>Endpoint</th><th>Review priority</th><th>Current rules</th><th>Retained workflow tasks</th></tr>{{range .Queue}}<tr><td><a href="/lab/unified-diagnostics-report/{{.DeviceID}}">{{.DeviceID}}</a> · <a href="/lab/maintenance-report/{{.DeviceID}}">Tasks</a></td><td>{{.Priority}}</td><td>{{.CurrentCodes}}</td><td>{{range .Tasks}}<p>{{.Code}} · {{.Stage}} · {{.ID}}</p>{{else}}No retained task{{end}}</td></tr>{{else}}<tr><td colspan="4">No review rows.</td></tr>{{end}}</table></div></section>{{end}}{{else}}<p>Scan incomplete; counts unavailable.</p>{{end}}</html>`))
func(a *app)fleetHardwarePage(w http.ResponseWriter,r *http.Request){
 if v,ok:=a.readFleetHardware(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = fleetHardwareTemplate.Execute(w,v)}
}
