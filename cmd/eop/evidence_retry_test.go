package main

import (
 "bytes"
 "encoding/json"
 "net/http"
 "testing"
 "time"

 "eop.local/s1lab/internal/evidencerequest"
)

func TestEvidenceRetryAuthorizationAndRecoveryHTTP(t *testing.T){
 dir,a,srv,c,tok:=lab(t)
 dev,dc,_:=device(t,dir,srv,c,tok)
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 opened:=time.Now().UTC().Add(-evidencerequest.DispatchWindow-3*time.Minute)
 ids:=[]string{dev.DeviceID}
 l,_,err:=evidencerequest.OpenAutomaticCampaign(evidencerequest.Ledger{},ids,ids,"performance","coverage_gap",opened);if err!=nil{t.Fatal(err)}
 l,_,err=evidencerequest.AdvanceAutomatic(l,opened.Add(evidencerequest.DispatchWindow),func(evidencerequest.Request)*evidencerequest.Observation{return nil});if err!=nil{t.Fatal(err)}
 a.s.mu.Lock()
 state:=clone(a.s.s);d:=state.Devices[dev.DeviceID];d.LastSeen=nil;state.Devices[dev.DeviceID]=d;state.EndpointEvidence=l
 err=a.s.saveRaw(state);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 call:=func(method,path string,in,out any,auth,browser bool,want int){
  t.Helper();var body []byte
  if in!=nil{var e error;body,e=json.Marshal(in);if e!=nil{t.Fatal(e)}}
  req,e:=http.NewRequest(method,srv.URL+path,bytes.NewReader(body));if e!=nil{t.Fatal(e)}
  if method=="POST"{req.Header.Set("Content-Type","application/json")}
  if auth{req.SetBasicAuth("lab-admin",string(pw))}
  if browser{req.Header.Set("Origin","https://example.invalid")}
  res,e:=c.Do(req);if e!=nil{t.Fatal(e)};defer res.Body.Close()
  if res.StatusCode!=want{t.Fatal(method,path,res.StatusCode,want)}
  if out!=nil{if e=json.NewDecoder(res.Body).Decode(out);e!=nil{t.Fatal(e)}}
 }
 base:="/lab/endpoint-evidence/"+dev.DeviceID
 retry:=base+"/1/retry"
 in:=EvidenceRetryOpen{2}
 call("POST",retry,in,nil,false,false,401)
 call("POST",retry,in,nil,true,true,403)
 var report EndpointEvidenceReport
 call("GET",base,nil,&report,true,false,200)
 if len(report.Records)!=1||report.Records[0].RetryStatus!="endpoint_unavailable"{t.Fatal(report)}
 call("POST",retry,in,nil,true,false,409)
 a.s.mu.Lock()
 state=clone(a.s.s);d=state.Devices[dev.DeviceID];now:=time.Now().UTC();d.LastSeen=&now;state.Devices[dev.DeviceID]=d
 err=a.s.saveRaw(state);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 call("POST",retry,EvidenceRetryOpen{1},nil,true,false,409)
 var child evidencerequest.Request
 call("POST",retry,in,&child,true,false,201)
 if child.ID!=2||child.RetryOf!=1||child.RetryAttempt!=1||child.Status!="awaiting_snapshot"{t.Fatal(child)}
 call("POST",retry,in,nil,true,false,409)
 fresh:=earlyWarningFixture(time.Now().UTC(),dev.DeviceID)
 fresh.Performance.Snapshot.Source=performanceWindows
 status(t,dc,srv.URL+"/lab/agent/performance","",j(t,fresh.Performance.Snapshot),200)
 if err=scanEvidenceCampaigns(a.s);err!=nil{t.Fatal(err)}
 restored,e:=loadStore(dir);if e!=nil{t.Fatal(e)}
 l=restored.s.EndpointEvidence
 rows,ok:=evidencerequest.ReviewCampaigns(l,time.Now().UTC())
 if !ok||len(rows)!=1||rows[0].Expired!=1||rows[0].Reassessed!=0||len(l.Records)!=2||l.Records[0].RetriedBy!=2||l.Records[0].Status!="expired_unresolved"||l.Records[1].Status!="reassessed"||!l.Records[1].AutomaticResolution{t.Fatal(l,rows)}
}
