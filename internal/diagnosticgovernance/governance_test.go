package diagnosticgovernance

import (
 "fmt"
 "strings"
 "testing"
 "time"
)
func id(i int)string{return fmt.Sprintf("00000000-0000-0000-0000-%012x",i)}
func TestApprovalAndFencing(t *testing.T){
 n:=time.Date(2026,1,1,0,0,0,0,time.UTC);fp:=strings.Repeat("a",64);d:=strings.Repeat("b",64)
 s:=State{Tenant:id(1)}
 if _,e:=Reserve(s,0,fp,d,id(2),n);e==nil{t.Fatal("unapproved")}
 s,e:=ChangePolicy(s,0,true,fp,n);if e!=nil{t.Fatal(e)}
 if _,e=ChangePolicy(s,0,false,"",n);e==nil{t.Fatal("stale policy")}
 if _,e=Reserve(s,1,d,d,id(2),n);e==nil{t.Fatal("wrong destination")}
 if _,e=Reserve(s,1,fp,d,id(2),n.Add(ApprovalLifetime));e==nil{t.Fatal("expired approval")}
 old:=s;s,e=Reserve(s,1,fp,d,id(2),n);if e!=nil||len(old.Audit)!=0{t.Fatal("reservation",e)}
 if _,e=Reserve(s,1,fp,d,id(3),n);e==nil{t.Fatal("parallel reservation")}
 if _,e=ChangePolicy(s,1,false,"",n);e==nil{t.Fatal("changed during reservation")}
 if _,e=Finish(s,id(3),d,"accepted",n);e==nil{t.Fatal("wrong ID")}
 if _,e=Finish(s,id(2),fp,"accepted",n);e==nil{t.Fatal("wrong digest")}
 if _,e=Finish(s,id(2),d,"abandoned",n);e==nil{t.Fatal("early recovery")}
 if _,e=Finish(s,id(2),d,"accepted",n.Add(ReservationLifetime));e==nil{t.Fatal("late result")}
 s,e=Finish(s,id(2),d,"abandoned",n.Add(ReservationLifetime));if e!=nil{t.Fatal(e)}
 if _,e=Finish(s,id(2),d,"accepted",n.Add(ReservationLifetime));e==nil{t.Fatal("double finish")}
 if _,e=Reserve(s,1,fp,d,id(2),n.Add(ReservationLifetime));e==nil{t.Fatal("duplicate ID")}
 if Validate(s,n)!=nil { /* clock rollback must be rejected */ } else {t.Fatal("rollback")}
}
func TestCircuitAndBudget(t *testing.T){
 n:=time.Date(2026,1,1,0,0,0,0,time.UTC);fp:=strings.Repeat("a",64);d:=strings.Repeat("b",64)
 s,e:=ChangePolicy(State{Tenant:id(1)},0,true,fp,n);if e!=nil{t.Fatal(e)}
 for i:=0;i<3;i++{s,e=Reserve(s,1,fp,d,id(i+2),n);if e!=nil{t.Fatal(e)};s,e=Finish(s,id(i+2),d,"provider_unavailable",n);if e!=nil{t.Fatal(e)}}
 if _,e=Reserve(s,1,fp,d,id(5),n);e==nil{t.Fatal("circuit open")}
 s,e=ChangePolicy(s,1,true,fp,n);if e!=nil{t.Fatal(e)}
 if _,e=Reserve(s,2,fp,d,id(5),n);e==nil{t.Fatal("approval reset circuit")}
 n=n.Add(Cooldown)
 for i:=3;i<DailyLimit;i++{s,e=Reserve(s,2,fp,d,id(i+2),n);if e!=nil{t.Fatal(e)};s,e=Finish(s,id(i+2),d,"accepted",n);if e!=nil{t.Fatal(e)}}
 if _,e=Reserve(s,2,fp,d,id(20),n);e==nil{t.Fatal("daily budget")}
 n=n.Add(24*time.Hour);s,e=ChangePolicy(s,2,true,fp,n);if e!=nil{t.Fatal(e)}
 s,e=Reserve(s,3,fp,d,id(20),n);if e!=nil{t.Fatal(e)}
 if Validate(s,n)!=nil{t.Fatal("new day invalid")}
 bad:=s;bad.Audit=append([]Reservation(nil),s.Audit...);bad.Audit[1].ID=bad.Audit[0].ID
 if Validate(bad,n)==nil{t.Fatal("duplicate audit accepted")}
}
