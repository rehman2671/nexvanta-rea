package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"eop.local/s1lab/internal/deliveryaudit"
)

func TestOperationsCenterNotificationReviewIntegration(t *testing.T) {
	now:=time.Now().UTC()
	id:="00000000-0000-4000-8000-000000000002"
	item:=managerNotice(id,"opened",now)
	item.Status="failed"
	item.LastResult="http_400"
	item.NextAttempt=time.Time{}
	audit,err:=deliveryaudit.RecordAttempt(item.DeliveryAudit,item.Attempts,"failed","http_400",now)
	if err!=nil{t.Fatal(err)}
	item.DeliveryAudit=audit
	item.Attempts=1
	s:=State{Devices:map[string]Device{},Notifications:[]Notification{item}}
	for _,over:=range []bool{false,true} {
		if over {
			for i:=0;i<=fleetMaxDevices;i++ { key:=uuid();s.Devices[key]=Device{ID:key} }
		}
		r:=makeOperationsCenter(s,nil,now)
		if r.Notifications.Failed!=1||r.Notifications.GroupsWithFailures!=1||!r.Notifications.IncidentGroupsAvailable||!r.Notifications.Priority.Available||r.Notifications.Priority.IndependentReview!=1||r.Notifications.Priority.Total!=1 {t.Fatal(r.Notifications)}
		if over && (r.Status!="scan_limit_exceeded"||r.Management!=nil) {t.Fatal(r.Status)}
		found:=false
		for _,lane:=range r.Review {
			if lane.Area=="Notifications"&&lane.Reason=="Terminal delivery failures"&&lane.Count==1&&lane.Path=="/lab/notification-operations-report" {found=true}
		}
		if !found {t.Fatal(r.Review)}
		b,e:=json.Marshal(r);if e!=nil||strings.Contains(string(b),id){t.Fatal(e,string(b))}
		var html strings.Builder
		if e:=operationsCenterTemplate.Execute(&html,r);e!=nil||!strings.Contains(html.String(),"Notification delivery review")||!strings.Contains(html.String(),"Terminal delivery failures")||!strings.Contains(html.String(),"Notification recovery priority")||!strings.Contains(html.String(),"Independent review 1"){t.Fatal(e,html.String())}
	}
}
