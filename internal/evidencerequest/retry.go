package evidencerequest

import (
 "errors"
 "time"
)

const RetryLimit=2

func retryDelay(attempt int)time.Duration{
 if attempt==0{return 2*time.Minute};return 5*time.Minute
}
func retryReason(r Request)string{
 if r.Status!="expired_unresolved"||r.Source!="native"{return "not_expired_native"}
 if r.Delivery==nil{return "unclaimed_expired"}
 if r.Delivery.Outcome=="collection_failed"&&r.Delivery.ReportedAt!=nil{return "reported_failure"}
 return "execution_uncertain"
}
func RetryStatus(l Ledger,r Request,now time.Time)string{
 reason:=retryReason(r)
 if reason!="unclaimed_expired"&&reason!="reported_failure"{return reason}
 if r.RetriedBy!=0{return "already_retried"}
 if r.RetryAttempt>=RetryLimit{return "retry_limit_reached"}
 if campaignPinned(l,r.ID){return "campaign_still_open"}
 if r.FinishedAt==nil||now.Before(r.FinishedAt.Add(retryDelay(r.RetryAttempt))){return "backoff"}
 for _,v:=range l.Records{if v.DeviceID==r.DeviceID&&v.Source==r.Source&&v.Stream==r.Stream&&v.Hypothesis==r.Hypothesis&&v.ID>r.ID{return "newer_request_exists"}}
 return "eligible_for_review"
}
func retryPinned(l Ledger,id uint64)bool{
 for _,r:=range l.Records{if r.RetryOf==id||r.RetriedBy==id{return true}}
 return false
}
func sameRetryScope(a,b Request)bool{return a.DeviceID==b.DeviceID&&a.Source==b.Source&&a.Stream==b.Stream&&a.Hypothesis==b.Hypothesis}
func validRetries(l Ledger)bool{
 for _,r:=range l.Records{
  if r.RetryAttempt<0||r.RetryAttempt>RetryLimit||(r.RetryOf==0)!=(r.RetryAttempt==0){return false}
  if r.RetryOf!=0{
   if r.Source!="native"||r.RetryOf>=r.ID||campaignPinned(l,r.ID){return false}
   p:=campaignRequest(l,r.RetryOf)
   if p==nil{return false}else{
    reason:=retryReason(*p)
    if (reason!="unclaimed_expired"&&reason!="reported_failure")||p.RetriedBy!=r.ID||p.RetryAttempt+1!=r.RetryAttempt||!sameRetryScope(*p,r)||p.FinishedAt==nil||r.OpenedAt.Before(p.FinishedAt.Add(retryDelay(p.RetryAttempt))){return false}
   }
  }
  if r.RetriedBy!=0{
   reason:=retryReason(r)
   if r.RetriedBy<=r.ID||r.RetriedBy>l.Sequence||r.RetryAttempt>=RetryLimit||(reason!="unclaimed_expired"&&reason!="reported_failure"){return false}
   child:=campaignRequest(l,r.RetriedBy)
   if child==nil||child.RetryOf!=r.ID||child.RetryAttempt!=r.RetryAttempt+1||!sameRetryScope(r,*child){return false}
  }
 };return true
}
// Fresh administrator authorization only. Never reissue an unreported claim
// or a claimed submission without verified collection failure. The caller
// checks current device availability, evidence options and existing telemetry.
func Retry(l Ledger,id,revision uint64,now time.Time)(Ledger,Request,error){
 bad:=func()(Ledger,Request,error){return l,Request{},errors.New("retry rejected")}
 if !Validate(l,now){return bad()}
 p:=campaignRequest(l,id)
 if p==nil||p.Revision!=revision||RetryStatus(l,*p,now)!="eligible_for_review"{return bad()}
 next,child,err:=openRequest(l,Request{DeviceID:p.DeviceID,Source:p.Source,Stream:p.Stream,Hypothesis:p.Hypothesis},now,id)
 if err!=nil{return bad()}
 child.RetryOf=id;child.RetryAttempt=p.RetryAttempt+1
 for i,v:=range next.Records{if v.ID==id{next.Records[i].RetriedBy=child.ID};if v.ID==child.ID{next.Records[i]=child}}
 if !Validate(next,now){return bad()};return next,child,nil
}
