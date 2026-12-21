package thermal

import (
 "strings"
 "testing"
)
const row=`{"active":true,"current_deci_k":3482,"passive_deci_k":3532,"critical_deci_k":3732}`
func TestParseAndReview(t *testing.T){
 rows,tr,e:=Parse([]byte("["+row+"]"));if e!=nil||tr||len(rows)!=1{t.Fatal(rows,tr,e)}
 x:=Evaluate(rows[0],1);if x.Status!="near_passive_trip"||x.Ordinal!=1||x.CurrentC!="75.1"{t.Fatal(x)}
 for _,s:=range []string{"null","[null]","[] []","["+strings.Replace(row,`"active":true`,`"active":true,"active":false`,1)+"]","["+strings.Replace(row,`"active":true`,`"instance":"secret"`,1)+"]","["+strings.Replace(row,"3482","0",1)+"]"}{if _,_,e=Parse([]byte(s));e==nil{t.Fatal("accepted",s)}}
 rows,tr,e=Parse([]byte("["+strings.Repeat(row+",",Limit)+row+"]"));if e!=nil||!tr||len(rows)!=Limit{t.Fatal(tr,e)}
}
func TestTripPointRules(t *testing.T){
 yes,no:=true,false
 v:=func(n uint32)*uint32{return &n}
 for _,c:=range []struct{r Reading;want string}{
 {Reading{&yes,v(3732),v(3532),v(3732)},"critical_trip_at_or_above"},
 {Reading{&yes,v(3700),v(3532),v(3732)},"near_critical_trip"},
 {Reading{&yes,v(3600),v(3532),v(3732)},"passive_trip_at_or_above"},
 {Reading{&yes,v(3400),v(3532),v(3732)},"below_reported_trip_points"},
 {Reading{&yes,v(3400),v(3800),v(3732)},"conflicting_trip_points"},
 {Reading{&no,v(3800),v(3532),v(3732)},"insufficient_evidence"},
 {Reading{&yes,v(3400),nil,nil},"insufficient_evidence"},
 {Reading{&yes,nil,v(3532),v(3732)},"insufficient_evidence"},
 }{if x:=Evaluate(c.r,1);x.Status!=c.want{t.Fatal(c.want,x)}}
}
