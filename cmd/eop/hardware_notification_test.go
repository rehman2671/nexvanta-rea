package main

import (
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)

func TestHardwareOpeningNotificationAndDedup(t *testing.T){
 now:=time.Now().UTC();before:=hardwareMaintenanceFixture(t,now,uuid())
 after:=retainHardwareMaintenance(before,"thermal",now)
 if len(after.MaintenanceTasks)!=1{t.Fatal(after.MaintenanceTasks)}
 n:=State{}
 if e:=queueHardwareOpening(&n,before,after,now);e!=nil{t.Fatal(e)}
 task:=after.MaintenanceTasks[0]
 if len(n.Notifications)!=1||n.Notifications[0].IncidentID!=task.ID||n.Notifications[0].ID!=hardwareOpeningID(task.ID)||n.Notifications[0].Rule!="HW-THERMAL"{t.Fatal(n.Notifications)}
 if e:=queueHardwareOpening(&n,before,after,now);e!=nil||len(n.Notifications)!=1{t.Fatal("replayed opening",e)}
 if e:=queueHardwareOpening(&n,after,after,now.Add(time.Minute));e!=nil||len(n.Notifications)!=1{t.Fatal("duplicate existing task",e)}
 if got:=hardwareOpeningDelivery(task,after.ID,hardwareOpeningDeliveryIndex(n.Notifications));got!="pending"{t.Fatal(got)}
 n.Notifications[0].Status="delivered"
 if got:=hardwareOpeningDelivery(task,after.ID,hardwareOpeningDeliveryIndex(n.Notifications));got!="receiver_accepted"{t.Fatal(got)}
 n.Notifications=nil
 if e:=queueHardwareOpening(&n,after,after,now);e!=nil||len(n.Notifications)!=0{t.Fatal("historical task backfill",e)}
 if got:=hardwareOpeningDelivery(task,after.ID,hardwareOpeningDeliveryIndex(n.Notifications));got!="not_retained_or_not_enqueued"{t.Fatal(got)}
}

func TestHardwareOpeningFullOutboxAndReceiver(t *testing.T){
 now:=time.Now().UTC();before:=hardwareMaintenanceFixture(t,now,uuid());after:=retainHardwareMaintenance(before,"thermal",now)
 n:=State{Notifications:make([]Notification,notificationLimit)}
 for i:=range n.Notifications{n.Notifications[i]=Notification{ID:uuid(),Status:"pending"}}
 if e:=queueHardwareOpening(&n,before,after,now);e==nil||len(n.Notifications)!=notificationLimit{t.Fatal("full queue accepted")}
 n=State{}
 if e:=queueHardwareOpening(&n,before,after,now);e!=nil{t.Fatal(e)}
 item:=n.Notifications[0]
 receiver:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  var body map[string]any
  if json.NewDecoder(r.Body).Decode(&body)!=nil||body["scope"]!="hardware_investigation"||body["maintenance_task_id"]!=item.IncidentID||body["rule"]!="HW-THERMAL"||r.Header.Get("Idempotency-Key")!=item.ID||body["evidence"]!=nil||body["attempts"]!=nil{t.Error("unexpected payload",body)}
  w.WriteHeader(204)
 }))
 defer receiver.Close()
 c,e:=notificationClient(receiver.URL+"/notifications");if e!=nil{t.Fatal(e)}
 if got:=sendNotification(context.Background(),c,receiver.URL+"/notifications",item);!got.accepted{t.Fatal(got)}
}

func TestHardwareOpeningAtomicIngestion(t *testing.T){
 dir,a,s,c,tok:=lab(t);dev,dc,_:=device(t,dir,s,c,tok)
 now:=time.Now().UTC().Add(-time.Second)
 d:=hardwareMaintenanceFixture(t,now,dev.DeviceID)
 status(t,dc,s.URL+"/lab/agent/performance","",j(t,d.Performance.Snapshot),200)
 a.s.mu.Lock();n:=clone(a.s.s)
 n.Notifications=make([]Notification,notificationLimit)
 for i:=range n.Notifications{n.Notifications[i]=Notification{ID:uuid(),Status:"pending"}}
 e:=a.s.save(n);a.s.mu.Unlock();if e!=nil{t.Fatal(e)}
 url:=s.URL+"/lab/agent/thermal-health"
 status(t,dc,url,"",j(t,d.ThermalHealth.Snapshot),503)
 restored,e:=loadStore(dir);if e!=nil{t.Fatal(e)}
 saved:=restored.s.Devices[dev.DeviceID]
 if saved.ThermalHealth!=nil||len(saved.MaintenanceTasks)!=0||len(restored.s.Notifications)!=notificationLimit{t.Fatal("partial commit")}
 a.s.mu.Lock();n=clone(a.s.s);n.Notifications=nil;e=a.s.save(n);a.s.mu.Unlock();if e!=nil{t.Fatal(e)}
 status(t,dc,url,"",j(t,d.ThermalHealth.Snapshot),200)
 restored,e=loadStore(dir);if e!=nil{t.Fatal(e)}
 saved=restored.s.Devices[dev.DeviceID]
 if saved.ThermalHealth==nil||len(saved.MaintenanceTasks)!=1||len(restored.s.Notifications)!=1||restored.s.Notifications[0].IncidentID!=saved.MaintenanceTasks[0].ID{t.Fatal("task/outbox not committed together")}
 d.ThermalHealth.Snapshot.CollectedAt=now.Add(time.Millisecond)
 status(t,dc,url,"",j(t,d.ThermalHealth.Snapshot),200)
 restored,e=loadStore(dir);if e!=nil||len(restored.s.Notifications)!=1{t.Fatal("duplicate notification",e)}
 view:=makeMaintenanceReport(restored.s,dev.DeviceID,time.Now().UTC())
 if len(view.Tasks)!=1||view.Tasks[0].OpeningDelivery!="pending"{t.Fatal(view)}
}
