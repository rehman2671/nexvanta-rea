package main

import (
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)

func hardwareSLAFixture(t *testing.T,now time.Time)(State,string,string){
 t.Helper();d:=retainHardwareMaintenance(hardwareMaintenanceFixture(t,now,uuid()),"thermal",now)
 if len(d.MaintenanceTasks)!=1{t.Fatal(d.MaintenanceTasks)}
 return State{Devices:map[string]Device{d.ID:d}},d.ID,d.MaintenanceTasks[0].ID
}
func TestHardwareSLAAcknowledgmentAndMilestones(t *testing.T){
 n:=time.Now().UTC();s,id,task:=hardwareSLAFixture(t,n)
 now:=n.Add(4*time.Hour)
 r:=makeHardwareSLAReport(s,now)
 if r.Total!=1||r.Overdue!=1||r.Unqueued!=1{t.Fatal(r)}
 s,v,code:=applyMaintenance(s,id,task,MaintenanceRequest{0,"acknowledge","",""},now)
 if code!=200||v.Stage!="proposed"||v.Revision!=1{t.Fatal(code,v)}
 if _,_,code=applyMaintenance(s,id,task,MaintenanceRequest{1,"acknowledge","",""},now);code!=409{t.Fatal(code)}
 r=makeHardwareSLAReport(s,now)
 if r.Overdue!=0||r.Rows[0].Deadlines[0].Status!="completed_on_time"{t.Fatal(r)}
 s,v,code=applyMaintenance(s,id,task,MaintenanceRequest{1,"assign","team-1",""},n.Add(13*time.Hour))
 if code!=200{t.Fatal(code)}
 r=makeHardwareSLAReport(s,n.Add(13*time.Hour))
 if r.Rows[0].Deadlines[1].Status!="completed_late"{t.Fatal(r)}
 s,v,code=applyMaintenance(s,id,task,MaintenanceRequest{2,"start","",""},n.Add(14*time.Hour))
 if code!=200{t.Fatal(code)}
 r=makeHardwareSLAReport(s,n.Add(73*time.Hour))
 if r.Overdue!=0||r.Rows[0].Deadlines[2].Status!="completed_on_time"{t.Fatal(r)}
}
func TestHardwareSLAQueueDurableDedup(t *testing.T){
 n:=time.Now().UTC();s,id,task:=hardwareSLAFixture(t,n)
 now:=n.Add(73*time.Hour)
 next,count,blocked:=queueHardwareSLA(s,now)
 if blocked||count!=3||len(next.Notifications)!=3||len(next.Devices[id].MaintenanceTasks[0].HardwareSLAEvents)!=3||len(s.Devices[id].MaintenanceTasks[0].HardwareSLAEvents)!=0{t.Fatal(count,blocked,next)}
 raw,e:=json.Marshal(next);if e!=nil{t.Fatal(e)}
 var restored State;if e=json.Unmarshal(raw,&restored);e!=nil{t.Fatal(e)}
 restored.Notifications=nil // delivered entries can have been pruned
 if _,count,blocked=queueHardwareSLA(restored,now.Add(time.Minute));count!=0||blocked{t.Fatal(count,blocked)}
 if r:=makeHardwareSLAReport(restored,now);r.Overdue!=1||r.Unqueued!=0{t.Fatal(r)}
 s.Notifications=make([]Notification,notificationLimit)
 for i:=range s.Notifications{s.Notifications[i]=Notification{ID:uuid(),Status:"pending"}}
 next,count,blocked=queueHardwareSLA(s,now)
 if !blocked||count!=0||len(next.Devices[id].MaintenanceTasks[0].HardwareSLAEvents)!=0{t.Fatal(count,blocked)}
 item:=Notification{ID:task+":hardware_ack_overdue",IncidentID:task,DeviceID:id,Rule:"HW-THERMAL",Kind:"hardware_ack_overdue",Source:"synthetic",Severity:"warning",HardwareSLADueAt:&now,EvidenceAt:n,CreatedAt:now,Status:"pending",NextAttempt:now}
 receiver:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){var body map[string]any;if json.NewDecoder(r.Body).Decode(&body)!=nil||body["scope"]!="hardware_sla"||body["due_at"]==nil||r.Header.Get("Idempotency-Key")!=item.ID{t.Error(body)};w.WriteHeader(204)}));defer receiver.Close()
 c,e:=notificationClient(receiver.URL+"/notifications");if e!=nil{t.Fatal(e)}
 if x:=sendNotification(context.Background(),c,receiver.URL+"/notifications",item);!x.accepted{t.Fatal(x)}
}
func TestHardwareSLAAssignmentImplicitAcknowledgment(t *testing.T){
 n:=time.Now().UTC();s,id,task:=hardwareSLAFixture(t,n)
 s,_,code:=applyMaintenance(s,id,task,MaintenanceRequest{0,"assign","team-1",""},n.Add(time.Hour));if code!=200{t.Fatal(code)}
 r:=makeHardwareSLAReport(s,n.Add(5*time.Hour))
 if r.Overdue!=0||r.Rows[0].Deadlines[0].Status!="completed_on_time"{t.Fatal(r)}
 d:=s.Devices[id];d.Disabled=true;s.Devices[id]=d
 if r=makeHardwareSLAReport(s,n.Add(100*time.Hour));r.Total!=0{t.Fatal(r)}
}
