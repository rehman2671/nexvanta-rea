package main

import "time"

const notificationEvidenceFollowerLimit = 5

type NotificationEvidenceRecord struct {
 Position int `json:"position"`
 State string `json:"state"`
 PayloadValid bool `json:"payload_valid"`
 Attempts int `json:"attempts"`
 ResultClass string `json:"result_class"`
 RecoveryCode string `json:"recovery_code"`
 SourceRelation string `json:"source_relation,omitempty"`
 NextAttempt *time.Time `json:"next_attempt,omitempty"`
 PendingAgeSeconds *int64 `json:"pending_age_seconds,omitempty"`
 EligibleDelaySeconds *int64 `json:"eligible_delay_seconds,omitempty"`
}

type NotificationEvidenceCase struct {
 Rank int `json:"rank"`
 Tier string `json:"tier"`
 Record NotificationEvidenceRecord `json:"record"`
 Head *NotificationEvidenceRecord `json:"head,omitempty"`
 Followers []NotificationEvidenceRecord `json:"followers"`
 FollowerTotal int `json:"follower_total"`
 FollowerOmitted int `json:"follower_omitted"`
 ReviewFollowers int `json:"review_followers"`
 ReviewFollowersShown int `json:"review_followers_shown"`
 ReviewFollowersOmitted int `json:"review_followers_omitted"`
 Guidance string `json:"guidance"`
}

type NotificationEvidenceWorkbench struct {
 Available bool `json:"available"`
 Status string `json:"status"`
 Cases []NotificationEvidenceCase `json:"cases"`
 Limitation string `json:"limitation"`
}

// Build a bounded investigation view from the same report snapshot, never from
// a fresh queue lookup. No raw result text, payload or incident identifiers.
func makeNotificationEvidenceWorkbench(r NotificationOperationsReport) NotificationEvidenceWorkbench {
 out := NotificationEvidenceWorkbench{Status:"unavailable", Cases:[]NotificationEvidenceCase{}, Limitation:"Retained V1 snapshot only. Positions change when queue records are pruned or added. At most five followers per case are displayed; review-required followers are selected first and displayed in retained order. Guidance is not a verified cause, worker health, safe replay or remediation."}
 p := r.Priority
 if !r.QueueValid || r.AsOf.IsZero() || len(r.Rows)!=r.Retained || len(r.Rows)>notificationLimit || !p.Summary.Available || r.Dependencies==nil || !r.Dependencies.Available || len(p.Items)>notificationPriorityLimit || p.Summary.Shown!=len(p.Items) || p.Summary.Omitted<0 || p.Summary.Total!=p.Summary.Shown+p.Summary.Omitted { return out }
 categories:=map[string]NotificationRecoveryCategory{}
 for _, c:=range notificationRecoveryCategories(){categories[c.Code]=c}
 records:=make([]NotificationEvidenceRecord,len(r.Rows))
 followers:=make([][]int,len(r.Rows))
 for i,row:=range r.Rows {
  if row.Position!=i+1 || categories[row.RecoveryCode].Code=="" {return out}
  switch row.State {case "ready_to_process","waiting_retry","waiting_predecessor","delivered","failed": default:return out}
  switch row.ResultClass {case "not_recorded","invalid_payload","transport_error","local_error","receiver_accepted","retryable_http","nonretryable_http","unknown_result": default:return out}
  e:=NotificationEvidenceRecord{Position:row.Position,State:row.State,PayloadValid:row.PayloadValid,Attempts:row.Attempts,ResultClass:row.ResultClass,RecoveryCode:row.RecoveryCode,PendingAgeSeconds:row.PendingAgeSeconds,EligibleDelaySeconds:row.EligibleDelaySeconds}
  if row.PendingAgeSeconds!=nil && row.Dependency==nil && (row.State=="ready_to_process" || row.State=="waiting_retry") {e.NextAttempt=row.NextAttempt}
  if row.Dependency!=nil {
   h:=row.Dependency.HeadPosition-1
   if h<0 || h>=i || r.Rows[h].Dependency!=nil || row.State!="waiting_predecessor" || (r.Rows[h].State!="ready_to_process" && r.Rows[h].State!="waiting_retry") {return out}
   switch row.Dependency.SourceRelation {case "same_source","different_source","unverified":default:return out}
   e.SourceRelation=row.Dependency.SourceRelation
   followers[h]=append(followers[h],i)
  } else if row.State=="waiting_predecessor" {return out}
  records[i]=e
 }
 for i,row:=range r.Rows {if row.BlocksPending!=len(followers[i]) {return out}}
 cases:=make([]NotificationEvidenceCase,0,len(p.Items))
 seen:=map[int]bool{}
 for rank,item:=range p.Items {
  i:=item.Position-1
  if i<0 || i>=len(records) || seen[i] || item.RecoveryCode!=records[i].RecoveryCode || item.BlockedFollowers!=len(followers[i]) {return out}
  seen[i]=true
  row:=r.Rows[i]
  c:=categories[row.RecoveryCode]
  review:=0
  for _,j:=range followers[i] {if categories[records[j].RecoveryCode].Priority=="review" {review++}}
  tier:=""
  switch {case len(followers[i])>0 && (c.Priority=="review" || review>0):tier="blocking_review";case c.Priority=="review" && row.Dependency==nil:tier="independent_review";case c.Priority=="review" && row.Dependency!=nil:tier="dependent_review";case len(followers[i])>0:tier="blocking_observe"}
  if tier=="" || tier!=item.Tier || review!=item.ReviewFollowers {return out}
  v:=NotificationEvidenceCase{Rank:rank+1,Tier:tier,Record:records[i],Followers:[]NotificationEvidenceRecord{},FollowerTotal:len(followers[i]),ReviewFollowers:review,Guidance:c.Guidance}
  if row.Dependency!=nil {if item.HeadPosition!=row.Dependency.HeadPosition {return out}; h:=records[item.HeadPosition-1];v.Head=&h} else if item.HeadPosition!=0{return out}
  // Select review-required followers before observation-only records, then
  // display the selected subset in retained queue order (not dispatch order).
  selected:=map[int]bool{}
  for _,j:=range followers[i] {
   if len(selected)==notificationEvidenceFollowerLimit {break}
   if categories[records[j].RecoveryCode].Priority=="review" {selected[j]=true;v.ReviewFollowersShown++}
  }
  for _,j:=range followers[i] {
   if len(selected)==notificationEvidenceFollowerLimit {break}
   selected[j]=true
  }
  for _,j:=range followers[i] {if selected[j] {v.Followers=append(v.Followers,records[j])}}
  v.FollowerOmitted=v.FollowerTotal-len(v.Followers)
  v.ReviewFollowersOmitted=v.ReviewFollowers-v.ReviewFollowersShown
  cases=append(cases,v)
 }
 out.Available=true;out.Status="assessed";out.Cases=cases
 return out
}
