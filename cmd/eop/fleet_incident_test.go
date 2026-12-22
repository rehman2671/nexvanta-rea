package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFleetIncidentOpeningAndEscalation(t *testing.T) {
	n := time.Now().UTC()
	s := State{Devices:map[string]Device{}}
	for i:=0;i<2;i++ { addFleet(s.Devices,fleetDevice(n,sourceFixture,3)) }
	if e:=evaluateFleetIncidents(&s,n);e!=nil || len(s.FleetIncidents)!=0 { t.Fatal(e,s.FleetIncidents) }
	addFleet(s.Devices,fleetDevice(n,sourceFixture,1))
	if e:=evaluateFleetIncidents(&s,n);e!=nil { t.Fatal(e) }
	if len(s.FleetIncidents)!=1 || len(s.Notifications)!=1 { t.Fatal(s.FleetIncidents,s.Notifications) }
	id:=s.FleetIncidents[0].ID
	for i:=3;i<10;i++ { addFleet(s.Devices,fleetDevice(n,sourceFixture,1)) }
	if e:=evaluateFleetIncidents(&s,n.Add(time.Second));e!=nil { t.Fatal(e) }
	if e:=evaluateFleetIncidents(&s,n.Add(2*time.Second));e!=nil { t.Fatal(e) }
	v:=s.FleetIncidents[0]
	if len(s.FleetIncidents)!=1 || len(s.Notifications)!=2 || v.ID!=id || v.Opening.Affected!=3 || v.Latest.Affected!=10 || v.PeakAffected!=10 || v.Severity!="high" || s.Notifications[1].Kind!="severity_increased" { t.Fatal(v,s.Notifications) }
	if e:=evaluateFleetIncidents(&s,n.Add(time.Hour));e!=nil { t.Fatal(e) }
	r:=makeFleetIncidentReport(s,n.Add(time.Hour))
	if r.Incidents[0].Status!="open" || r.Incidents[0].EvidenceState!="not_currently_supported" || r.Incidents[0].Current!=nil || r.Incidents[0].PeakAffected!=10 || len(s.Notifications)!=2 { t.Fatal(r,s.Notifications) }
}

func TestFleetIncidentSourceIsolation(t *testing.T) {
	n:=time.Now().UTC()
	s:=State{Devices:map[string]Device{}}
	for _,src:=range []string{sourceFixture,sourceApplication} {
		for i:=0;i<2;i++ { addFleet(s.Devices,fleetDevice(n,src,3)) }
	}
	if e:=evaluateFleetIncidents(&s,n);e!=nil || len(s.FleetIncidents)!=0 { t.Fatal(e,s.FleetIncidents) }
	for _,src:=range []string{sourceFixture,sourceApplication} { addFleet(s.Devices,fleetDevice(n,src,1)) }
	if e:=evaluateFleetIncidents(&s,n);e!=nil || len(s.FleetIncidents)!=2 || len(s.Notifications)!=2 || s.FleetIncidents[0].Opening.Source==s.FleetIncidents[1].Opening.Source { t.Fatal(e,s.FleetIncidents) }
}

func TestFleetIncidentLimitAndUncappedScan(t *testing.T) {
	n:=time.Now().UTC()
	s:=State{Devices:map[string]Device{}}
	for j:=0;j<fleetIncidentLimit+1;j++ {
		// Unique valid application filenames without relying on version ordering.
		app:=uuid()+".exe"
		for i:=0;i<3;i++ {
			d:=fleetDevice(n,sourceFixture,1)
			d.Application.Snapshot.Events[0].App=app
			addFleet(s.Devices,d)
		}
	}
	if e:=evaluateFleetIncidents(&s,n);e!=nil { t.Fatal(e) }
	if len(s.FleetIncidents)!=fleetIncidentLimit || len(s.Notifications)!=fleetIncidentLimit || s.FleetEvaluation.SuppressedNewGroups!=1 || s.FleetEvaluation.MatchingGroups!=fleetIncidentLimit+1 || s.FleetEvaluation.Status!="incident_limit_reached" { t.Fatal(len(s.FleetIncidents),s.FleetEvaluation) }
	if len(makeFleetReport(s.Devices,n).Groups)!=fleetMaxGroups { t.Fatal("display cap changed") }
}

func TestFleetIncidentOutboxAtomic(t *testing.T) {
	n:=time.Now().UTC()
	s:=State{Devices:map[string]Device{},Notifications:make([]Notification,notificationLimit)}
	for i:=range s.Notifications { s.Notifications[i]=Notification{ID:uuid(),Status:"pending"} }
	for i:=0;i<3;i++ { addFleet(s.Devices,fleetDevice(n,sourceFixture,1)) }
	if e:=evaluateFleetIncidents(&s,n);e==nil || len(s.FleetIncidents)!=0 || s.FleetEvaluation!=nil || len(s.Notifications)!=notificationLimit { t.Fatal(e,s.FleetEvaluation) }
}

func TestFleetIncidentIngestionPersistenceAndAdmin(t *testing.T) {
	dir,a,server,c,tok:=lab(t)
	out,dc,_:=device(t,dir,server,c,tok)
	n:=time.Now().UTC().Add(-time.Second)
	a.s.mu.Lock()
	next:=clone(a.s.s)
	for i:=0;i<2;i++ { addFleet(next.Devices,fleetDevice(n,sourceFixture,1)) }
	e:=a.s.save(next)
	a.s.mu.Unlock()
	if e!=nil { t.Fatal(e) }
	d:=fleetDevice(n,sourceFixture,1)
	snapshot:=d.Application.Snapshot
	snapshot.DeviceID=out.DeviceID
	status(t,dc,server.URL+"/lab/agent/application","",j(t,snapshot),200)
	s,e:=loadStore(dir)
	if e!=nil || len(s.s.FleetIncidents)!=1 || len(s.s.Notifications)!=1 { t.Fatal(e) }
	u:=server.URL+"/lab/fleet-incidents"
	res,e:=c.Get(u)
	if e!=nil { t.Fatal(e) }
	res.Body.Close()
	if res.StatusCode!=401 { t.Fatal(res.StatusCode) }
	pw,e:=read(dir,"admin-password")
	if e!=nil { t.Fatal(e) }
	req,_:=http.NewRequest("GET",u,nil)
	req.SetBasicAuth("lab-admin",string(pw))
	res,e=c.Do(req)
	if e!=nil { t.Fatal(e) }
	defer res.Body.Close()
	var r FleetIncidentReport
	if res.StatusCode!=200 || json.NewDecoder(res.Body).Decode(&r)!=nil || len(r.Incidents)!=1 || r.Incidents[0].Current==nil || r.Incidents[0].Current.Affected!=3 || res.Header.Get("Cache-Control")!="no-store" { t.Fatal(res.StatusCode,r) }
	trace:=r.Incidents[0].Delivery
	if trace==nil || trace.Status!="retained_trace" || len(trace.Events)!=1 || trace.Events[0].Kind!="opened" || trace.Events[0].Status!="ready_to_process" { t.Fatal(trace) }
}

func TestFleetNotificationMinimalPayload(t *testing.T) {
	n:=time.Now().UTC()
	s:=State{Devices:map[string]Device{}}
	for i:=0;i<3;i++ { addFleet(s.Devices,fleetDevice(n,sourceFixture,1)) }
	if e:=evaluateFleetIncidents(&s,n);e!=nil { t.Fatal(e) }
	item:=s.Notifications[0]
	receiver:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		var b map[string]any
		if json.NewDecoder(r.Body).Decode(&b)!=nil || b["scope"]!="fleet" || b["rule"]!=fleetIncidentRule || b["affected_devices"]!=float64(3) || b["device_id"]!=nil || b["app"]!=nil || b["device_ids_sample"]!=nil || b["usage_bp"]!=nil || r.Header.Get("Idempotency-Key")!=item.ID { t.Error(b) }
		w.WriteHeader(204)
	}))
	defer receiver.Close()
	target:=receiver.URL+"/notifications"
	c,e:=notificationClient(target)
	if e!=nil { t.Fatal(e) }
	if r:=sendNotification(context.Background(),c,target,item);!r.accepted { t.Fatal(r) }
}
