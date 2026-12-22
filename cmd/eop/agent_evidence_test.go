package main

import (
 "bytes"
 "encoding/json"
 "net/http"
 "testing"
 "time"

 "eop.local/s1lab/internal/evidencerequest"
)

func TestAgentEvidenceClaimReportAndRetention(t *testing.T){
 dir,a,srv,c,tok:=lab(t)
 dev,dc,_:=device(t,dir,srv,c,tok)
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 call:=func(client *http.Client,path string,in,out any,auth bool,want int){
  t.Helper()
  b,e:=json.Marshal(in);if e!=nil{t.Fatal(e)}
  req,e:=http.NewRequest("POST",srv.URL+path,bytes.NewReader(b));if e!=nil{t.Fatal(e)}
  req.Header.Set("Content-Type","application/json");if auth{req.SetBasicAuth("lab-admin",string(pw))}
  res,e:=client.Do(req);if e!=nil{t.Fatal(e)};defer res.Body.Close()
  if res.StatusCode!=want{t.Fatal(path,res.StatusCode,want)}
  if out!=nil{if e=json.NewDecoder(res.Body).Decode(out);e!=nil{t.Fatal(e)}}
 }
 base:="/lab/endpoint-evidence/"+dev.DeviceID
 poll:="/lab/agent/evidence/poll";result:="/lab/agent/evidence/result"
 var r evidencerequest.Request
 call(c,base,EvidenceRequestOpen{"native","performance","coverage_gap"},&r,true,201)
 call(c,base,EvidenceRequestOpen{"synthetic","performance","coverage_gap"},nil,true,201)
 call(c,poll,AgentEvidencePoll{"performance"},nil,true,401)
 call(dc,poll,AgentEvidencePoll{"dump"},nil,false,409)
 var offer AgentEvidenceOffer
 call(dc,poll,AgentEvidencePoll{"performance"},&offer,false,200)
 if offer.Job==nil||offer.Job.ID!=r.ID||offer.Job.DeviceID!=dev.DeviceID{t.Fatal(offer)}
 job:=*offer.Job
 call(dc,poll,AgentEvidencePoll{"performance"},&offer,false,200)
 if offer.Job!=nil{t.Fatal("duplicate claim")}
 call(c,result,AgentEvidenceResult{job.ID,job.ClaimedAt,"submitted"},nil,true,401)
 call(dc,result,AgentEvidenceResult{job.ID,job.ClaimedAt.Add(-time.Second),"submitted"},nil,false,409)
 d:=earlyWarningFixture(time.Now().UTC(),dev.DeviceID)
 d.Performance.Snapshot.Source=performanceWindows
 status(t,dc,srv.URL+"/lab/agent/performance","",j(t,d.Performance.Snapshot),200)
 call(dc,result,AgentEvidenceResult{job.ID,job.ClaimedAt,"submitted"},nil,false,200)
 call(dc,result,AgentEvidenceResult{job.ID,job.ClaimedAt,"submitted"},nil,false,409)
 call(dc,poll,AgentEvidencePoll{"performance"},&offer,false,200)
 if offer.Job!=nil{t.Fatal("synthetic dispatch")}
 restored,e:=loadStore(dir);if e!=nil{t.Fatal(e)}
 l:=restored.s.EndpointEvidence
 if !evidencerequest.Validate(l,time.Now().UTC())||len(l.Records)!=2||l.Records[0].Delivery==nil||l.Records[0].Delivery.Outcome!="matching_snapshot_observed"||l.Records[0].Status!="awaiting_snapshot"||l.Records[1].Delivery!=nil{t.Fatal(l)}
 call(c,base+"/1/transition",EvidenceRequestTransition{1,"reassess"},&r,true,200)
 if r.Status!="reassessed"||r.Delivery==nil||r.Evidence==nil{t.Fatal(r)}
 a.s.mu.Lock()
 state:=clone(a.s.s);device:=state.Devices[dev.DeviceID];device.Disabled=true;state.Devices[dev.DeviceID]=device
 e=a.s.saveRaw(state);a.s.mu.Unlock();if e!=nil{t.Fatal(e)}
 call(dc,poll,AgentEvidencePoll{"performance"},nil,false,403)
}
