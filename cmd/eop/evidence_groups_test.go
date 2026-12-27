package main

import (
 "bytes"
 "encoding/json"
 "net/http"
 "testing"
 "time"

 "eop.local/s1lab/internal/evidencerequest"
)

func TestEvidenceGroupConfirmationAndAutomaticScanHTTP(t *testing.T){
 dir,a,srv,c,tok:=lab(t)
 dev,dc,_:=device(t,dir,srv,c,tok)
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 call:=func(method,path string,in,out any,auth bool,want int){
  t.Helper();var body []byte
  if in!=nil{var e error;body,e=json.Marshal(in);if e!=nil{t.Fatal(e)}}
  req,e:=http.NewRequest(method,srv.URL+path,bytes.NewReader(body));if e!=nil{t.Fatal(e)}
  if method=="POST"{req.Header.Set("Content-Type","application/json")}
  if auth{req.SetBasicAuth("lab-admin",string(pw))}
  res,e:=c.Do(req);if e!=nil{t.Fatal(e)};defer res.Body.Close()
  if res.StatusCode!=want{t.Fatal(method,path,res.StatusCode,want)}
  if out!=nil{if e=json.NewDecoder(res.Body).Decode(out);e!=nil{t.Fatal(e)}}
 }
 group:="/lab/evidence-groups"
 query:=group+"?stream=performance&hypothesis=coverage_gap"
 var preview EvidenceGroupReport
 call("GET",query,nil,nil,false,401)
 call("GET",query,nil,&preview,true,200)
 if preview.Status!="eligible_at_snapshot"||len(preview.DeviceIDs)!=1||preview.DeviceIDs[0]!=dev.DeviceID{t.Fatal(preview)}
 second:=uuid()
 a.s.mu.Lock();state:=clone(a.s.s);state.Devices[second]=Device{ID:second};err=a.s.saveRaw(state);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 call("POST",group,EvidenceCampaignOpen{preview.DeviceIDs,"performance","coverage_gap"},nil,true,409)
 call("GET",query,nil,&preview,true,200)
 if len(preview.DeviceIDs)!=2||preview.Matched==nil||*preview.Matched!=2{t.Fatal(preview)}
 var campaign evidencerequest.Campaign
 call("POST",group,EvidenceCampaignOpen{preview.DeviceIDs,"performance","coverage_gap"},&campaign,true,201)
 if !campaign.Automatic||len(campaign.Targets)!=2||campaign.ID!=1{t.Fatal(campaign)}
 // Server-only transitions must never be accepted from administrator input.
 call("POST","/lab/endpoint-evidence/"+dev.DeviceID+"/1/transition",EvidenceRequestTransition{1,"expire"},nil,true,400)
 fresh:=earlyWarningFixture(time.Now().UTC(),dev.DeviceID)
 fresh.Performance.Snapshot.Source=performanceWindows
 status(t,dc,srv.URL+"/lab/agent/performance","",j(t,fresh.Performance.Snapshot),200)
 if err=scanEvidenceCampaigns(a.s);err!=nil{t.Fatal(err)}
 var report EvidenceCampaignReport
 call("GET","/lab/evidence-campaigns",nil,&report,true,200)
 if report.ScanStatus!="completed"||len(report.Campaigns)!=1||report.Campaigns[0].Reassessed!=1||report.Campaigns[0].Pending!=1{t.Fatal(report)}
 restored,e:=loadStore(dir);if e!=nil{t.Fatal(e)}
 if !evidencerequest.Validate(restored.s.EndpointEvidence,time.Now().UTC()){t.Fatal("invalid persisted ledger")}
 for _,r:=range restored.s.EndpointEvidence.Records{if r.DeviceID==dev.DeviceID&&(!r.AutomaticResolution||r.Status!="reassessed"||r.Evidence==nil){t.Fatal(r)}}
 // The actual adapter must not silently choose a subset of a large group.
 a.s.mu.Lock();state=clone(a.s.s);a.s.mu.Unlock()
 for i:=0;i<evidencerequest.CampaignTargets+1;i++{id:=uuid();state.Devices[id]=Device{ID:id}}
 g:=evidenceGroup(state,"performance","coverage_gap",time.Now().UTC())
 if g.Status!="group_too_large"||g.Matched==nil||*g.Matched<=evidencerequest.CampaignTargets||len(g.DeviceIDs)!=0{t.Fatal(g)}
}

func TestAutomaticEvidenceExpiryPersistence(t *testing.T){
 dir,a,_,_,_:=lab(t)
 id:=uuid();opened:=time.Now().UTC().Add(-evidencerequest.DispatchWindow-time.Minute)
 l,_,err:=evidencerequest.OpenAutomaticCampaign(evidencerequest.Ledger{},[]string{id},[]string{id},"system","coverage_gap",opened);if err!=nil{t.Fatal(err)}
 a.s.mu.Lock();state:=clone(a.s.s);state.Devices[id]=Device{ID:id};state.EndpointEvidence=l;err=a.s.saveRaw(state);a.s.mu.Unlock();if err!=nil{t.Fatal(err)}
 if err=scanEvidenceCampaigns(a.s);err!=nil{t.Fatal(err)}
 restored,e:=loadStore(dir);if e!=nil{t.Fatal(e)}
 l=restored.s.EndpointEvidence
 rows,ok:=evidencerequest.ReviewCampaigns(l,time.Now().UTC())
 if !ok||len(rows)!=1||rows[0].Expired!=1||rows[0].Reassessed!=0||!rows[0].AutoClosed||l.Records[0].Evidence!=nil{t.Fatal(rows)}
 if err=scanEvidenceCampaigns(a.s);err!=nil{t.Fatal(err)}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 if a.s.s.EndpointEvidence.Campaigns[0].Revision!=2||a.s.s.EndpointEvidence.Records[0].Revision!=2{t.Fatal("terminal record mutated")}
}
