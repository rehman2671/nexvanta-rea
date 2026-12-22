package main

import (
 "encoding/json"
 "net/http"
 "testing"
 "time"

 "eop.local/s1lab/internal/selfhealth"
 "eop.local/s1lab/internal/backloghealth"
)
func TestPlatformCommandPriorityAndCoverage(t *testing.T){
 s:=&store{}
 now:=time.Now().UTC()
 s.health.Expect(selfhealth.Notification,now)
 for i:=0;i<3;i++{s.health.Begin(selfhealth.Persistence,now);s.health.Finish(selfhealth.Persistence,selfhealth.Failed,now,now)}
 s.health.Stop(selfhealth.Notification)
 s.healthEpoch="epoch";s.incidentScanAt=now;s.incidentScanStatus="completed"
 ledger,_,err:=selfhealth.Evaluate(selfhealth.Ledger{},s.health.Report(now),"epoch");if err!=nil{t.Fatal(err)}
 s.s.PlatformIncidents=ledger
 r:=makePlatformCommand(s)
 if !r.Health.AsOf.Equal(r.Risk.AsOf)||len(r.Review)<2||r.Review[0].Priority!=1||r.Review[0].Scope!="persistence"||len(r.Correlation.Links)!=1{t.Fatal(r)}
 counts:=map[string]int{};for _,v:=range r.Review{counts[v.Key]++}
 if counts["component:persistence"]!=1||counts["component:notification_worker"]!=1{t.Fatal(counts)}
 s.incidentScanAt=now.Add(-time.Minute)
 r=makePlatformCommand(s)
 if r.IncidentScan!="stale"||len(r.Correlation.Links)!=0{t.Fatal(r)}
 for _,v:=range r.Review{if v.Priority==1{t.Fatal("stale dependency priority",v)}}
 s.s.PlatformIncidents.Active=append(s.s.PlatformIncidents.Active,s.s.PlatformIncidents.Active[0])
 r=makePlatformCommand(s)
 if r.IncidentLedgerStatus!="invalid"||len(r.ActiveIncidents)!=0{t.Fatal(r)}
}
func TestPlatformCommandQueueWithoutConfiguredWorker(t *testing.T){
 now:=time.Now().UTC()
 s:=&store{s:State{Notifications:[]Notification{{ID:"n",IncidentID:"i",Status:"pending",Severity:"high",CreatedAt:now.Add(-6*time.Minute),NextAttempt:now}}}}
 r:=makePlatformCommand(s)
 if r.Backlog==nil||r.Backlog.Current.HighDelayed!=1{t.Fatal(r)}
 found:=false;for _,v:=range r.Review{if v.Key=="queue:worker_disabled"{found=true}}
 if !found{t.Fatal(r)}
}
func TestPlatformCommandAuthorizationAndReadOnly(t *testing.T){
 dir,a,server,client,_:=lab(t)
 password,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 a.s.mu.Lock();before:=a.s.s.PlatformIncidents.Sequence;a.s.mu.Unlock()
 for _,path:=range []string{"/lab/platform-command","/lab/platform-command-report"}{
  res,err:=client.Get(server.URL+path);if err!=nil{t.Fatal(err)};res.Body.Close()
  if res.StatusCode!=http.StatusUnauthorized{t.Fatal(path,res.StatusCode)}
  req,err:=http.NewRequest(http.MethodGet,server.URL+path,nil);if err!=nil{t.Fatal(err)}
  req.SetBasicAuth("lab-admin",string(password));res,err=client.Do(req);if err!=nil{t.Fatal(err)}
  if res.StatusCode!=http.StatusOK||res.Header.Get("Cache-Control")!="no-store"{res.Body.Close();t.Fatal(path,res.StatusCode)}
  if path=="/lab/platform-command"{var v PlatformCommandReport;err=json.NewDecoder(res.Body).Decode(&v);res.Body.Close();if err!=nil||len(v.Health.Rows)!=6||!v.Health.AsOf.Equal(v.Risk.AsOf){t.Fatal(v,err)}}else{res.Body.Close()}
 }
 a.s.mu.Lock();defer a.s.mu.Unlock()
 if a.s.s.PlatformIncidents.Sequence!=before{t.Fatal("read changed state")}
}

func TestPlatformCommandInvalidBacklogHistoryStillShowsCurrentDelay(t *testing.T){
 now:=time.Now().UTC()
 s:=&store{s:State{Notifications:[]Notification{{ID:"n",IncidentID:"i",Status:"pending",Severity:"high",CreatedAt:now.Add(-6*time.Minute),NextAttempt:now}},NotificationBacklog:[]backloghealth.Sample{{At:now.Add(time.Hour)}}}}
 r:=makePlatformCommand(s)
 if r.QueueStatus!="invalid_history"||r.Backlog==nil||r.Backlog.Trend!="insufficient_evidence"{t.Fatal(r)}
 found:=map[string]bool{};for _,v:=range r.Review{found[v.Key]=true}
 if !found["queue:history"]||!found["queue:high_priority_delay"]||found["queue:backlog_growth"]{t.Fatal(found)}
}
