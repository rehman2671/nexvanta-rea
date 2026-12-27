package main

import (
 "bytes"
 "encoding/json"
 "net/http"
 "testing"
 "time"

 "eop.local/s1lab/internal/evidencerequest"
)

func TestFleetEvidenceCampaignHTTP(t *testing.T){
 dir,a,srv,c,tok:=lab(t)
 dev,_,_:=device(t,dir,srv,c,tok)
 second,disabled:=uuid(),uuid()
 a.s.mu.Lock()
 state:=clone(a.s.s);state.Devices[second]=Device{ID:second};state.Devices[disabled]=Device{ID:disabled,Disabled:true}
 err:=a.s.saveRaw(state);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 call:=func(method,path string,in,out any,auth,browser bool,want int){
  t.Helper();var body []byte
  if in!=nil{var e error;body,e=json.Marshal(in);if e!=nil{t.Fatal(e)}}
  req,e:=http.NewRequest(method,srv.URL+path,bytes.NewReader(body));if e!=nil{t.Fatal(e)}
  if method=="POST"{req.Header.Set("Content-Type","application/json")}
  if auth{req.SetBasicAuth("lab-admin",string(pw))}
  if browser{req.Header.Set("Origin","https://example.invalid")}
  res,e:=c.Do(req);if e!=nil{t.Fatal(e)};defer res.Body.Close()
  if res.StatusCode!=want{t.Fatal(path,res.StatusCode,want)}
  if out!=nil{if e=json.NewDecoder(res.Body).Decode(out);e!=nil{t.Fatal(e)}}
 }
 base:="/lab/evidence-campaigns"
 valid:=EvidenceCampaignOpen{[]string{dev.DeviceID,second},"performance","coverage_gap"}
 call("GET",base,nil,nil,false,false,401)
 call("POST",base,valid,nil,false,false,401)
 call("POST",base,valid,nil,true,true,403)
 call("POST",base,EvidenceCampaignOpen{[]string{dev.DeviceID,disabled},"performance","coverage_gap"},nil,true,false,409)
 call("POST",base,EvidenceCampaignOpen{[]string{dev.DeviceID,dev.DeviceID},"performance","coverage_gap"},nil,true,false,400)
 var report EvidenceCampaignReport
 call("GET",base,nil,&report,true,false,200)
 if len(report.Campaigns)!=0||report.Budget.Available!=0{t.Fatal("partial batch admitted",report)}
 var campaign evidencerequest.Campaign
 call("POST",base,valid,&campaign,true,false,201)
 if campaign.ID!=1||campaign.Revision!=1||len(campaign.Targets)!=2{t.Fatal(campaign)}
 call("POST",base,valid,nil,true,false,409)
 call("GET",base,nil,&report,true,false,200)
 if len(report.Campaigns)!=1||report.Campaigns[0].Pending!=2||report.Budget.Available!=2{t.Fatal(report)}
 call("GET","/lab/evidence-campaigns-report",nil,nil,true,false,200)
 transition:=base+"/1/transition"
 call("POST",transition,EvidenceRequestTransition{1,"close"},nil,true,false,409)
 call("POST",transition,EvidenceRequestTransition{2,"cancel"},nil,true,false,409)
 call("POST",transition,EvidenceRequestTransition{1,"cancel"},&campaign,true,false,200)
 if campaign.Status!="cancelled"||campaign.Revision!=2{t.Fatal(campaign)}
 call("POST",transition,EvidenceRequestTransition{1,"cancel"},nil,true,false,409)
 restored,e:=loadStore(dir);if e!=nil{t.Fatal(e)}
 rows,ok:=evidencerequest.ReviewCampaigns(restored.s.EndpointEvidence,time.Now().UTC())
 if !ok||len(rows)!=1||rows[0].Cancelled!=2||rows[0].Pending!=0||restored.s.EndpointEvidence.Sequence!=2{t.Fatal(rows)}
}
