package main

import (
 "bytes"
 "encoding/json"
 "net/http"
 "strings"
 "testing"
 "time"
)
const storageTestRow=`{"health":"warning","temperature_c":61,"wear_percent":95,"read_errors_uncorrected":2,"write_errors_uncorrected":null}`
func TestStorageHealthStrictAndReview(t *testing.T){
 rows,tr,e:=parseStorageReadings([]byte("["+storageTestRow+"]"))
 if e!=nil||tr||len(rows)!=1||rows[0].WriteErrors!=nil{t.Fatal(rows,tr,e)}
 for _,raw:=range []string{"null","[null]","["+strings.Replace(storageTestRow,`"health":"warning"`,`"health":"warning","health":"healthy"`,1)+"]","["+strings.Replace(storageTestRow,`"health":"warning"`,`"serial":"private"`,1)+"]","["+strings.Replace(storageTestRow,"61","255",1)+"]"}{
  if _,_,e=parseStorageReadings([]byte(raw));e==nil{t.Fatal("accepted malformed",raw)}
 }
 many:=strings.Repeat(storageTestRow+",",storageDiskLimit)+storageTestRow
 rows,tr,e=parseStorageReadings([]byte("["+many+"]"))
 if e!=nil||!tr||len(rows)!=storageDiskLimit{t.Fatal(tr,e)}
 n:=time.Now().UTC();id:=uuid()
 d:=Device{ID:id,StorageHealth:&StoredStorageHealth{StorageHealthSnapshot{id,sourceFixture,n,true,rows},n}}
 r:=makeStorageHealthReport(d,n)
 if r.Status!="partial_observations"||len(r.Disks)!=storageDiskLimit||r.Disks[0].Status!="review_required"||len(r.Disks[0].Checks)!=4{t.Fatal(r)}
 if r=makeStorageHealthReport(d,n.Add(time.Hour));r.Status!="stale_or_future_snapshot"||len(r.Disks)!=0{t.Fatal(r)}
 u:=makeUnifiedDiagnostics(d,n);var out bytes.Buffer
 if e=unifiedDiagnosticTemplate.Execute(&out,u);e!=nil||!strings.Contains(out.String(),"Physical storage health"){t.Fatal(e)}
}
func TestStorageHealthAuthenticatedPersistence(t *testing.T){
 dir,a,s,c,tok:=lab(t)
 dev,dc,_:=device(t,dir,s,c,tok)
 rows,_,e:=parseStorageReadings([]byte("["+storageTestRow+"]"));if e!=nil{t.Fatal(e)}
 n:=time.Now().UTC().Add(-time.Second)
 in:=StorageHealthSnapshot{dev.DeviceID,sourceFixture,n,false,rows}
 url:=s.URL+"/lab/agent/storage-health"
 status(t,c,url,"",j(t,in),401)
 wrong:=in;wrong.DeviceID=uuid()
 status(t,dc,url,"",j(t,wrong),403)
 status(t,dc,url,"",j(t,in),200)
 status(t,dc,url,"",j(t,in),409)
 restored,e:=loadStore(dir);if e!=nil{t.Fatal(e)}
 r:=makeStorageHealthReport(restored.s.Devices[dev.DeviceID],time.Now().UTC())
 if r.Status!="observations_available"||len(r.Disks)!=1{t.Fatal(r)}
 req,_:=http.NewRequest("GET",s.URL+"/lab/storage-health/"+dev.DeviceID,nil)
 res,e:=c.Do(req);if e!=nil{t.Fatal(e)};res.Body.Close()
 if res.StatusCode!=401{t.Fatal(res.StatusCode)}
 pw,e:=read(dir,"admin-password");if e!=nil{t.Fatal(e)}
 req,_=http.NewRequest("GET",s.URL+"/lab/storage-health/"+dev.DeviceID,nil);req.SetBasicAuth("lab-admin",string(pw))
 res,e=c.Do(req);if e!=nil{t.Fatal(e)}
 defer res.Body.Close()
 if res.StatusCode!=200||json.NewDecoder(res.Body).Decode(&r)!=nil||len(r.Disks)!=1{t.Fatal(res.StatusCode,r)}
 a.s.mu.Lock();next:=clone(a.s.s);d:=next.Devices[dev.DeviceID];d.Disabled=true;next.Devices[d.ID]=d;e=a.s.save(next);a.s.mu.Unlock()
 if e!=nil{t.Fatal(e)}
 in.CollectedAt=n.Add(time.Millisecond)
 status(t,dc,url,"",j(t,in),403)
}
