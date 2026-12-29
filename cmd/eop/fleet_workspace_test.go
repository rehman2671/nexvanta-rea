package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"eop.local/s1lab/internal/restartknowledge"
)

func TestFleetWorkspaceLifecycle(t *testing.T){
	n:=time.Now().UTC()
	makeDevice:=func(source string)Device{
		id:=uuid();at:=n.Add(-10*time.Minute);code:=uint32(159)
		e:=unclean(2,at);e.Bugcheck=&code
		return Device{ID:id,Reliability:&StoredReliability{ReliabilitySnapshot{id,source,n,[]ReliabilityEvent{boot(1,at),e},false},n}}
	}
	a,b,c:=makeDevice(sourceFixture),makeDevice(sourceFixture),makeDevice(sourceWindows)
	s:=State{Devices:map[string]Device{a.ID:a,b.ID:b,c.ID:c}}
	sel,_:=restartknowledge.ParseClusterSelector("synthetic","159","")
	next,w,code:=applyFleetWorkspace(s,sel,restartknowledge.WorkspaceRequest{Action:"open"},n)
	if code!=200||w.Revision!=1||len(s.ClusterWorkspaces)!=0{t.Fatal(code,w)}
	in:=restartknowledge.WorkspaceRequest{ExpectedRevision:1,Action:"record_review",Device:c.ID,Finding:"evidence_reviewed"}
	if _,_,code=applyFleetWorkspace(next,sel,in,n);code!=409{t.Fatal(code)}
	in.Device=a.ID
	s2,w,code:=applyFleetWorkspace(next,sel,in,n)
	if code!=200||w.Revision!=2||len(next.ClusterWorkspaces[0].Reviews)!=0{t.Fatal(code,w)}
	if _,_,code=applyFleetWorkspace(s2,sel,in,n);code!=409{t.Fatal(code)}
	raw,e:=json.Marshal(s2);if e!=nil{t.Fatal(e)}
	var restored State
	if json.Unmarshal(raw,&restored)!=nil{t.Fatal("state round trip")}
	b.Disabled=true;restored.Devices[b.ID]=b
	r:=workspaceReport(restored,sel,n)
	if r.Status!="retained_history"||r.ClusterStatus!="cluster_not_observed_unverified"||len(r.Workspace.Reviews)!=1{t.Fatal(r)}
	in.ExpectedRevision=2
	if _,_,code=applyFleetWorkspace(restored,sel,in,n);code!=409{t.Fatal(code)}
	var html bytes.Buffer
	if e:=fleetWorkspaceTemplate.Execute(&html,r);e!=nil||!strings.Contains(html.String(),"Retained operator review history"){t.Fatal(e)}
	restored.ClusterWorkspaces=append(restored.ClusterWorkspaces,restored.ClusterWorkspaces[0])
	if r=workspaceReport(restored,sel,n);r.Status!="history_invalid"||r.Workspace!=nil{t.Fatal(r)}
}

func TestFleetWorkspaceAuthorization(t *testing.T){
	dir,_,srv,c,_:=lab(t)
	pw,e:=read(dir,"admin-password");if e!=nil{t.Fatal(e)}
	for _,tc:=range []struct{method,path,body string;auth,origin bool;code int}{
		{"GET","/lab/fleet-workspace/native/159","",false,false,401},
		{"GET","/lab/fleet-workspace-report/native/159","",true,false,200},
		{"GET","/lab/fleet-workspace/native/0","",true,false,422},
		{"POST","/lab/fleet-workspace/native/159",`{"expected_revision":0,"action":"open","device_id":"","finding":""}`,false,false,401},
		{"POST","/lab/fleet-workspace/native/159",`{"expected_revision":0,"action":"open","device_id":"","finding":""}`,true,true,403},
		{"POST","/lab/fleet-workspace/native/159",`{"expected_revision":0,"action":"open","device_id":"","finding":""}`,true,false,409},
		{"POST","/lab/fleet-workspace/native/159",`{"expected_revision":0,"action":"open","device_id":"","finding":null}`,true,false,400},
	}{
		req,e:=http.NewRequest(tc.method,srv.URL+tc.path,strings.NewReader(tc.body));if e!=nil{t.Fatal(e)}
		if tc.auth{req.SetBasicAuth("lab-admin",string(pw))}
		if tc.origin{req.Header.Set("Origin","https://example.invalid")}
		if tc.method=="POST"{req.Header.Set("Content-Type","application/json")}
		resp,e:=c.Do(req);if e!=nil{t.Fatal(e)}
		resp.Body.Close()
		if resp.StatusCode!=tc.code{t.Fatal(tc,resp.StatusCode)}
	}
}
