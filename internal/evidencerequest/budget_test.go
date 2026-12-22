package evidencerequest

import("fmt";"testing";"time")
func TestBudgetPriorityAndCancellation(t *testing.T){
 n:=time.Now().UTC();r:=fixture();r.Hypothesis="coverage_gap";l,_,e:=Open(Ledger{},r,n);if e!=nil{t.Fatal(e)}
 r.Hypothesis="application_fault_review";r.Stream="application";l,r,e=Open(l,r,n);if e!=nil{t.Fatal(e)}
 at:=n.Add(time.Second);l,j,e:=ClaimAny(l,r.DeviceID,[]string{"system","application"},at);if e!=nil||j==nil||j.ID!=2{t.Fatal(j,e)}
 l,_,e=Finish(l,2,1,"cancel",nil,at.Add(time.Second));if e!=nil{t.Fatal(e)}
 if _,j,e=Claim(l,r.DeviceID,"system",at.Add(2*time.Second));e!=nil||j!=nil{t.Fatal("cancelled running claim bypass",j,e)}
 if b:=ReviewBudget(l,at.Add(2*time.Second));b.Reserved!=1||b.Available!=1{t.Fatal(b)}
 if _,j,e=ClaimAny(l,r.DeviceID,[]string{"system","system"},at.Add(3*time.Second));e==nil{t.Fatal("duplicate stream")}
}
func TestFleetBudgetAndCooldown(t *testing.T){
 n:=time.Now().UTC();l:=Ledger{};var r Request;var e error
 for i:=0;i<=FleetClaims;i++{r=fixture();r.DeviceID=fmt.Sprintf("12345678-1234-1234-1234-%012x",i);l,r,e=Open(l,r,n);if e!=nil{t.Fatal(e)}}
 at:=n.Add(time.Second)
 for i:=0;i<FleetClaims;i++{var j *Job;l,j,e=Claim(l,l.Records[i].DeviceID,"system",at);if e!=nil||j==nil{t.Fatal(j,e)}}
 if _,j,e:=Claim(l,r.DeviceID,"system",at);e!=nil||j!=nil{t.Fatal("fleet cap",j,e)}
 first:=l.Records[0];l,_,e=ReportDelivery(l,first.DeviceID,first.ID,at,"failed",nil,at.Add(time.Second));if e!=nil{t.Fatal(e)}
 another:=fixture();another.DeviceID=first.DeviceID;another.Hypothesis="coverage_gap";l,_,e=Open(l,another,at.Add(2*time.Second));if e!=nil{t.Fatal(e)}
 if _,j,e:=Claim(l,first.DeviceID,"system",at.Add(3*time.Second));e!=nil||j!=nil{t.Fatal("cooldown",j,e)}
 if l,j,e=Claim(l,r.DeviceID,"system",at.Add(3*time.Second));e!=nil||j==nil{t.Fatal("capacity not released",j,e)}
 if _,j,e=Claim(l,first.DeviceID,"system",at.Add(DeviceCooldown));e!=nil||j!=nil{t.Fatal("fleet cap not enforced",j,e)}
 second:=l.Records[1]
 l,_,e=ReportDelivery(l,second.DeviceID,second.ID,at,"failed",nil,at.Add(DeviceCooldown+time.Second));if e!=nil{t.Fatal(e)}
 if _,j,e=Claim(l,first.DeviceID,"system",at.Add(DeviceCooldown+2*time.Second));e!=nil||j==nil{t.Fatal("released capacity",j,e)}
}
func TestMailboxAndSchedule(t *testing.T){
 n:=time.Now().UTC();m:=Mailbox{};id:=fixture().DeviceID;j:=Job{1,id,"system",n,n.Add(time.Minute)}
 if len(m.Ready(n))!=6{t.Fatal("ready")};if _,ok:=m.Begin("system",n,true);!ok{t.Fatal("scheduled begin")}
 if len(m.Ready(n))!=5||!m.Offer(j,id,n)||m.Offer(j,id,n){t.Fatal("mailbox offer")}
 if _,ok:=m.Begin("system",n,true);ok{t.Fatal("overlap")};m.Done("system")
 got,ok:=m.Begin("system",n,false);if !ok||got==nil||got.ID!=1{t.Fatal(got,ok)};m.Done("system")
 if !m.Offer(j,id,n){t.Fatal("offer")};if _,ok:=m.Begin("system",n.Add(time.Minute),false);ok{t.Fatal("expired execution")}
 s:=Schedule{};if !s.Due(n){t.Fatal("initial")};for _,want:=range []time.Duration{30,60,120,120}{s.Finish(n,time.Hour,false);if s.Next.Sub(n)!=want*time.Second{t.Fatal(s)}};s.Finish(n,time.Hour,true);if s.Due(n)||!s.Due(n.Add(time.Hour)){t.Fatal(s)}
}
