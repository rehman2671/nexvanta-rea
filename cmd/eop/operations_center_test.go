package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestOperationsCenterEvidenceAndHistory(t *testing.T) {
	n:=time.Now().UTC()
	d:=earlyWarningFixture(n,uuid())
	d.Performance.Snapshot.Source=performanceWindows
	d=retainEarlyWarnings(d,"performance",n)
	d=retainEarlyWarnings(d,"restart",n)
	d=retainEarlyWarnings(d,"application",n)
	h:=earlyWarningFixture(n.Add(-time.Hour),uuid())
	h=retainEarlyWarnings(h,"performance",n.Add(-time.Hour))
	q:=Device{ID:uuid(),Disabled:true}
	s:=State{Devices:map[string]Device{d.ID:d,h.ID:h,q.ID:q}}
	before,_:=json.Marshal(s)
	r:=makeOperationsCenter(s,nil,n)
	if r.Management==nil || r.Management.Enabled!=2 || r.Management.Disabled!=1 || r.Management.AsOf!=n || r.Registered!=3 {t.Fatal(r)}
	if r.Warnings==nil || r.Warnings.Current!=1 || r.Warnings.Unavailable!=1 || r.Warnings.Sources[0].Current!=1 || r.Warnings.Sources[1].Current!=1 {t.Fatal(r)}
	if r.Maintenance==nil || r.Maintenance.Total!=6 || r.Maintenance.Proposed!=6 {t.Fatal(r)}
	if r.SecurityStatus!="not_assessed" || r.AI.Sharing!="disabled" {t.Fatal(r)}
	b,_:=json.Marshal(r)
	for _,id:=range []string{d.ID,h.ID,q.ID} {if strings.Contains(string(b),id) {t.Fatal("raw device ID in overview")}}
	after,_:=json.Marshal(s)
	if string(before)!=string(after) {t.Fatal("report mutated state")}
	b2,_:=json.Marshal(makeOperationsCenter(s,nil,n))
	if string(b)!=string(b2) {t.Fatal("non-deterministic summary")}
}

func TestOperationsCenterGuardAndAIIndependence(t *testing.T) {
	n:=time.Now().UTC()
	s:=State{Devices:map[string]Device{}}
	for i:=0;i<=fleetMaxDevices;i++ {id:=uuid();s.Devices[id]=Device{ID:id}}
	s.AIAudit=[]AIAuditRecord{{ID:uuid(),PolicyRevision:1,Intent:"fleet",StartedAt:n,Status:"reserved",Facts:1}}
	r:=makeOperationsCenter(s,nil,n)
	if r.Status!="scan_limit_exceeded" || r.Management!=nil || r.Warnings!=nil || r.Maintenance!=nil || r.SecurityCoverage!=nil || len(r.Security)!=0 || len(r.Review)!=1 || r.Review[0].Area!="Incident delivery" || r.IncidentDelivery.Available || r.IncidentDelivery.Status!="scan_limit_exceeded" {t.Fatal(r)}
	if r.AI.Daily!=1 || r.AI.Audit!=1 || r.AI.Sharing!="disabled" {t.Fatal(r.AI)}
}

func TestOperationsCenterReviewUnits(t *testing.T) {
	n:=time.Now().UTC()
	d:=earlyWarningFixture(n,uuid())
	d=retainEarlyWarnings(d,"performance",n)
	r:=makeOperationsCenter(State{Devices:map[string]Device{d.ID:d}},nil,n)
	foundDevices,foundTasks:=false,false
	for _,v:=range r.Review {
		if v.Count<=0 || !strings.HasPrefix(v.Path,"/lab/") {t.Fatal(v)}
		if v.Area=="Proactive" && v.Unit=="devices within source" && v.Count==1 {foundDevices=true}
		if v.Area=="Maintenance" && v.Unit=="tasks" && v.Count==2 {foundTasks=true}
	}
	if !foundDevices || !foundTasks {t.Fatal(r.Review)}
}

func TestOperationsCenterAuthenticatedAPI(t *testing.T) {
	dir,_,srv,c,tok:=lab(t)
	out,dc,_:=device(t,dir,srv,c,tok)
	d:=earlyWarningFixture(time.Now().UTC(),out.DeviceID)
	status(t,dc,srv.URL+"/lab/agent/performance","",j(t,d.Performance.Snapshot),200)
	pw,e:=read(dir,"admin-password")
	if e!=nil {t.Fatal(e)}
	for _,path:=range []string{"/lab/operations-center","/lab/operations-center-report"} {
		resp,e:=c.Get(srv.URL+path)
		if e!=nil {t.Fatal(e)}
		resp.Body.Close()
		if resp.StatusCode!=401 {t.Fatal(resp.StatusCode)}
		req,e:=http.NewRequest("GET",srv.URL+path,nil)
		if e!=nil {t.Fatal(e)}
		req.SetBasicAuth("lab-admin",string(pw))
		resp,e=c.Do(req)
		if e!=nil {t.Fatal(e)}
		body,e:=io.ReadAll(resp.Body);resp.Body.Close()
		if e!=nil || resp.StatusCode!=200 || resp.Header.Get("Cache-Control")!="no-store" || strings.Contains(string(body),out.DeviceID) {t.Fatal(resp.StatusCode,e)}
		if strings.HasSuffix(path,"-report") {
			for _,label:=range []string{"Intelligent Operations Center","Security review","Preventive maintenance","AI governance","Manager review lanes"} {if !strings.Contains(string(body),label) {t.Fatal(label,string(body))}}
		} else {
			var r OperationsCenterReport
			if json.Unmarshal(body,&r)!=nil || r.Warnings==nil || r.Warnings.Current!=1 || r.Maintenance==nil || r.Maintenance.Total!=2 {t.Fatal(string(body))}
		}
	}
}
