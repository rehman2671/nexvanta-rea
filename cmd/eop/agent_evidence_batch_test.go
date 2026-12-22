package main

import (
 "bytes"
 "encoding/json"
 "net/http"
 "testing"
 "time"

 "eop.local/s1lab/internal/evidencerequest"
)

func TestAgentEvidenceBatchPriorityAndLegacyBudget(t *testing.T){
 dir,a,srv,c,tok:=lab(t)
 dev,dc,_:=device(t,dir,srv,c,tok)
 now:=time.Now().UTC().Add(-time.Minute)
 r:=evidencerequest.Request{DeviceID:dev.DeviceID,Source:"native",Stream:"system",Hypothesis:"coverage_gap"}
 l,_,err:=evidencerequest.Open(evidencerequest.Ledger{},r,now);if err!=nil{t.Fatal(err)}
 r.Stream="application";r.Hypothesis="application_fault_review"
 l,_,err=evidencerequest.Open(l,r,now);if err!=nil{t.Fatal(err)}
 a.s.mu.Lock();state:=clone(a.s.s);state.EndpointEvidence=l;err=a.s.saveRaw(state);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 call:=func(client *http.Client,path string,in,out any,want int){
  t.Helper()
  req,e:=http.NewRequest("POST",srv.URL+path,bytes.NewReader(j(t,in)));if e!=nil{t.Fatal(e)}
  req.Header.Set("Content-Type","application/json")
  res,e:=client.Do(req);if e!=nil{t.Fatal(e)};defer res.Body.Close()
  if res.StatusCode!=want{t.Fatal(path,res.StatusCode,want)}
  if out!=nil{if e=json.NewDecoder(res.Body).Decode(out);e!=nil{t.Fatal(e)}}
 }
 batch:="/lab/agent/evidence/poll-batch"
 call(c,batch,AgentEvidenceBatchPoll{[]string{"system","application"}},nil,401)
 call(dc,batch,AgentEvidenceBatchPoll{[]string{"system","system"}},nil,409)
 call(dc,batch,AgentEvidenceBatchPoll{[]string{"dump"}},nil,409)
 var offer AgentEvidenceOffer
 call(dc,batch,AgentEvidenceBatchPoll{[]string{"system","application"}},&offer,200)
 if offer.Job==nil||offer.Job.ID!=2||offer.Job.Stream!="application"{t.Fatal(offer)}
 job:=*offer.Job
 call(dc,"/lab/agent/evidence/poll",AgentEvidencePoll{"system"},&offer,200)
 if offer.Job!=nil{t.Fatal("legacy poll bypassed budget")}
 call(dc,"/lab/agent/evidence/result",AgentEvidenceResult{job.ID,job.ClaimedAt,"failed"},nil,200)
 call(dc,batch,AgentEvidenceBatchPoll{[]string{"system"}},&offer,200)
 if offer.Job!=nil{t.Fatal("cooldown bypassed")}
 restored,e:=loadStore(dir);if e!=nil{t.Fatal(e)}
 l=restored.s.EndpointEvidence
 if !evidencerequest.Validate(l,time.Now().UTC())||l.Records[0].Delivery!=nil||l.Records[1].Delivery==nil||l.Records[1].Delivery.Outcome!="collection_failed"{t.Fatal(l)}
}
