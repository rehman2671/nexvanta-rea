package main

import (
 "bytes"
 "encoding/json"
 "net/http"
 "strings"
 "testing"
 "time"
)
func TestFleetHardwareCurrentAndHistorical(t *testing.T){
 n:=time.Now().UTC()
 d:=retainHardwareMaintenance(hardwareMaintenanceFixture(t,n,uuid()),"thermal",n)
 h:=retainHardwareMaintenance(hardwareMaintenanceFixture(t,n.Add(-time.Hour),uuid()),"thermal",n.Add(-time.Hour))
 disabled:=hardwareMaintenanceFixture(t,n,uuid());disabled.Disabled=true
 missing:=Device{ID:uuid()}
 s:=State{Devices:map[string]Device{d.ID:d,h.ID:h,disabled.ID:disabled,missing.ID:missing,uuid():{ID:uuid()}}}
 r:=makeFleetHardware(s,n)
 if r.Status!="review_summary"||r.Registered!=5||r.Enabled!=4||r.Disabled!=1||r.InvalidIdentity!=1||r.Current!=1||r.Unavailable!=2||len(r.Sources)!=2{t.Fatal(r)}
 v:=r.Sources[1]
 if v.Current!=1||v.Retained!=2||v.HistoricalOnly!=1||len(v.Queue)!=2||v.Queue[0].DeviceID!=d.ID||v.Queue[1].DeviceID!=h.ID{t.Fatal(v)}
 var out bytes.Buffer
 if e:=fleetHardwareTemplate.Execute(&out,r);e!=nil||!strings.Contains(out.String(),"Fleet hardware review")||!strings.Contains(out.String(),d.ID){t.Fatal(e)}
}
func TestFleetHardwareAuthorizedRoutes(t *testing.T){
 dir,_,srv,c,_:=lab(t)
 pw,e:=read(dir,"admin-password");if e!=nil{t.Fatal(e)}
 for _,path:=range []string{"/lab/fleet-hardware","/lab/fleet-hardware-report"}{
  res,e:=c.Get(srv.URL+path);if e!=nil{t.Fatal(e)};res.Body.Close();if res.StatusCode!=401{t.Fatal(res.StatusCode)}
  req,_:=http.NewRequest("GET",srv.URL+path,nil);req.SetBasicAuth("lab-admin",string(pw))
  res,e=c.Do(req);if e!=nil{t.Fatal(e)}
  if res.StatusCode!=200||res.Header.Get("Cache-Control")!="no-store"{res.Body.Close();t.Fatal(res.StatusCode)}
  if path=="/lab/fleet-hardware"{var r FleetHardwareReport;if e=json.NewDecoder(res.Body).Decode(&r);e!=nil||r.Status!="review_summary"{res.Body.Close();t.Fatal(r,e)}}
  res.Body.Close()
 }
}
