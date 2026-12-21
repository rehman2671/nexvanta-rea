package main

import (
 "bytes"
 "encoding/json"
 "net/http"
 "strings"
 "testing"
 "time"
 "eop.local/s1lab/internal/thermal"
)
func thermalFixture(t *testing.T)[]thermal.Reading{
 t.Helper()
 r,_,e:=thermal.Parse([]byte(`[{"active":true,"current_deci_k":3482,"passive_deci_k":3532,"critical_deci_k":3732}]`))
 if e!=nil{t.Fatal(e)}
 return r
}
func TestThermalHealthReport(t *testing.T){
 n:=time.Now().UTC();id:=uuid()
 d:=Device{ID:id,ThermalHealth:&StoredThermalHealth{ThermalHealthSnapshot{id,sourceFixture,n,false,thermalFixture(t)},n}}
 r:=makeThermalHealthReport(d,n)
 if r.Status!="observations_available"||len(r.Zones)!=1||r.Zones[0].Status!="near_passive_trip"{t.Fatal(r)}
 if r=makeThermalHealthReport(d,n.Add(time.Hour));r.Status!="stale_or_future_snapshot"||len(r.Zones)!=0{t.Fatal(r)}
 u:=makeUnifiedDiagnostics(d,n);var out bytes.Buffer
 if e:=unifiedDiagnosticTemplate.Execute(&out,u);e!=nil||!strings.Contains(out.String(),"ACPI thermal zone intelligence"){t.Fatal(e)}
 d.Disabled=true
 if r=makeThermalHealthReport(d,n);r.Status!="device_disabled"||len(r.Zones)!=0{t.Fatal(r)}
}
func TestThermalHealthAuthenticatedPersistence(t *testing.T){
 dir,a,s,c,tok:=lab(t)
 dev,dc,_:=device(t,dir,s,c,tok)
 n:=time.Now().UTC().Add(-time.Second)
 in:=ThermalHealthSnapshot{dev.DeviceID,sourceFixture,n,false,thermalFixture(t)}
 url:=s.URL+"/lab/agent/thermal-health"
 status(t,c,url,"",j(t,in),401)
 wrong:=in;wrong.DeviceID=uuid()
 status(t,dc,url,"",j(t,wrong),403)
 status(t,dc,url,"",j(t,in),200)
 status(t,dc,url,"",j(t,in),409)
 restored,e:=loadStore(dir);if e!=nil{t.Fatal(e)}
 r:=makeThermalHealthReport(restored.s.Devices[dev.DeviceID],time.Now().UTC())
 if r.Status!="observations_available"||len(r.Zones)!=1{t.Fatal(r)}
 req,_:=http.NewRequest("GET",s.URL+"/lab/thermal-health/"+dev.DeviceID,nil)
 res,e:=c.Do(req);if e!=nil{t.Fatal(e)};res.Body.Close()
 if res.StatusCode!=401{t.Fatal(res.StatusCode)}
 pw,e:=read(dir,"admin-password");if e!=nil{t.Fatal(e)}
 req,_=http.NewRequest("GET",s.URL+"/lab/thermal-health/"+dev.DeviceID,nil);req.SetBasicAuth("lab-admin",string(pw))
 res,e=c.Do(req);if e!=nil{t.Fatal(e)};defer res.Body.Close()
 if res.StatusCode!=200||json.NewDecoder(res.Body).Decode(&r)!=nil||len(r.Zones)!=1{t.Fatal(res.StatusCode,r)}
 a.s.mu.Lock();next:=clone(a.s.s);d:=next.Devices[dev.DeviceID];d.Disabled=true;next.Devices[d.ID]=d;e=a.s.save(next);a.s.mu.Unlock()
 if e!=nil{t.Fatal(e)}
 in.CollectedAt=n.Add(time.Millisecond)
 status(t,dc,url,"",j(t,in),403)
}
