package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func notificationIntegrityFixture(now time.Time) Notification {
	id := "00000000-0000-4000-8000-000000000001"
	return Notification{ID:id+":opened", IncidentID:id, DeviceID:"00000000-0000-4000-8000-000000000002",
		Source:sourceFixture, Kind:"opened", Severity:"high", UsageBP:9700, ForecastStatus:"threshold_reached",
		EvidenceAt:now.Add(-time.Minute), CreatedAt:now, Status:"pending", NextAttempt:now}
}

func TestNotificationPayloadIntegrityAcrossCurrentProducers(t *testing.T) {
	now := time.Date(2026,12,29,0,0,0,0,time.UTC)
	due := now.Add(-time.Hour)
	id := "00000000-0000-4000-8000-000000000001"
	device := "00000000-0000-4000-8000-000000000002"
	base := notificationIntegrityFixture(now)
	events := []Notification{base}
	restart := base; restart.ID=id+":opened"; restart.IncidentID=id; restart.DeviceID=device; restart.Rule="REL-002"; restart.Source=sourceWindows; restart.UsageBP=0; restart.ForecastStatus=""; restart.EvidenceAt=now.Add(-time.Minute)
	events=append(events,restart)
	app := restart; app.Rule="REL-003"; app.Source=sourceApplication; app.Severity="warning"
	events=append(events,app)
	fleet := base; fleet.ID=id+":opened"; fleet.IncidentID=id; fleet.DeviceID=""; fleet.Rule=fleetIncidentRule; fleet.Source=sourceApplication; fleet.FleetAffected=fleetHighDevices
	events=append(events,fleet)
	security := fleet; security.Rule=securityIncidentRule; security.Source=advisoryCurated; security.FleetAffected=0; security.SecurityCVE="CVE-2026-1234"; security.SecurityMatched=1
	events=append(events,security)
	securitySLA := security; securitySLA.ID=id+":sla_ack_overdue"; securitySLA.Rule=securitySLARule; securitySLA.Kind="sla_ack_overdue"; securitySLA.SecurityMatched=0; securitySLA.SecuritySLADueAt=&due; securitySLA.EvidenceAt=now
	events=append(events,securitySLA)
	caseSLA := base; caseSLA.IncidentID="diagnostic-case-1"; caseSLA.ID=caseSLA.IncidentID+":ownership"; caseSLA.DeviceID=""; caseSLA.Rule=caseSLARule; caseSLA.Source="persistence"; caseSLA.Kind="ownership_overdue"; caseSLA.UsageBP=0; caseSLA.ForecastStatus=""; caseSLA.CaseSLADueAt=&due; caseSLA.EvidenceAt=now
	events=append(events,caseSLA)
	platform := base; platform.IncidentID="platform-preventive:1"; platform.ID=platform.IncidentID+":overdue"; platform.DeviceID=""; platform.Rule=platformPreventiveRule; platform.Source="worker"; platform.Kind="maintenance_overdue"; platform.Severity="high"; platform.UsageBP=0; platform.ForecastStatus=""; platform.PlatformPreventiveDueAt=&due; platform.EvidenceAt=now
	events=append(events,platform)
	hardware := base; hardware.ID=hardwareOpeningID(id); hardware.IncidentID=id; hardware.DeviceID=device; hardware.Rule="HW-STORAGE"; hardware.Source="native"; hardware.Kind="opened"; hardware.UsageBP=0; hardware.ForecastStatus=""
	events=append(events,hardware)
	hardwareSLA := hardware; hardwareSLA.ID=id+":hardware_ack_overdue"; hardwareSLA.Kind="hardware_ack_overdue"; hardwareSLA.HardwareSLADueAt=&due
	events=append(events,hardwareSLA)
	for i, n := range events {
		if !notificationPayloadValid(n) { t.Fatalf("valid producer %d rejected: %+v",i,n) }
	}
	for _, tc := range []struct{name string; mutate func(*Notification)}{
		{"unknown rule",func(n *Notification){n.Rule="unknown"}},
		{"identity mismatch",func(n *Notification){n.ID="other"}},
		{"future evidence",func(n *Notification){n.EvidenceAt=now.Add(time.Second)}},
		{"unsupported severity",func(n *Notification){n.Severity="critical"}},
		{"capacity false threshold",func(n *Notification){n.UsageBP=9400}},
		{"capacity source mismatch",func(n *Notification){n.Source=sourceWindows}},
		{"invalid security CVE",func(n *Notification){n.SecurityCVE="invalid"}},
		{"missing security due",func(n *Notification){n.SecuritySLADueAt=nil}},
		{"future hardware due",func(n *Notification){x:=now.Add(time.Second);n.HardwareSLADueAt=&x}},
		{"invalid case component",func(n *Notification){n.Source="unknown-component"}},
	} {
		t.Run(tc.name,func(t *testing.T){
			n:=base
			switch tc.name {
			case "invalid security CVE": n=security
			case "missing security due": n=securitySLA
			case "future hardware due": n=hardwareSLA
			case "invalid case component": n=caseSLA
			}
			tc.mutate(&n)
			if notificationPayloadValid(n) { t.Fatal("invalid payload accepted",n) }
		})
	}
}

func TestNotificationEnqueueIdentityIntegrity(t *testing.T) {
	now:=time.Date(2026,12,29,0,0,0,0,time.UTC)
	base:=notificationIntegrityFixture(now)
	s:=State{}
	if err:=appendNotification(&s,base);err!=nil||len(s.Notifications)!=1 {t.Fatal(err,s.Notifications)}
	replay:=base;replay.CreatedAt=now.Add(time.Minute);replay.NextAttempt=replay.CreatedAt
	if err:=appendNotification(&s,replay);err!=nil||len(s.Notifications)!=1 {t.Fatal("exact replay",err,s.Notifications)}
	conflict:=base;conflict.Source=sourceWindows
	before:=append([]Notification(nil),s.Notifications...)
	if err:=appendNotification(&s,conflict);err==nil||len(s.Notifications)!=1||!reflect.DeepEqual(s.Notifications[0],before[0]) {t.Fatal("identity conflict accepted",err,s.Notifications)}
	invalid:=base;invalid.Status="delivered"
	if err:=appendNotification(&s,invalid);err==nil||len(s.Notifications)!=1 {t.Fatal("invalid new event accepted",err)}
}

func TestInvalidNotificationNeverReachesReceiver(t *testing.T) {
	now:=time.Now().UTC()
	n:=notificationIntegrityFixture(now);n.UsageBP=9400
	calls:=0
	server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){calls++;w.WriteHeader(http.StatusNoContent)}))
	defer server.Close()
	result:=sendNotification(context.Background(),server.Client(),server.URL,n)
	if result.label!="invalid_payload"||result.accepted||result.retry||calls!=0 {t.Fatal(result,calls)}
	s:=&store{s:State{Notifications:[]Notification{n}}}
	if ok,err:=deliverOne(context.Background(),s,server.Client(),server.URL,now);ok||err==nil||calls!=0 {t.Fatal(ok,err,calls)}
}
