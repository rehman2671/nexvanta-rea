package deliveryaudit

import (
 "encoding/json"
 "testing"
 "time"
)
func TestAuditLifecycle(t *testing.T){
 n:=time.Now().UTC();a:=Audit{}
 for i:=0;i<5;i++{status:="pending";if i==4{status="failed"};var e error;a,e=RecordAttempt(a,i,status,"http_503",n);if e!=nil{t.Fatal(e)}}
 before:=a
 if _,e:=Redrive(a,4,5,"operator_retry",n);e==nil{t.Fatal("stale revision")}
 a,e:=Redrive(a,5,5,"receiver_restored",n);if e!=nil||a.Redrives!=1||a.Revision!=6||len(before.History)!=5{t.Fatal(a,e)}
 for i:=0;i<5;i++{status:="pending";if i==4{status="failed"};a,e=RecordAttempt(a,i,status,"http_503",n);if e!=nil{t.Fatal(e)}}
 if len(a.History)!=11||CanAttempt(a,5,n){t.Fatal(a)}
 raw,e:=json.Marshal(a);if e!=nil{t.Fatal(e)};var restored Audit;if e=json.Unmarshal(raw,&restored);e!=nil{t.Fatal(e)}
 if _,e=Redrive(restored,11,5,"operator_retry",n);e==nil{t.Fatal("second redrive")}
}
func TestLegacyAndInvalid(t *testing.T){
 n:=time.Now().UTC();a,e:=Redrive(Audit{},0,1,"operator_retry",n);if e!=nil{t.Fatal(e)}
 if _,e=RecordAttempt(a,0,"delivered","raw secret",n);e==nil{t.Fatal("raw result")}
 if _,e=RecordAttempt(a,0,"delivered","http_204",n.Add(-time.Second));e==nil{t.Fatal("time regression")}
 a,e=RecordAttempt(a,0,"delivered","http_204",n);if e!=nil||CanAttempt(a,1,n){t.Fatal(a,e)}
}
