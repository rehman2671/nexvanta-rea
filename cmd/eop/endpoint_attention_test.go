package main

import (
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "strings"
 "testing"
 "time"
)

func TestEndpointAttentionSourceIsolationAndCoverage(t *testing.T){
 now:=time.Now().UTC()
 d:=earlyWarningFixture(now,uuid())
 d.Performance.Snapshot.Source=performanceWindows
 d.LastSeen=&now
 stale:=earlyWarningFixture(now.Add(-time.Hour),uuid())
 disabled:=earlyWarningFixture(now,uuid());disabled.Disabled=true
 s:=State{Devices:map[string]Device{d.ID:d,stale.ID:stale,disabled.ID:disabled,"invalid":{ID:"invalid"}}}
 r:=makeEndpointAttention(s,now)
 if r.Status!="review_summary"||r.Review==nil||r.Registered!=4||r.Disabled!=1||r.InvalidIdentity!=1||r.Review.Evaluated!=2||r.Review.NativePositive!=1||r.Review.SyntheticPositive!=1||r.Review.Attention!=2{t.Fatal(r)}
 for _,v:=range r.Review.Rows{
  if v.ID==stale.ID&&(v.NativeDomains!=0||v.SyntheticDomains!=0){t.Fatal("stale evidence promoted",v)}
  if v.ID==d.ID&&(v.NativeDomains<1||v.SyntheticDomains<1||v.Security!="unavailable"){t.Fatal(v)}
 }
 first,_:=json.Marshal(r);second,_:=json.Marshal(makeEndpointAttention(s,now));if string(first)!=string(second){t.Fatal("non-deterministic report")}
 for i:=0;i<=fleetMaxDevices;i++{s.Devices[fmt.Sprint(i)]=Device{}}
 r=makeEndpointAttention(s,now)
 if r.Status!="scan_limit_exceeded"||r.Review!=nil{t.Fatal(r)}
}
func TestEndpointAttentionAuthorizedReport(t *testing.T){
 dir,a,srv,c,tok:=lab(t)
 out,dc,_:=device(t,dir,srv,c,tok)
 d:=earlyWarningFixture(time.Now().UTC(),out.DeviceID)
 status(t,dc,srv.URL+"/lab/agent/performance","",j(t,d.Performance.Snapshot),200)
 pw,e:=read(dir,"admin-password");if e!=nil{t.Fatal(e)}
 a.s.mu.Lock();before,e:=json.Marshal(a.s.s);a.s.mu.Unlock();if e!=nil{t.Fatal(e)}
 for _,path:=range []string{"/lab/endpoint-attention","/lab/endpoint-attention-report"}{
  res,e:=c.Get(srv.URL+path);if e!=nil{t.Fatal(e)};res.Body.Close();if res.StatusCode!=401{t.Fatal(res.StatusCode)}
  req,e:=http.NewRequest("GET",srv.URL+path,nil);if e!=nil{t.Fatal(e)};req.SetBasicAuth("lab-admin",string(pw))
  res,e=c.Do(req);if e!=nil{t.Fatal(e)}
  body,e:=io.ReadAll(res.Body);res.Body.Close()
  if e!=nil||res.StatusCode!=200||res.Header.Get("Cache-Control")!="no-store"{t.Fatal(res.StatusCode,e)}
  if strings.HasSuffix(path,"-report"){
   if !strings.Contains(string(body),"/lab/unified-diagnostics-report/"+out.DeviceID){t.Fatal(string(body))}
  }else{
   var r EndpointAttentionReport
   if json.Unmarshal(body,&r)!=nil||r.Review==nil||r.Review.Attention!=1||r.Review.SyntheticPositive!=1||len(r.Review.Rows)!=1||r.Review.Rows[0].ID!=out.DeviceID{t.Fatal(string(body))}
  }
 }
 a.s.mu.Lock();after,e:=json.Marshal(a.s.s);a.s.mu.Unlock();if e!=nil||string(before)!=string(after){t.Fatal("report changed state",e)}
}
