package main

import (
 "encoding/json"
 "net/http"
 "strings"
 "testing"
 "time"

 "eop.local/s1lab/internal/problemmanagement"
)

func TestObjectiveScannerAndCancellation(t *testing.T){
 dir,a,srv,c,_:=lab(t)
 now:=time.Now().UTC().Add(-time.Minute)
 v:=problemmanagement.Objective{Component:"persistence",Rule:"repeated_failure",Owner:"ops",CaseID:1,TaskID:1,IncidentID:1,TaskRestoredAt:now.Add(-time.Minute),Start:problemmanagement.Sample{At:now,Epoch:"old-process",Completed:5,GoodStreak:3,LastFinished:now}}
 l,err:=problemmanagement.StartObjective(problemmanagement.Objectives{},v,now);if err!=nil{t.Fatal(err)}
 v.Component="ingestion";v.Start.Epoch="current-process"
 l,err=problemmanagement.StartObjective(l,v,now);if err!=nil{t.Fatal(err)}
 a.s.mu.Lock()
 state:=clone(a.s.s);state.ProblemObjectives=l;a.s.healthEpoch="current-process"
 err=a.s.saveRaw(state);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 if err=scanProblemObjectives(a.s);err!=nil{t.Fatal(err)}
 a.s.mu.Lock();first:=a.s.s.ProblemObjectives.Records[0];a.s.mu.Unlock()
 if first.Status!="interrupted"||first.StopReason!="process_changed"||first.End!=nil{t.Fatal(first)}
 // A repeated scan must not mutate a terminal objective.
 if err=scanProblemObjectives(a.s);err!=nil{t.Fatal(err)}
 a.s.mu.Lock();again:=a.s.s.ProblemObjectives.Records[0];a.s.mu.Unlock()
 if again.Revision!=first.Revision||!again.StoppedAt.Equal(*first.StoppedAt){t.Fatal(again)}
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 // The second objective may be interrupted by the discontinuity check
 // because the synthetic baseline counters do not exist in this process.
 // Use a fresh matching process-local zero-work fixture for cancellation.
 a.s.mu.Lock()
 state=clone(a.s.s)
 v.Component="backlog_worker";v.Start.Epoch="current-process"
 v.Start.At=time.Now().UTC();v.Start.LastFinished=v.Start.At
 state.ProblemObjectives,err=problemmanagement.StartObjective(state.ProblemObjectives,v,v.Start.At)
 if err==nil{err=a.s.saveRaw(state)}
 a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 path:=srv.URL+"/lab/platform-objectives/3/cancel"
 for _,tc:=range []struct{auth bool;rev string;want int}{{false,"1",401},{true,"2",409},{true,"1",200},{true,"1",409}}{
  req,e:=http.NewRequest("POST",path,strings.NewReader("{\"expected_revision\":"+tc.rev+"}"));if e!=nil{t.Fatal(e)}
  req.Header.Set("Content-Type","application/json");if tc.auth{req.SetBasicAuth("lab-admin",string(pw))}
  res,e:=c.Do(req);if e!=nil{t.Fatal(e)}
  if res.StatusCode!=tc.want{res.Body.Close();t.Fatal(res.StatusCode,tc.want)}
  if tc.want==200{var out problemmanagement.Objective;e=json.NewDecoder(res.Body).Decode(&out);if e!=nil||out.ID!=3||out.Status!="cancelled"||out.StopReason!="administrator_cancelled"{res.Body.Close();t.Fatal(out,e)}}
  res.Body.Close()
 }
 restored,err:=loadStore(dir);if err!=nil{t.Fatal(err)}
 if !problemmanagement.ValidateObjectives(restored.s.ProblemObjectives,time.Now().UTC())||restored.s.ProblemObjectives.Records[2].Status!="cancelled"{t.Fatal("terminal state not persisted")}
}
