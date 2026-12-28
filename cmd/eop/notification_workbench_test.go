package main

import (
 "encoding/json"
 "reflect"
 "strings"
 "testing"
 "time"
)

func workbenchFixture() NotificationOperationsReport {
 now:=time.Date(2026,12,18,0,0,0,0,time.UTC)
 age:=int64(1200)
 rows:=[]NotificationOperationsRow{{Position:1,State:"waiting_retry",PayloadValid:true,Attempts:1,ResultClass:"retryable_http",RecoveryCode:"aged_pending",BlocksPending:7,NextAttempt:&now,PendingAgeSeconds:&age}}
 for i:=2;i<=8;i++ {rows=append(rows,NotificationOperationsRow{Position:i,State:"waiting_predecessor",PayloadValid:true,ResultClass:"not_recorded",RecoveryCode:"waiting_predecessor",Dependency:&NotificationDependency{HeadPosition:1,SourceRelation:"same_source"}})}
 rows[7].PayloadValid=false;rows[7].RecoveryCode="payload_review";rows[7].Dependency.SourceRelation="unverified"
 rows[0].ID="private-id"
 return NotificationOperationsReport{AsOf:now,QueueValid:true,Retained:len(rows),Rows:rows,Dependencies:&NotificationDependencySummary{Available:true},Priority:NotificationPriorityReport{Summary:NotificationPrioritySummary{Available:true,Total:2,Shown:2},Items:[]NotificationPriorityItem{{Position:1,Tier:"blocking_review",RecoveryCode:"aged_pending",BlockedFollowers:7,ReviewFollowers:1},{Position:8,Tier:"dependent_review",RecoveryCode:"payload_review",HeadPosition:1}}}}
}

func TestNotificationEvidenceWorkbench(t *testing.T){
 r:=workbenchFixture();before,_:=json.Marshal(r);w:=makeNotificationEvidenceWorkbench(r)
 if !w.Available || w.Status!="assessed" || len(w.Cases)!=2 {t.Fatal(w)}
 a,b:=w.Cases[0],w.Cases[1]
 if a.Rank!=1 || a.Record.Position!=1 || a.Record.Attempts!=1 || a.Record.NextAttempt==nil || a.FollowerTotal!=7 || len(a.Followers)!=5 || a.FollowerOmitted!=2 || a.ReviewFollowers!=1 || a.Followers[4].Position!=8 || a.ReviewFollowersShown!=1 || a.ReviewFollowersOmitted!=0 || b.Head==nil || b.Head.Position!=1 || b.Record.Position!=8 || b.Record.SourceRelation!="unverified" || b.Record.NextAttempt!=nil {t.Fatal(w)}
 body,_:=json.Marshal(w);after,_:=json.Marshal(r)
 if strings.Contains(string(body),"private-id") || string(before)!=string(after) || !reflect.DeepEqual(w,makeNotificationEvidenceWorkbench(r)){t.Fatal(string(body))}
}

func TestNotificationEvidenceWorkbenchBoundaries(t *testing.T){
 for _,tc:=range []struct{name string;change func(*NotificationOperationsReport)}{
 {"invalid queue",func(r *NotificationOperationsReport){r.QueueValid=false}},
 {"unavailable priority",func(r *NotificationOperationsReport){r.Priority.Summary.Available=false}},
 {"unavailable dependencies",func(r *NotificationOperationsReport){r.Dependencies.Available=false}},
 {"bad position",func(r *NotificationOperationsReport){r.Priority.Items[1].Position=99}},
 {"duplicate item",func(r *NotificationOperationsReport){r.Priority.Items[1]=r.Priority.Items[0]}},
 {"wrong head",func(r *NotificationOperationsReport){r.Priority.Items[1].HeadPosition=2}},
 {"follower mismatch",func(r *NotificationOperationsReport){r.Rows[0].BlocksPending++}},
 {"unknown result",func(r *NotificationOperationsReport){r.Rows[0].ResultClass="private-result"}},
 {"unknown source relation",func(r *NotificationOperationsReport){r.Rows[1].Dependency.SourceRelation="private-source"}},
 {"incorrect review count",func(r *NotificationOperationsReport){r.Priority.Items[0].ReviewFollowers=0}},
 {"incorrect tier",func(r *NotificationOperationsReport){r.Priority.Items[0].Tier="blocking_observe"}},
 {"inconsistent total",func(r *NotificationOperationsReport){r.Priority.Summary.Total++}},
 }{t.Run(tc.name,func(t *testing.T){r:=workbenchFixture();tc.change(&r);w:=makeNotificationEvidenceWorkbench(r);if w.Available || len(w.Cases)!=0 || w.Status!="unavailable" {t.Fatal(w)}})}
 r:=NotificationOperationsReport{QueueValid:true,AsOf:time.Now(),Dependencies:&NotificationDependencySummary{Available:true},Priority:NotificationPriorityReport{Summary:NotificationPrioritySummary{Available:true}}}
 if w:=makeNotificationEvidenceWorkbench(r);!w.Available || len(w.Cases)!=0 {t.Fatal(w)}
}
