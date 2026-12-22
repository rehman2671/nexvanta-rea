package endpointreview

import("fmt";"testing")
func fixture(id string)Device{return Device{ID:id,Heartbeat:"recent",Coverage:[6]string{"native","native","native","native","native","native"},Security:"assessed_no_match"}}
func TestSourceAndDomainIsolation(t *testing.T){
 d:=fixture("b");d.Signals=[]Signal{{"reliability","native","boot","positive",1},{"reliability","native","bugcheck","positive",2},{"hardware","synthetic","pair","positive",2},{"hardware","native","history","retained",3}}
 d.Signals=append(d.Signals,d.Signals[0]);e:=fixture("a");e.Coverage[0]="missing";e.Security="unavailable"
 r:=Build([]Device{e,d,fixture("c")});if r.Evaluated!=3||r.Attention!=2||r.NoReview!=1||r.NativePositive!=1||r.SyntheticPositive!=1||r.MultiNative!=0||r.MultiSynthetic!=0||r.CoverageGaps!=1||r.Rows[0].ID!="b"||len(r.Rows[0].Signals)!=4||r.Rows[1].Gaps!=2{t.Fatal(r)}
 if len(d.Signals)!=5{t.Fatal("input mutated")};d.Signals=append(d.Signals,Signal{"resource","native","pressure","positive",2});if Build([]Device{d}).MultiNative!=1{t.Fatal("missing co-occurrence")}
}
func TestBoundedQueueAndInvalidProjection(t *testing.T){
 rows:=[]Device{};for i:=0;i<QueueLimit+5;i++{d:=fixture(fmt.Sprintf("%03d",i));d.Heartbeat="missing";rows=append(rows,d)}
 r:=Build(rows);if r.Attention!=105||len(r.Rows)!=100||r.Omitted!=5||r.Rows[0].ID!="000"{t.Fatal(r)}
 if Build(append(rows,rows[0])).Status!="invalid_projection"{t.Fatal("duplicate device")}
 d:=fixture("bad");d.Signals=[]Signal{{"security","unknown","match","positive",1}};if Build([]Device{d}).Status!="invalid_projection"{t.Fatal("unknown source positive")}
}
