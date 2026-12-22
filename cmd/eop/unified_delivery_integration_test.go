package main

import (
 "encoding/json"
 "strings"
 "testing"
 "time"
)

func TestUnifiedDeliveryOperationsCenterIntegration(t *testing.T) {
 now:=time.Now().UTC()
 id:="00000000-0000-4000-8000-000000000002"
 item:=managerNotice(id,"opened",now)
 s:=State{Devices:map[string]Device{},Notifications:[]Notification{item}}
 r:=makeOperationsCenter(s,nil,now)
 if !r.IncidentDelivery.Available||r.IncidentDelivery.Associated!=0||r.IncidentDelivery.Unassociated!=1||r.IncidentDelivery.UnassociatedReasons==nil||r.IncidentDelivery.UnassociatedReasons.NoRetainedIncident!=1 {t.Fatal(r.IncidentDelivery)}
 found:=false
 for _,lane:=range r.Review {if lane.Area=="Incident delivery"&&lane.Count==1&&lane.Reason=="Retained notices without verified incident association" {found=true}}
 if !found {t.Fatal(r.Review)}
 data,err:=json.Marshal(r);if err!=nil||strings.Contains(string(data),id){t.Fatal(err,string(data))}
 var html strings.Builder
 if err:=operationsCenterTemplate.Execute(&html,r);err!=nil||!strings.Contains(html.String(),"Unified incident delivery intelligence")||!strings.Contains(html.String(),"Unassociated 1")||!strings.Contains(html.String(),"No retained incident 1"){t.Fatal(err,html.String())}
}
