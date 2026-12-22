package main

import (
 "encoding/json"
 "io"
 "net/http"
 "strings"
 "testing"
 "time"
)

func TestCapacityDeliveryHTTP(t *testing.T) {
 dir,a,server,c,_:=lab(t)
 n:=time.Now().UTC().Add(-time.Second)
 id:="00000000-0000-4000-8000-000000000001"
 incidentID:="00000000-0000-4000-8000-000000000002"
 v:=CapacityIncident{ID:incidentID,DeviceID:id,Source:sourceFixture,Status:"open",Severity:"high",OpenedAt:n,LastEvidenceAt:n,LastWarningAt:n,LastStatus:"threshold_reached",LastUsageBP:9700}
 item:=Notification{ID:incidentID+":opened",IncidentID:incidentID,DeviceID:id,Source:sourceFixture,Kind:"opened",Severity:"high",UsageBP:9700,ForecastStatus:"threshold_reached",EvidenceAt:n,CreatedAt:n,Status:"delivered",Attempts:1,LastResult:"http_204"}
 a.s.mu.Lock()
 next:=clone(a.s.s)
 next.Devices[id]=Device{ID:id,CapacityIncident:&v}
 next.Notifications=[]Notification{item}
 err:=a.s.save(next);a.s.mu.Unlock()
 if err!=nil{t.Fatal(err)}
 pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
 for _,path:=range []string{"/lab/incidents","/lab/incidents-report"} {
  resp,err:=c.Get(server.URL+path);if err!=nil{t.Fatal(err)}
  resp.Body.Close();if resp.StatusCode!=401{t.Fatal(resp.StatusCode)}
  req,_:=http.NewRequest("GET",server.URL+path,nil);req.SetBasicAuth("lab-admin",string(pw))
  resp,err=c.Do(req);if err!=nil{t.Fatal(err)}
  body,err:=io.ReadAll(resp.Body);resp.Body.Close()
  if err!=nil||resp.StatusCode!=200||resp.Header.Get("Cache-Control")!="no-store"{t.Fatal(resp.StatusCode,err)}
  if strings.HasSuffix(path,"-report"){
   if !strings.Contains(string(body),"Retained notification delivery")||!strings.Contains(string(body),"receiver_accepted"){t.Fatal(string(body))}
  }else{
   var r IncidentList
   if json.Unmarshal(body,&r)!=nil||len(r.Open)!=1||r.Open[0].Delivery==nil||len(r.Open[0].Delivery.Events)!=1||r.Open[0].Delivery.Events[0].Status!="delivered"{t.Fatal(string(body))}
  }
 }
}
