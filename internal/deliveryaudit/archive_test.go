package deliveryaudit

import (
 "encoding/json"
 "fmt"
 "testing"
 "time"
)
func archiveFixture(id string,n time.Time)Record{return Record{ID:id,IncidentID:"incident-"+id,Domain:"hardware",Severity:"high",Status:"delivered",Attempts:1,CreatedAt:n}}
func TestArchiveRetentionAndIsolation(t *testing.T){
 n:=time.Now().UTC();a:=Archive{}
 for i:=0;i<=ArchiveLimit;i++{
  old:=a;v:=archiveFixture(fmt.Sprint(i),n);var e error
  a,e=a.Add(v,n);if e!=nil{t.Fatal(e)}
  if len(old.Records)>0&&old.Records[0].ID!="0"{t.Fatal("old state changed")}
 }
 if len(a.Records)!=ArchiveLimit||a.Evicted!=1||a.Records[0].ID!="1"{t.Fatal(len(a.Records),a.Evicted)}
 if _,e:=a.Add(archiveFixture("1",n),n);e==nil{t.Fatal("duplicate accepted")}
 raw,e:=json.Marshal(a);if e!=nil{t.Fatal(e)};var restored Archive
 if e=json.Unmarshal(raw,&restored);e!=nil{t.Fatal(e)}
 r:=BuildArchive(restored,nil,ArchiveFilter{Page:1,ID:"1"},n)
 if r.Matched!=1||r.Totals.Accepted!=ArchiveLimit||r.Totals.WithoutHistory!=ArchiveLimit||r.Evicted!=1{t.Fatal(r)}
}
func TestArchiveAnalyticsAndRecovery(t *testing.T){
 n:=time.Now().UTC()
 a,e:=RecordAttempt(Audit{},0,"failed","http_400",n);if e!=nil{t.Fatal(e)}
 a,e=Redrive(a,1,1,"receiver_restored",n);if e!=nil{t.Fatal(e)}
 a,e=RecordAttempt(a,0,"delivered","http_204",n);if e!=nil{t.Fatal(e)}
 v:=archiveFixture("accepted",n);v.Audit=a
 archive,e:=(Archive{}).Add(v,n);if e!=nil{t.Fatal(e)}
 live:=archiveFixture("failed",n);live.Status="failed";live.Domain="security"
 r:=BuildArchive(archive,[]Record{live,v},ArchiveFilter{Page:1,Domain:"hardware"},n)
 if r.Invalid!=1||r.Matched!=1||r.Totals.Records!=2||r.Totals.Failed!=1||r.Totals.Attempts!=2||r.Totals.AcceptedAttempts!=1||r.Totals.NonAcceptedAttempts!=1||r.Totals.RedriveAccepted!=1{t.Fatal(r)}
 if r=BuildArchive(archive,nil,ArchiveFilter{Page:0},n);r.Status!="invalid_filter"{t.Fatal(r)}
}
