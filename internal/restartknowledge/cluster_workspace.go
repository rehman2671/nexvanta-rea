package restartknowledge

import (
 "regexp"
 "time"
)

const WorkspaceLimit = 32
const WorkspaceReviewLimit = 64

var workspaceDeviceID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type WorkspaceRequest struct {
 ExpectedRevision int `json:"expected_revision"`
 Action string `json:"action"`
 Device string `json:"device_id"`
 Finding string `json:"finding"`
}

type WorkspaceReview struct {
 Revision int `json:"revision"`
 At time.Time `json:"at"`
 Device string `json:"device_id"`
 Finding string `json:"finding"`
}

type ClusterWorkspace struct {
 Source string `json:"source_class"`
 Code uint32 `json:"code"`
 OpenedAt time.Time `json:"opened_at"`
 Revision int `json:"revision"`
 Reviews []WorkspaceReview `json:"reviews"`
}

func validWorkspaceKey(source string, code uint32) bool {
 return (source=="native"||source=="synthetic")&&code!=0
}

func validWorkspaceFinding(kind string) bool {
 switch kind {case "evidence_reviewed","evidence_gap_reported","follow_up_requested":return true}
 return false
}

// ValidWorkspace verifies retained history, not the truth of operator reports.
func ValidWorkspace(w ClusterWorkspace, now time.Time) bool {
 if !validWorkspaceKey(w.Source,w.Code)||now.IsZero()||w.OpenedAt.IsZero()||w.OpenedAt.After(now)||len(w.Reviews)>WorkspaceReviewLimit||w.Revision!=len(w.Reviews)+1{return false}
 prev:=w.OpenedAt
 for i,r:=range w.Reviews{
  if r.Revision!=i+2||r.At.Before(prev)||r.At.After(now)||!workspaceDeviceID.MatchString(r.Device)||!validWorkspaceFinding(r.Finding){return false}
  prev=r.At
 }
 return true
}

// ChangeWorkspace consumes current membership checks from the authorized
// caller. No maintenance execution, closure or verified resolution is implied.
func ChangeWorkspace(current *ClusterWorkspace, source string, code uint32, in WorkspaceRequest, clusterPresent, member bool, now time.Time)(*ClusterWorkspace,int){
 if !validWorkspaceKey(source,code)||now.IsZero()||in.ExpectedRevision<0{return nil,422}
 switch in.Action{
 case "open":if in.Device!=""||in.Finding!=""{return nil,422}
 case "record_review":if !workspaceDeviceID.MatchString(in.Device)||!validWorkspaceFinding(in.Finding){return nil,422}
 default:return nil,422
 }
 if !clusterPresent{return nil,409}
 if current==nil{
  if in.Action!="open"||in.ExpectedRevision!=0{return nil,409}
  return &ClusterWorkspace{Source:source,Code:code,OpenedAt:now.UTC(),Revision:1,Reviews:[]WorkspaceReview{}},200
 }
 if !ValidWorkspace(*current,now)||current.Source!=source||current.Code!=code||current.Revision!=in.ExpectedRevision||in.Action!="record_review"||!member||len(current.Reviews)>=WorkspaceReviewLimit{return nil,409}
 out:=*current
 out.Revision++
 out.Reviews=append(append([]WorkspaceReview{},current.Reviews...),WorkspaceReview{Revision:out.Revision,At:now.UTC(),Device:in.Device,Finding:in.Finding})
 return &out,200
}
