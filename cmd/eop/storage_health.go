package main

import (
 "bytes"
 "crypto/tls"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "path/filepath"
 "time"
)

const storageHealthSource="windows_storage_provider_snapshot"
const storageDiskLimit=16
const storageHealthFresh=15*time.Minute

// No serial, model, path, drive letter or stable disk identity leaves the host.
// Nil means unavailable; a reported zero is never substituted for missing data.
type StorageDiskReading struct {
 Health string `json:"health"`
 TemperatureC *int `json:"temperature_c"`
 WearPercent *int `json:"wear_percent"`
 ReadErrors *uint64 `json:"read_errors_uncorrected"`
 WriteErrors *uint64 `json:"write_errors_uncorrected"`
}
func(s *StorageDiskReading)UnmarshalJSON(raw []byte)error{
 d:=json.NewDecoder(bytes.NewReader(raw))
 token,e:=d.Token();if e!=nil||token!=json.Delim('{'){return errors.New("disk object required")}
 var out StorageDiskReading
 seen:=map[string]bool{}
 for d.More(){
  token,e=d.Token();k,ok:=token.(string)
  if e!=nil||!ok||seen[k]{return errors.New("invalid disk field")}
  seen[k]=true
  switch k{
  case "health":e=d.Decode(&out.Health)
  case "temperature_c":e=d.Decode(&out.TemperatureC)
  case "wear_percent":e=d.Decode(&out.WearPercent)
  case "read_errors_uncorrected":e=d.Decode(&out.ReadErrors)
  case "write_errors_uncorrected":e=d.Decode(&out.WriteErrors)
  default:return errors.New("unexpected disk field")
  }
  if e!=nil{return e}
 }
 if _,e=d.Token();e!=nil||len(seen)!=5||d.Decode(new(any))!=io.EOF||!validStorageReading(out){return errors.New("invalid disk reading")}
 *s=out;return nil
}
func validStorageReading(s StorageDiskReading)bool{
 switch s.Health{case "healthy","warning","unhealthy","unknown":default:return false}
 return (s.TemperatureC==nil||(*s.TemperatureC>=1&&*s.TemperatureC<=125))&&(s.WearPercent==nil||(*s.WearPercent>=0&&*s.WearPercent<=100))
}
type StorageHealthSnapshot struct{
 DeviceID string `json:"device_id"`
 Source string `json:"source"`
 CollectedAt time.Time `json:"collected_at"`
 Truncated bool `json:"truncated"`
 Disks []StorageDiskReading `json:"disks"`
}
type StoredStorageHealth struct{
 Snapshot StorageHealthSnapshot `json:"snapshot"`
 ReceivedAt time.Time `json:"received_at"`
}
func validateStorageHealth(s StorageHealthSnapshot,now time.Time)error{
 if !uuidRE.MatchString(s.DeviceID)||(s.Source!=storageHealthSource&&s.Source!=sourceFixture)||s.CollectedAt.IsZero()||s.CollectedAt.Before(now.Add(-10*time.Minute))||s.CollectedAt.After(now)||s.Disks==nil||len(s.Disks)>storageDiskLimit||(s.Truncated&&len(s.Disks)!=storageDiskLimit){return errors.New("invalid storage snapshot")}
 for _,v:=range s.Disks{if !validStorageReading(v){return errors.New("invalid storage reading")}}
 return nil
}
// Local collector emits at most one extra row as a truncation sentinel.
func parseStorageReadings(raw []byte)([]StorageDiskReading,bool,error){
 if len(raw)>maxBody{return nil,false,errors.New("storage output too large")}
 var rows []StorageDiskReading
 d:=json.NewDecoder(bytes.NewReader(raw))
 if d.Decode(&rows)!=nil||rows==nil||d.Decode(new(any))!=io.EOF||len(rows)>storageDiskLimit+1{return nil,false,errors.New("invalid storage output")}
 truncated:=len(rows)>storageDiskLimit
 if truncated{rows=rows[:storageDiskLimit]}
 return rows,truncated,nil
}
type StorageDiskReview struct{
 Ordinal int `json:"snapshot_ordinal"`
 Reading StorageDiskReading `json:"reading"`
 Status string `json:"status"`
 Checks []string `json:"checks"`
}
type StorageHealthReport struct{
 Status string `json:"status"`
 Source string `json:"source"`
 CollectedAt time.Time `json:"collected_at"`
 Truncated bool `json:"truncated"`
 Disks []StorageDiskReview `json:"disks"`
 Limitation string `json:"limitation"`
}
func makeStorageHealthReport(d Device,now time.Time)StorageHealthReport{
 r:=StorageHealthReport{Status:"no_snapshot",Source:"none",Disks:[]StorageDiskReview{},Limitation:"Storage-provider assertions only; not raw SMART/NVMe attributes or verified physical health. Ordinals are snapshot-local, not stable identities. Missing counters, reported zeros and healthy provider status do not prove health. No lifetime prediction or automatic repair."}
 if d.Disabled{r.Status="device_disabled";return r}
 s:=d.StorageHealth
 if s==nil{return r}
 if s.Snapshot.DeviceID!=d.ID||s.ReceivedAt.IsZero()||validateStorageHealth(s.Snapshot,s.ReceivedAt)!=nil{r.Status="invalid_snapshot";return r}
 r.Source=s.Snapshot.Source;r.CollectedAt=s.Snapshot.CollectedAt;r.Truncated=s.Snapshot.Truncated
 if now.Before(s.ReceivedAt)||now.Sub(s.ReceivedAt)>storageHealthFresh||now.Sub(r.CollectedAt)>storageHealthFresh{r.Status="stale_or_future_snapshot";return r}
 r.Status="no_provider_rows"
 if len(s.Snapshot.Disks)>0{r.Status="observations_available"}
 if r.Truncated{r.Status="partial_observations"}
 for i,v:=range s.Snapshot.Disks{
  x:=StorageDiskReview{Ordinal:i+1,Reading:v,Status:"no_review_trigger",Checks:[]string{}}
  if v.Health=="unknown"||v.TemperatureC==nil||v.WearPercent==nil||v.ReadErrors==nil||v.WriteErrors==nil{x.Status="incomplete_evidence"}
  if v.Health=="warning"||v.Health=="unhealthy"{x.Checks=append(x.Checks,"Verify backups and inspect provider-reported health using approved storage diagnostics.")}
  if v.ReadErrors!=nil&&*v.ReadErrors>0||v.WriteErrors!=nil&&*v.WriteErrors>0{x.Checks=append(x.Checks,"Review reported uncorrected error counters and storage path; counts are cumulative, not current failure rates.")}
  if v.WearPercent!=nil&&*v.WearPercent>=90{x.Checks=append(x.Checks,"Review reported wear against the device manufacturer's endurance guidance.")}
  if v.TemperatureC!=nil&&*v.TemperatureC>=60{x.Checks=append(x.Checks,"Review reported temperature against the device's operating range and cooling conditions.")}
  if len(x.Checks)>0{x.Status="review_required"}
  if v.Health=="unhealthy"{x.Status="priority_review"}
  r.Disks=append(r.Disks,x)
 }
 return r
}
func(a *app)ingestStorageHealth(w http.ResponseWriter,r *http.Request){
 if r.TLS==nil||len(r.TLS.VerifiedChains)==0||len(r.TLS.PeerCertificates)==0{fail(w,401,"device certificate required");return}
 c:=r.TLS.PeerCertificates[0];id:=c.Subject.CommonName
 var in StorageHealthSnapshot
 if !decode(w,r,&in){return}
 if in.DeviceID!=id{fail(w,403,"device identity mismatch");return}
 now:=time.Now().UTC()
 if validateStorageHealth(in,now)!=nil{fail(w,422,"invalid storage snapshot");return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 d,ok:=a.s.s.Devices[id]
 if !ok||d.Disabled||!equal(d.Fingerprint,digest(c.Raw))||now.Before(c.NotBefore)||!now.Before(c.NotAfter){fail(w,403,"device not authorized");return}
 if d.StorageHealth!=nil&&(!in.CollectedAt.After(d.StorageHealth.Snapshot.CollectedAt)||in.Source!=d.StorageHealth.Snapshot.Source){fail(w,409,"newer snapshot of same source required");return}
 d.StorageHealth=&StoredStorageHealth{in,now}
 d=retainHardwareMaintenance(d,"storage",now)
 next:=clone(a.s.s)
 if err:=queueHardwareOpening(&next,a.s.s.Devices[id],d,now);err!=nil{fail(w,503,"hardware notification outbox unavailable");return}
 next.Devices[id]=d
 if a.s.save(next)!=nil{fail(w,503,"persistence unavailable");return}
 jsonOut(w,200,map[string]string{"status":"accepted"})
}
func(a *app)getStorageHealth(w http.ResponseWriter,r *http.Request){
 if !a.admin(w,r){return}
 a.s.mu.Lock();d,ok:=a.s.s.Devices[r.PathValue("id")];a.s.mu.Unlock()
 if !ok{fail(w,404,"device not found");return}
 jsonOut(w,200,makeStorageHealthReport(d,time.Now().UTC()))
}
func submitStorageHealth(dir string)error{
 id,e:=read(dir,"device-id");if e!=nil{return e}
 in,e:=collectStorageHealth();if e!=nil{return e}
 in.DeviceID=string(id);in.Source=storageHealthSource
 if e=validateStorageHealth(in,time.Now().UTC());e!=nil{return e}
 cert,e:=tls.LoadX509KeyPair(filepath.Join(dir,"agent.pem"),filepath.Join(dir,"agent.key"));if e!=nil{return e}
 c,e:=client(dir,&cert);if e!=nil{return e};defer c.CloseIdleConnections()
 var ack map[string]string
 return post(c,origin+"/lab/agent/storage-health","",in,&ack,200)
}
