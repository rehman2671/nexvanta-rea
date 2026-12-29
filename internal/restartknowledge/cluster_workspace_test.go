package restartknowledge

import (
 "testing"
 "time"
)

func TestClusterWorkspace(t *testing.T){
 n:=time.Date(2026,12,13,10,0,0,0,time.UTC)
 id:="00000000-0000-0000-0000-000000000001"
 open:=WorkspaceRequest{Action:"open"}
 w,status:=ChangeWorkspace(nil,"native",159,open,true,false,n)
 if status!=200||w.Revision!=1||!ValidWorkspace(*w,n){t.Fatal(w,status)}
 review:=WorkspaceRequest{1,"record_review",id,"evidence_gap_reported"}
 next,status:=ChangeWorkspace(w,"native",159,review,true,true,n.Add(time.Minute))
 if status!=200||next.Revision!=2||len(next.Reviews)!=1||next.Reviews[0].Finding!=review.Finding||w.Revision!=1||len(w.Reviews)!=0||!ValidWorkspace(*next,n.Add(time.Minute)){t.Fatal(next,status)}
 for _,tc:=range []struct{name,source string;code uint32;current *ClusterWorkspace;in WorkspaceRequest;present,member bool;at time.Time;status int}{
  {"missing cluster","native",159,nil,open,false,false,n,409},
  {"bad source","mixed",159,nil,open,true,false,n,422},
  {"zero code","native",0,nil,open,true,false,n,422},
  {"repeat open","native",159,w,open,true,false,n,409},
  {"stale revision","native",159,next,review,true,true,n.Add(time.Minute),409},
  {"nonmember","native",159,w,review,true,false,n,409},
  {"wrong source","synthetic",159,w,review,true,true,n,409},
  {"wrong code","native",292,w,review,true,true,n,409},
  {"before history","native",159,next,WorkspaceRequest{2,"record_review",id,"evidence_reviewed"},true,true,n,409},
  {"bad device","native",159,w,WorkspaceRequest{1,"record_review","bad","evidence_reviewed"},true,true,n,422},
  {"bad finding","native",159,w,WorkspaceRequest{1,"record_review",id,"verified_fix"},true,true,n,422},
  {"no workspace","native",159,nil,review,true,true,n,409},
  {"unknown action","native",159,w,WorkspaceRequest{1,"execute",id,"evidence_reviewed"},true,true,n,422},
  {"open payload","native",159,nil,WorkspaceRequest{0,"open",id,""},true,true,n,422},
 }{t.Run(tc.name,func(t *testing.T){v,c:=ChangeWorkspace(tc.current,tc.source,tc.code,tc.in,tc.present,tc.member,tc.at);if v!=nil||c!=tc.status{t.Fatal(v,c)}})}
}

func TestWorkspaceHistoryLimit(t *testing.T){
 n:=time.Date(2026,12,13,10,0,0,0,time.UTC)
 id:="00000000-0000-0000-0000-000000000001"
 w,_:=ChangeWorkspace(nil,"synthetic",159,WorkspaceRequest{Action:"open"},true,false,n)
 for i:=0;i<WorkspaceReviewLimit;i++{v,c:=ChangeWorkspace(w,"synthetic",159,WorkspaceRequest{w.Revision,"record_review",id,"follow_up_requested"},true,true,n);if c!=200{t.Fatal(c)};w=v}
 if w.Revision!=65||!ValidWorkspace(*w,n){t.Fatal(w)}
 if v,c:=ChangeWorkspace(w,"synthetic",159,WorkspaceRequest{65,"record_review",id,"evidence_reviewed"},true,true,n);v!=nil||c!=409{t.Fatal(v,c)}
 w.Reviews[0].Revision=3
 if ValidWorkspace(*w,n){t.Fatal("corrupt history accepted")}
}
