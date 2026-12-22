package executivescorecard

import "testing"

func TestReviewOrderingAndMissing(t *testing.T){
 zero,two:=0,2
 rows:=[]Metric{{"fleet","native","warnings","devices",&two,"observed",2,"/lab/fleet"},{"platform","all","incidents","incident records",nil,"unavailable",1,"/lab/platform"},{"fleet","synthetic","warnings","devices",&zero,"observed",2,"/lab/fleet"},{"fleet","native","coverage","devices",&zero,"partial",3,"/lab/fleet"}}
 r:=Build(rows)
 if r.Status!="review_summary"||len(r.Metrics)!=4||len(r.Review)!=3||r.Review[0].Count!=nil||r.Review[1].Key!="warnings"||r.Review[2].Status!="partial"{t.Fatal(r)}
 two=99;if *r.Review[1].Count!=2{t.Fatal("aliased source count")}
}
func TestInvalidProjection(t *testing.T){
 n:=1;m:=Metric{"fleet","native","warnings","devices",&n,"observed",1,"/lab/fleet"}
 if Build([]Metric{m,m}).Status!="invalid_projection"{t.Fatal("duplicate")}
 m.Status="unavailable";if Build([]Metric{m}).Status!="invalid_projection"{t.Fatal("fabricated unavailable count")}
 m.Status="observed";m.Count=nil;if Build([]Metric{m}).Status!="invalid_projection"{t.Fatal("missing count")}
 if Build(nil).Status!="review_summary"{t.Fatal("empty projection")}
}
