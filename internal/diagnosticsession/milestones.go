package diagnosticsession

import (
 "sort"
 "time"
)

// Milestones distinguish retained evidence from administrator assertions and
// source-ledger observations. Times describe recorded events, not actual onset.
type Milestone struct {
 At time.Time `json:"at"`
 Source string `json:"source"`
 Kind string `json:"kind"`
 ID uint64 `json:"id"`
 Detail string `json:"detail,omitempty"`
}

// OrderMilestones returns a copy and uses stable ordering for equal timestamps.
func OrderMilestones(rows []Milestone) []Milestone {
 out:=append([]Milestone{},rows...)
 sort.SliceStable(out,func(i,j int)bool{return out[i].At.Before(out[j].At)})
 return out
}

// SessionMilestones projects only retained events. Evicted captures do not
// become reconstructed capture milestones even if an assessment refers to one.
func SessionMilestones(s Session) []Milestone {
 out:=[]Milestone{{s.CreatedAt,"session","opened",s.ID,""}}
 if s.Case!=nil{
  link:=s.Case.Link
  out=append(out,Milestone{link.LinkedAt,"administrator","case_linked",link.IncidentID,""})
  for _,a:=range s.Case.Assessments{
   out=append(out,Milestone{a.At,"administrator","assessment_recorded",s.ID,a.Classification})
  }
 }
 for _,c:=range s.Captures{out=append(out,Milestone{c.At,"local_assistant","capture_retained",s.ID,c.Status})}
 for _,n:=range s.Notes{out=append(out,Milestone{n.At,"administrator","note_recorded",s.ID,""})}
 if s.ClosedAt!=nil{out=append(out,Milestone{*s.ClosedAt,"session","closed",s.ID,""})}
 return OrderMilestones(out)
}
