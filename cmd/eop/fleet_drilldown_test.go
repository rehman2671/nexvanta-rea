package main

import (
	"bytes"
	"net/http"
	"strings"
	"testing"
	"time"

	"eop.local/s1lab/internal/restartknowledge"
)

func TestFleetClusterDetailReport(t *testing.T) {
	n:=time.Now().UTC()
	makeDevice:=func(source string)Device{
		id:=uuid();at:=n.Add(-10*time.Minute);code:=uint32(159)
		e:=unclean(2,at);e.Bugcheck=&code
		return Device{ID:id,Reliability:&StoredReliability{ReliabilitySnapshot{id,source,n,[]ReliabilityEvent{boot(1,at),e},false},n}}
	}
	a,b,c,d:=makeDevice(sourceFixture),makeDevice(sourceFixture),makeDevice(sourceWindows),makeDevice(sourceFixture)
	d.Disabled=true
	s:=State{Devices:map[string]Device{a.ID:a,b.ID:b,c.ID:c,d.ID:d}}
	sel,_:=restartknowledge.ParseClusterSelector("synthetic","159","")
	r:=makeFleetClusterDetail(s,sel,n)
	if r.Status!="review_available"||r.Total!=2||r.Eligible!=2||len(r.Members)!=2{t.Fatal(r)}
	var html bytes.Buffer
	if e:=fleetClusterDetailTemplate.Execute(&html,r);e!=nil||!strings.Contains(html.String(),"/lab/unified-diagnostics-report/"+a.ID)||strings.Contains(html.String(),c.ID)||strings.Contains(html.String(),d.ID){t.Fatal(e,html.String())}
	html.Reset()
	if e:=fleetProactiveTemplate.Execute(&html,makeFleetProactive(s,n));e!=nil||!strings.Contains(html.String(),"/lab/fleet-cluster-report/synthetic/159"){t.Fatal(e,html.String())}
	b.Reliability.Snapshot.Truncated=true;s.Devices[b.ID]=b
	r=makeFleetClusterDetail(s,sel,n)
	if r.Status!="cluster_not_observed_unverified"||len(r.Members)!=0{t.Fatal(r)}
}

func TestFleetClusterDetailAuthorization(t *testing.T){
	dir,_,srv,c,_:=lab(t)
	pw,e:=read(dir,"admin-password");if e!=nil{t.Fatal(e)}
	for _,tc:=range []struct{path string;auth bool;status int}{
		{"/lab/fleet-cluster/native/159",false,401},
		{"/lab/fleet-cluster-report/native/159",false,401},
		{"/lab/fleet-cluster/native/159",true,200},
		{"/lab/fleet-cluster-report/native/159",true,200},
		{"/lab/fleet-cluster/native/0",true,422},
		{"/lab/fleet-cluster/native/159?after=bad",true,422},
		{"/lab/fleet-cluster/native/159?unknown=x",true,422},
		{"/lab/fleet-cluster/native/159?after=x&after=y",true,422},
	}{
		req,e:=http.NewRequest("GET",srv.URL+tc.path,nil);if e!=nil{t.Fatal(e)}
		if tc.auth{req.SetBasicAuth("lab-admin",string(pw))}
		resp,e:=c.Do(req);if e!=nil{t.Fatal(e)}
		resp.Body.Close()
		if resp.StatusCode!=tc.status||(tc.status==200&&resp.Header.Get("Cache-Control")!="no-store"){t.Fatal(tc,resp.StatusCode)}
	}
}
