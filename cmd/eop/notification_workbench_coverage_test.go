package main

import (
 "reflect"
 "testing"
)

func TestNotificationEvidenceFollowerCoverage(t *testing.T) {
 for _,tc:=range []struct{
  name string
  review []int
  want []int
  shown,omitted int
 }{
  {"late review retained",[]int{8},[]int{2,3,4,5,8},1,0},
  {"multiple late reviews",[]int{5,7,8},[]int{2,3,5,7,8},3,0},
  {"review cap exceeded",[]int{2,3,4,5,6,7,8},[]int{2,3,4,5,6},5,2},
  {"exact review cap",[]int{3,4,6,7,8},[]int{3,4,6,7,8},5,0},
  {"observe only",nil,[]int{2,3,4,5,6},0,0},
 } {
  t.Run(tc.name,func(t *testing.T){
   r:=workbenchFixture()
   r.Priority.Items=r.Priority.Items[:1]
   r.Priority.Items[0].ReviewFollowers=len(tc.review)
   for i:=1;i<len(r.Rows);i++ {
    r.Rows[i].PayloadValid=true
    r.Rows[i].RecoveryCode="waiting_predecessor"
    r.Rows[i].Dependency.SourceRelation="same_source"
   }
   for _,pos:=range tc.review {
    r.Rows[pos-1].PayloadValid=false
    r.Rows[pos-1].RecoveryCode="payload_review"
    r.Rows[pos-1].Dependency.SourceRelation="unverified"
    r.Priority.Items=append(r.Priority.Items,NotificationPriorityItem{Position:pos,Tier:"dependent_review",RecoveryCode:"payload_review",HeadPosition:1})
   }
   r.Priority.Summary.Total=len(r.Priority.Items)
   r.Priority.Summary.Shown=len(r.Priority.Items)
   w:=makeNotificationEvidenceWorkbench(r)
   if !w.Available || len(w.Cases)!=len(r.Priority.Items) {t.Fatal(w)}
   c:=w.Cases[0]
   got:=[]int{}
   for _,f:=range c.Followers {got=append(got,f.Position)}
   if !reflect.DeepEqual(got,tc.want) || c.FollowerTotal!=7 || c.FollowerOmitted!=2 || c.ReviewFollowers!=len(tc.review) || c.ReviewFollowersShown!=tc.shown || c.ReviewFollowersOmitted!=tc.omitted || c.ReviewFollowersShown+c.ReviewFollowersOmitted!=c.ReviewFollowers {t.Fatal(c,got)}
   if !reflect.DeepEqual(w,makeNotificationEvidenceWorkbench(r)) {t.Fatal("nondeterministic evidence")}
  })
 }
}
