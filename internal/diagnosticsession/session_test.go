package diagnosticsession

import("testing";"time")

func fixture(at time.Time)Capture{return Capture{At:at,Status:"answered",Answer:"Root cause unknown.",Facts:[]Fact{{"/lab/platform-health-report","current_observation","worker stopped"}},Checks:[]string{"Review evidence."},Limitation:"Not proof of repair."}}
func TestLifecycleAndComparison(t *testing.T){
 n:=time.Date(2026,12,10,12,0,0,0,time.UTC)
 l,s,e:=Open(Ledger{},"notification_worker",fixture(n));if e!=nil||!Validate(l,n)||s.Revision!=1{t.Fatal(l,e)}
 c:=fixture(n.Add(time.Second));c.Facts=append(c.Facts,Fact{"/lab/platform-risk-report","coverage","missing window"})
 if _,_,e=Apply(l,1,Change{0,"capture",""},&c,c.At);e==nil{t.Fatal("stale accepted")}
 old:=l;l,s,e=Apply(l,1,Change{1,"capture",""},&c,c.At);if e!=nil||old.Sessions[0].Revision!=1{t.Fatal(l,e)}
 v:=Compare(s);if v.Unchanged!=1||len(v.Added)!=1||len(v.Removed)!=0{t.Fatal(v)}
 c.Facts[0].Statement="mutated input"
 if s.Captures[1].Facts[0].Statement!="worker stopped"{t.Fatal("aliased capture")}
 l,s,e=Apply(l,1,Change{2,"note","Checked storage capacity"},nil,n.Add(2*time.Second));if e!=nil{t.Fatal(e)}
 l,s,e=Apply(l,1,Change{3,"close",""},nil,n.Add(3*time.Second));if e!=nil||s.ClosedAt==nil||!Validate(l,n.Add(3*time.Second)){t.Fatal(l,e)}
 if _,_,e=Apply(l,1,Change{4,"note","more"},nil,n.Add(4*time.Second));e==nil{t.Fatal("closed mutation")}
}
func TestBoundsAndEviction(t *testing.T){
 n:=time.Date(2026,12,10,12,0,0,0,time.UTC);l:=Ledger{}
 for i:=0;i<MaxSessions;i++{var e error;l,_,e=Open(l,"all",fixture(n));if e!=nil{t.Fatal(e)}}
 if _,_,e:=Open(l,"all",fixture(n));e==nil{t.Fatal("active evicted")}
 n=n.Add(time.Second);l,_,e:=Apply(l,1,Change{1,"close",""},nil,n);if e!=nil{t.Fatal(e)}
 l,s,e:=Open(l,"all",fixture(n));if e!=nil||l.Evicted!=1||s.ID!=MaxSessions+1||len(l.Sessions)!=MaxSessions{t.Fatal(l,e)}
 for i:=0;i<MaxCaptures+2;i++{n=n.Add(time.Second);c:=fixture(n);l,s,e=Apply(l,s.ID,Change{s.Revision,"capture",""},&c,n);if e!=nil{t.Fatal(e)}}
 if len(s.Captures)!=MaxCaptures||s.CaptureEvicted!=3||!Validate(l,n){t.Fatal(s)}
}
func TestInvalidEvidenceAndNotes(t *testing.T){
 n:=time.Now().UTC();c:=fixture(n);c.Facts[0].Reference="https://external.invalid"
 if _,_,e:=Open(Ledger{},"all",c);e==nil{t.Fatal("external reference")}
 l,_,e:=Open(Ledger{},"all",fixture(n));if e!=nil{t.Fatal(e)}
 if _,_,e=Apply(l,1,Change{1,"note","bad\ntext"},nil,n.Add(time.Second));e==nil{t.Fatal("control character accepted")}
 if _,_,e=Apply(l,1,Change{1,"capture",""},nil,n.Add(time.Second));e==nil{t.Fatal("missing server capture")}
}
