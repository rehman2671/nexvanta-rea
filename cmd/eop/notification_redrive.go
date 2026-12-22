package main

import (
 "net/http"
 "time"
 "eop.local/s1lab/internal/deliveryaudit"
)
type NotificationRedriveRequest struct{
 ExpectedRevision int `json:"expected_revision"`
 Reason string `json:"reason"`
}
// One manual retry cycle for a terminal failure. No external request in
// this transaction, no new notification identity, no reordering of rows.
func applyNotificationRedrive(s State,id string,in NotificationRedriveRequest,now time.Time)(State,Notification,int){
 if id==""||len(id)>160||in.ExpectedRevision<0||!deliveryaudit.ValidReason(in.Reason){return s,Notification{},422}
 if len(s.Notifications)>notificationLimit{return s,Notification{},409}
 index:=-1
 for i,v:=range s.Notifications{if v.ID==id{if index>=0{return s,Notification{},409};index=i}}
 if index<0{return s,Notification{},404}
 v:=s.Notifications[index]
 if v.Status!="failed"||v.IncidentID==""||v.CreatedAt.IsZero()||v.CreatedAt.After(now)||!v.NextAttempt.IsZero(){return s,Notification{},409}
 // A later retained sibling could already have been delivered or selected
 // by the worker. Reject rather than introduce a known ordering conflict.
 for _,later:=range s.Notifications[index+1:]{if later.IncidentID==v.IncidentID{return s,Notification{},409}}
 if len(s.DeliveryArchive.Records)>deliveryaudit.ArchiveLimit{return s,Notification{},409}
 for _,later:=range s.DeliveryArchive.Records{if later.ID==v.ID||(later.IncidentID==v.IncidentID&&!later.CreatedAt.Before(v.CreatedAt)){return s,Notification{},409}}
 audit,e:=deliveryaudit.Redrive(v.DeliveryAudit,in.ExpectedRevision,v.Attempts,in.Reason,now)
 if e!=nil{return s,Notification{},409}
 v.DeliveryAudit=audit;v.Attempts=0;v.Status="pending";v.NextAttempt=now.UTC();v.LastResult=""
 n:=clone(s);n.Notifications=append([]Notification{},s.Notifications...);n.Notifications[index]=v
 return n,v,200
}
func(a *app)redriveNotification(w http.ResponseWriter,r *http.Request){
 if !a.admin(w,r){return}
 if r.Header.Get("Origin")!=""||r.Header.Get("Sec-Fetch-Site")!=""{fail(w,403,"browser mutation not supported");return}
 var in NotificationRedriveRequest
 if !decode(w,r,&in){return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 n,v,code:=applyNotificationRedrive(a.s.s,r.PathValue("id"),in,time.Now().UTC())
 if code!=200{fail(w,code,"notification redrive rejected");return}
 if e:=a.s.save(n);e!=nil{fail(w,503,"notification persistence unavailable");return}
 jsonOut(w,200,v)
}
