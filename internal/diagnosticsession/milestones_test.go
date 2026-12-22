package diagnosticsession

import (
 "testing"
 "time"
)
func TestRetainedMilestones(t *testing.T){
 n:=time.Date(2026,12,10,12,0,0,0,time.UTC)
 closed:=n.Add(5*time.Second)
 s:=Session{ID:7,CreatedAt:n,ClosedAt:&closed,CaptureEvicted:1,Captures:[]Capture{fixture(n.Add(3*time.Second))},Notes:[]Note{{n.Add(2*time.Second),"private note text"}},Case:&Case{Link:CaseLink{IncidentID:4,LinkedAt:n.Add(time.Second)},Assessments:[]Assessment{{n.Add(4*time.Second),n.Add(3*time.Second),"unknown","private rationale"}}}}
 got:=SessionMilestones(s)
 want:=[]string{"opened","case_linked","note_recorded","capture_retained","assessment_recorded","closed"}
 if len(got)!=len(want){t.Fatal(got)}
 for i,k:=range want{if got[i].Kind!=k||!got[i].At.Equal(n.Add(time.Duration(i)*time.Second)){t.Fatal(got)}}
 if got[2].Detail!=""||got[4].Detail!="unknown"{t.Fatal("timeline leaked note or rationale",got)}
}
func TestMilestoneOrderingDoesNotMutate(t *testing.T){
 n:=time.Now().UTC()
 rows:=[]Milestone{{At:n.Add(time.Second),Kind:"later"},{At:n,Kind:"first"},{At:n,Kind:"second"}}
 got:=OrderMilestones(rows)
 if got[0].Kind!="first"||got[1].Kind!="second"||got[2].Kind!="later"||rows[0].Kind!="later"{t.Fatal(got,rows)}
}
