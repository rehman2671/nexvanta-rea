package main

import (
 "crypto/tls"
 "errors"
 "net/http"
 "path/filepath"
 "time"
 "eop.local/s1lab/internal/thermal"
)

const thermalSource="windows_acpi_thermal_zones"
const thermalFresh=15*time.Minute

type ThermalHealthSnapshot struct{
 DeviceID string `json:"device_id"`
 Source string `json:"source"`
 CollectedAt time.Time `json:"collected_at"`
 Truncated bool `json:"truncated"`
 Zones []thermal.Reading `json:"zones"`
}
type StoredThermalHealth struct{
 Snapshot ThermalHealthSnapshot `json:"snapshot"`
 ReceivedAt time.Time `json:"received_at"`
}
func validateThermalHealth(s ThermalHealthSnapshot,now time.Time)error{
 if !uuidRE.MatchString(s.DeviceID)||(s.Source!=thermalSource&&s.Source!=sourceFixture)||s.CollectedAt.IsZero()||s.CollectedAt.Before(now.Add(-10*time.Minute))||s.CollectedAt.After(now)||s.Zones==nil||len(s.Zones)>thermal.Limit||(s.Truncated&&len(s.Zones)!=thermal.Limit){return errors.New("invalid thermal snapshot")}
 for _,v:=range s.Zones{if !thermal.Valid(v){return errors.New("invalid thermal zone")}}
 return nil
}
type ThermalHealthReport struct{
 Status string `json:"status"`
 Source string `json:"source"`
 CollectedAt time.Time `json:"collected_at"`
 Truncated bool `json:"truncated"`
 Zones []thermal.Review `json:"zones"`
 Limitation string `json:"limitation"`
}
func makeThermalHealthReport(d Device,now time.Time)ThermalHealthReport{
 r:=ThermalHealthReport{Status:"no_snapshot",Source:"none",Zones:[]thermal.Review{},Limitation:"Firmware-reported ACPI zones, not verified CPU/GPU junction temperatures or fan speed. Snapshot ordinals are not persistent sensor identity. No sensor rows, missing trip points and below-threshold readings do not establish health. Near means within 5 C of a reported threshold; no prediction of shutdown, throttling or failure. No automatic remediation."}
 if d.Disabled{r.Status="device_disabled";return r}
 s:=d.ThermalHealth;if s==nil{return r}
 if s.Snapshot.DeviceID!=d.ID||s.ReceivedAt.IsZero()||validateThermalHealth(s.Snapshot,s.ReceivedAt)!=nil{r.Status="invalid_snapshot";return r}
 r.Source=s.Snapshot.Source;r.CollectedAt=s.Snapshot.CollectedAt;r.Truncated=s.Snapshot.Truncated
 if now.Before(s.ReceivedAt)||now.Sub(s.ReceivedAt)>thermalFresh||now.Sub(r.CollectedAt)>thermalFresh{r.Status="stale_or_future_snapshot";return r}
 r.Status="no_provider_rows"
 if len(s.Snapshot.Zones)>0{r.Status="observations_available"}
 if r.Truncated{r.Status="partial_observations"}
 for i,v:=range s.Snapshot.Zones{r.Zones=append(r.Zones,thermal.Evaluate(v,i+1))}
 return r
}
func(a *app)ingestThermalHealth(w http.ResponseWriter,r *http.Request){
 if r.TLS==nil||len(r.TLS.VerifiedChains)==0||len(r.TLS.PeerCertificates)==0{fail(w,401,"device certificate required");return}
 c:=r.TLS.PeerCertificates[0];id:=c.Subject.CommonName
 var in ThermalHealthSnapshot
 if !decode(w,r,&in){return}
 if in.DeviceID!=id{fail(w,403,"device identity mismatch");return}
 now:=time.Now().UTC()
 if validateThermalHealth(in,now)!=nil{fail(w,422,"invalid thermal snapshot");return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 d,ok:=a.s.s.Devices[id]
 if !ok||d.Disabled||!equal(d.Fingerprint,digest(c.Raw))||now.Before(c.NotBefore)||!now.Before(c.NotAfter){fail(w,403,"device not authorized");return}
 if d.ThermalHealth!=nil&&(!in.CollectedAt.After(d.ThermalHealth.Snapshot.CollectedAt)||in.Source!=d.ThermalHealth.Snapshot.Source){fail(w,409,"newer snapshot of same source required");return}
 d.ThermalHealth=&StoredThermalHealth{in,now}
 d=retainHardwareMaintenance(d,"thermal",now)
 next:=clone(a.s.s)
 if err:=queueHardwareOpening(&next,a.s.s.Devices[id],d,now);err!=nil{fail(w,503,"hardware notification outbox unavailable");return}
 next.Devices[id]=d
 if a.s.save(next)!=nil{fail(w,503,"persistence unavailable");return}
 jsonOut(w,200,map[string]string{"status":"accepted"})
}
func(a *app)getThermalHealth(w http.ResponseWriter,r *http.Request){
 if !a.admin(w,r){return}
 a.s.mu.Lock();d,ok:=a.s.s.Devices[r.PathValue("id")];a.s.mu.Unlock()
 if !ok{fail(w,404,"device not found");return}
 jsonOut(w,200,makeThermalHealthReport(d,time.Now().UTC()))
}
func submitThermalHealth(dir string)error{
 id,e:=read(dir,"device-id");if e!=nil{return e}
 rows,tr,e:=thermal.Collect();if e!=nil{return e}
 in:=ThermalHealthSnapshot{string(id),thermalSource,time.Now().UTC(),tr,rows}
 if e=validateThermalHealth(in,time.Now().UTC());e!=nil{return e}
 cert,e:=tls.LoadX509KeyPair(filepath.Join(dir,"agent.pem"),filepath.Join(dir,"agent.key"));if e!=nil{return e}
 c,e:=client(dir,&cert);if e!=nil{return e};defer c.CloseIdleConnections()
 var ack map[string]string
 return post(c,origin+"/lab/agent/thermal-health","",in,&ack,200)
}
