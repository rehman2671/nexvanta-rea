package main

import (
 "errors"
 "time"
)

func isHardwareOpeningRule(rule string)bool{
 switch rule{case "HW-STORAGE","HW-THERMAL","HW-WHEA":return true}
 return false
}
func hardwareOpeningID(task string)string{return task+":hardware_opened"}

// The retained hardware task is the investigation identity. Do not create
// another episode with a different ID for the same finding. Only newly
// proposed tasks create opening notices; no backfill of historical tasks.
// Caller holds the store mutex and saves the returned candidate State with
// the observation and task. On failure, the candidate outbox stays unchanged.
func queueHardwareOpening(n *State,before,after Device,now time.Time)error{
 if n==nil||after.Disabled||before.ID!=after.ID{return errors.New("invalid hardware opening transaction")}
 old:=map[string]bool{}
 for _,t:=range before.MaintenanceTasks{old[t.ID]=true}
 staged:=*n
 for _,t:=range after.MaintenanceTasks{
  if old[t.ID]||t.HardwareOpening==nil{continue}
  f:=t.HardwareOpening
  if !uuidRE.MatchString(t.ID)||!uuidRE.MatchString(after.ID)||t.Stage!="proposed"||t.Revision!=0||len(t.History)!=0||!t.OpenedAt.Equal(now)||t.Opening.At.IsZero()||t.Opening.At.After(now)||!isHardwareOpeningRule(t.Opening.Rule)||hardwareMaintenanceRule(f.Code)!=t.Opening.Rule||f.Source!=t.Opening.SourceClass||(f.Source!="native"&&f.Source!="synthetic"){return errors.New("invalid hardware proposal")}
  severity:="warning"
  switch f.Priority{case "priority_review":severity="high";case "review":default:return errors.New("invalid hardware review priority")}
  item:=Notification{ID:hardwareOpeningID(t.ID),IncidentID:t.ID,DeviceID:after.ID,Rule:t.Opening.Rule,Source:f.Source,Kind:"opened",Severity:severity,EvidenceAt:t.Opening.At,CreatedAt:now,Status:"pending",NextAttempt:now}
  for _,v:=range staged.Notifications{
   if v.ID==item.ID&&(v.IncidentID!=item.IncidentID||v.DeviceID!=item.DeviceID||v.Rule!=item.Rule||v.Source!=item.Source||v.Kind!=item.Kind||v.Severity!=item.Severity||!v.EvidenceAt.Equal(item.EvidenceAt)||!v.CreatedAt.Equal(item.CreatedAt)){return errors.New("hardware opening identity conflict")}
  }
  if err:=appendNotification(&staged,item);err!=nil{return err}
 }
 n.Notifications=staged.Notifications
 n.DeliveryArchive=staged.DeliveryArchive
 return nil
}

func hardwareOpeningDeliveryIndex(q []Notification)map[string]Notification{
 out:=map[string]Notification{}
 for _,v:=range q{if isHardwareOpeningRule(v.Rule)&&v.Kind=="opened"&&v.ID==hardwareOpeningID(v.IncidentID){out[v.ID]=v}}
 return out
}
func hardwareOpeningDelivery(t MaintenanceTask,device string,index map[string]Notification)string{
 v,ok:=index[hardwareOpeningID(t.ID)]
 if !ok{return "not_retained_or_not_enqueued"}
 if v.DeviceID!=device||v.Rule!=t.Opening.Rule||v.Source!=t.Opening.SourceClass{return "identity_conflict"}
 switch v.Status{case "pending":return "pending";case "delivered":return "receiver_accepted";case "failed":return "delivery_failed"}
 return "unknown"
}
