package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestSecurityDeliveryReportsHTTP(t *testing.T) {
	dir,a,server,c,_:=lab(t)
	now:=time.Now().UTC().Add(-time.Second)
	opened:=now.Add(-2*time.Hour)
	id:="00000000-0000-4000-8000-000000000002"
	p:=SecurityPriority{CVE:"CVE-2026-1234",MatchingDevices:2,Queue:"urgent_review",MetadataStatus:"reviewed_assertion"}
	obs:=SecurityObservation{At:opened,Priority:p}
	due:=opened.Add(time.Hour)
	v:=SecurityIncident{ID:id,Rule:securityIncidentRule,Source:sourceFixture,CVE:p.CVE,Status:"open",Severity:"high",Opening:obs,Latest:obs,PeakMatched:2,SLAEvents:[]SecuritySLAEvent{{Kind:"sla_ack_overdue",DueAt:due,QueuedAt:now,Severity:"high"}}}
	first:=Notification{ID:id+":opened",IncidentID:id,Rule:securityIncidentRule,Source:v.Source,Kind:"opened",Severity:"high",SecurityCVE:v.CVE,SecurityMatched:2,EvidenceAt:opened,CreatedAt:opened,Status:"delivered",Attempts:1,LastResult:"http_204"}
	second:=Notification{ID:id+":sla_ack_overdue",IncidentID:id,Rule:securitySLARule,Source:v.Source,Kind:"sla_ack_overdue",Severity:"high",SecurityCVE:v.CVE,SecuritySLADueAt:&due,EvidenceAt:opened,CreatedAt:now,Status:"pending",NextAttempt:now}
	a.s.mu.Lock()
	next:=clone(a.s.s);next.SecurityIncidents=[]SecurityIncident{v};next.Notifications=[]Notification{first,second}
	err:=a.s.save(next);a.s.mu.Unlock()
	if err!=nil {t.Fatal(err)}
	pw,err:=read(dir,"admin-password");if err!=nil {t.Fatal(err)}
	for _,path:=range []string{"/lab/security-incidents","/lab/security-incidents-report","/lab/security-sla","/lab/security-sla-report"} {
		resp,err:=c.Get(server.URL+path);if err!=nil {t.Fatal(err)}
		resp.Body.Close();if resp.StatusCode!=401 {t.Fatal(resp.StatusCode)}
		req,_:=http.NewRequest("GET",server.URL+path,nil);req.SetBasicAuth("lab-admin",string(pw))
		resp,err=c.Do(req);if err!=nil {t.Fatal(err)}
		body,err:=io.ReadAll(resp.Body);resp.Body.Close()
		if err!=nil||resp.StatusCode!=200||resp.Header.Get("Cache-Control")!="no-store" {t.Fatal(resp.StatusCode,err)}
		if strings.HasSuffix(path,"-report") {
			if !strings.Contains(string(body),"Retained notification delivery")||!strings.Contains(string(body),"receiver_accepted")||!strings.Contains(string(body),"Historical due") {t.Fatal(string(body))}
		} else {
			var r struct {Incidents []struct{ Delivery *SecurityDeliveryTrace `json:"notification_delivery"` } `json:"incidents"` }
			if err:=json.Unmarshal(body,&r);err!=nil||len(r.Incidents)!=1 {t.Fatal(err,string(body))}
			trace:=r.Incidents[0].Delivery
			if trace==nil||trace.Status!="retained_trace"||len(trace.Events)!=2||trace.Events[0].Status!="delivered"||trace.Events[1].Status!="ready_to_process"||trace.Events[1].DueAt==nil||!trace.Events[1].DueAt.Equal(due) {t.Fatal(trace)}
		}
	}
}
