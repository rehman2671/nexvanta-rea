package main

import (
 "strconv"
 "time"

 "eop.local/s1lab/internal/selfhealth"
)

const platformPreventiveRule = "platform_preventive_overdue"

// Queue one historical deadline breach per task. A full outbox or invalid
// archive leaves the task unmarked for a later scan; no separate sender.
func queuePlatformPreventiveEscalations(state State,now time.Time)(State,bool,bool){
 next:=state
 changed,blocked:=false,false
 for _,t:=range state.PlatformPreventive.Active{
  l,ok:=selfhealth.MarkPreventiveEscalated(next.PlatformPreventive,t.ID,now)
  if !ok{continue}
  incident:="platform-preventive:"+strconv.FormatUint(t.ID,10)
  id:=incident+":overdue"
  collision:=false
  for _,v:=range next.Notifications{if v.ID==id{collision=true;break}}
  if collision||len(next.Notifications)>notificationLimit{blocked=true;continue}
  due:=t.OpenedAt.Add(selfhealth.PreventiveDue)
  candidate:=next
  err:=appendNotification(&candidate,Notification{ID:id,IncidentID:incident,Source:t.Component,Rule:platformPreventiveRule,Kind:"maintenance_overdue",Severity:"high",EvidenceAt:t.WindowEnd,CreatedAt:now.UTC(),NextAttempt:now.UTC(),Status:"pending",PlatformPreventiveDueAt:&due})
  if err!=nil{blocked=true;continue}
  candidate.PlatformPreventive=l
  next=candidate;changed=true
 }
 return next,changed,blocked
}
