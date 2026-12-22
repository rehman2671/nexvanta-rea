package main

import (
 "testing"
 "time"

 "eop.local/s1lab/internal/selfhealth"
 "eop.local/s1lab/internal/deliveryaudit"
)
func TestPlatformPreventiveEscalationAtomicQueue(t *testing.T){
 now:=time.Now().UTC()
 s:=State{PlatformPreventive:selfhealth.PreventiveLedger{Sequence:1,Active:[]selfhealth.PreventiveTask{{ID:1,Revision:1,Component:"persistence",Rule:"latency_growth",Stage:"proposed",OpenedAt:now.Add(-selfhealth.PreventiveDue),WindowEnd:now.Add(-selfhealth.PreventiveDue).Truncate(time.Minute),Baseline:10,Recent:200}}}}
 for i:=0;i<notificationLimit;i++{
  id:=uuid()
  s.Notifications=append(s.Notifications,Notification{ID:id,IncidentID:id,Status:"pending",CreatedAt:now,NextAttempt:now})
 }
 next,changed,blocked:=queuePlatformPreventiveEscalations(s,now)
 if changed||!blocked||next.PlatformPreventive.Active[0].EscalatedAt!=nil||len(next.Notifications)!=notificationLimit{t.Fatal(changed,blocked)}
 s.Notifications=s.Notifications[:notificationLimit-1]
 next,changed,blocked=queuePlatformPreventiveEscalations(s,now)
 if !changed||blocked||next.PlatformPreventive.Active[0].EscalatedAt==nil||s.PlatformPreventive.Active[0].EscalatedAt!=nil||len(next.Notifications)!=notificationLimit{t.Fatal(changed,blocked)}
 n:=next.Notifications[len(next.Notifications)-1]
 if n.ID!="platform-preventive:1:overdue"||n.Rule!=platformPreventiveRule||n.PlatformPreventiveDueAt==nil||!n.PlatformPreventiveDueAt.Equal(now){t.Fatal(n)}
 row:=projectAlert(n)
 if row.Domain!="platform"||row.DetailPath!="/lab/platform-preventive-report"||!deliveryaudit.ValidDomain(row.Domain){t.Fatal(row)}
 again,changed,blocked:=queuePlatformPreventiveEscalations(next,now.Add(time.Second))
 if changed||blocked||len(again.Notifications)!=notificationLimit{t.Fatal(changed,blocked)}
}
func TestPlatformPreventiveEscalationCollision(t *testing.T){
 now:=time.Now().UTC()
 s:=State{PlatformPreventive:selfhealth.PreventiveLedger{Sequence:1,Active:[]selfhealth.PreventiveTask{{ID:1,Revision:1,Component:"persistence",Rule:"latency_growth",Stage:"proposed",OpenedAt:now.Add(-selfhealth.PreventiveDue),WindowEnd:now.Add(-selfhealth.PreventiveDue).Truncate(time.Minute),Baseline:10,Recent:200}}},Notifications:[]Notification{{ID:"platform-preventive:1:overdue"}}}
 next,changed,blocked:=queuePlatformPreventiveEscalations(s,now)
 if changed||!blocked||next.PlatformPreventive.Active[0].EscalatedAt!=nil{t.Fatal(changed,blocked)}
}
