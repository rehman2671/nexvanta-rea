package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestDiagnosticDeliveryTraceHTTP(t *testing.T) {
	dir,a,server,c,tok:=lab(t)
	out,dc,_:=device(t,dir,server,c,tok)
	now:=time.Now().UTC()
	status(t,dc,server.URL+"/lab/agent/reliability","",j(t,repeatedRestart(out.DeviceID,now)),200)
	a.s.mu.Lock()
	next:=clone(a.s.s)
	if len(next.Notifications)!=1 {a.s.mu.Unlock();t.Fatal("expected opening notice")}
	next.Notifications=append([]Notification(nil),next.Notifications...)
	next.Notifications[0].Status="delivered"
	next.Notifications[0].Attempts=1
	next.Notifications[0].LastResult="http_204"
	next.Notifications[0].NextAttempt=time.Time{}
	err:=a.s.save(next)
	a.s.mu.Unlock()
	if err!=nil {t.Fatal(err)}
	pw,err:=read(dir,"admin-password");if err!=nil{t.Fatal(err)}
	for _,path:=range []string{"/lab/diagnostic-incidents","/lab/diagnostic-incidents-report"} {
		resp,err:=c.Get(server.URL+path);if err!=nil{t.Fatal(err)}
		resp.Body.Close();if resp.StatusCode!=401{t.Fatal(resp.StatusCode)}
		req,err:=http.NewRequest("GET",server.URL+path,nil);if err!=nil{t.Fatal(err)}
		req.SetBasicAuth("lab-admin",string(pw))
		resp,err=c.Do(req);if err!=nil{t.Fatal(err)}
		body,err:=io.ReadAll(resp.Body);resp.Body.Close()
		if err!=nil||resp.StatusCode!=200||resp.Header.Get("Cache-Control")!="no-store"{t.Fatal(err,resp.StatusCode)}
		if strings.HasSuffix(path,"-report"){
			if !strings.Contains(string(body),"Opening notification delivery")||!strings.Contains(string(body),"receiver_accepted"){t.Fatal(string(body))}
		}else{
			var views []DiagnosticIncidentView
			if json.Unmarshal(body,&views)!=nil||len(views)!=1||views[0].Delivery==nil||views[0].Delivery.Status!="delivered"||views[0].Delivery.ResultClass!="receiver_accepted"{t.Fatal(string(body))}
		}
	}
}
