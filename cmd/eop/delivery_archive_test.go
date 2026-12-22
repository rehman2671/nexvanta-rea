package main

import (
 "bytes"
 "encoding/json"
 "net/http"
 "strings"
 "testing"
 "time"
 "eop.local/s1lab/internal/deliveryaudit"
)
func TestDeliveryArchivePrunePersistence(t *testing.T){
 n:=time.Now().UTC();s:=notifyStore(t,n)
 state:=clone(s.s);state.Notifications=make([]Notification,notificationLimit)
 id:=uuid()+":opened"
 for i:=range state.Notifications{state.Notifications[i]=Notification{ID:uuid(),Status:"pending"}}
 audit,e:=deliveryaudit.RecordAttempt(deliveryaudit.Audit{},0,"delivered","http_204",n);if e!=nil{t.Fatal(e)}
 state.Notifications[0]=Notification{ID:id,IncidentID:uuid(),Rule:"HW-STORAGE",Source:"native",Severity:"high",Kind:"opened",CreatedAt:n,Status:"delivered",Attempts:1,DeliveryAudit:audit}
 if e=s.save(state);e!=nil{t.Fatal(e)}
 next:=clone(s.s);item:=Notification{ID:uuid(),IncidentID:uuid(),Severity:"warning",Status:"pending",CreatedAt:n,NextAttempt:n}
 if e=appendNotification(&next,item);e!=nil{t.Fatal(e)}
 if len(next.DeliveryArchive.Records)!=1||next.DeliveryArchive.Records[0].ID!=id||len(s.s.DeliveryArchive.Records)!=0{t.Fatal("archive not staged")}
 if e=s.save(next);e!=nil{t.Fatal(e)}
 s,e=loadStore(s.dir);if e!=nil{t.Fatal(e)}
 r:=makeDeliveryArchive(s.s.DeliveryArchive,s.s.Notifications,deliveryaudit.ArchiveFilter{Page:1,ID:id},n)
 if r.Matched!=1||r.Rows[0].ArchivedAt==nil||r.Totals.Accepted!=1||r.Totals.Attempts!=1{t.Fatal(r)}
 if e=appendNotification(&next,Notification{ID:id});e==nil{t.Fatal("archived identity reused")}
 var out bytes.Buffer
 if e=deliveryArchiveTemplate.Execute(&out,r);e!=nil||!strings.Contains(out.String(),id){t.Fatal(e)}
}
func TestDeliveryArchiveAuthorization(t *testing.T){
 dir,_,s,c,_:=lab(t);pw,e:=read(dir,"admin-password");if e!=nil{t.Fatal(e)}
 for _,p:=range []string{"/lab/delivery-archive","/lab/delivery-archive-report","/lab/delivery-archive?page=0"}{
  res,e:=c.Get(s.URL+p);if e!=nil{t.Fatal(e)};res.Body.Close();if res.StatusCode!=401{t.Fatal(res.StatusCode)}
  req,_:=http.NewRequest("GET",s.URL+p,nil);req.SetBasicAuth("lab-admin",string(pw));res,e=c.Do(req);if e!=nil{t.Fatal(e)}
  want:=200;if strings.Contains(p,"page=0"){want=400};if res.StatusCode!=want{res.Body.Close();t.Fatal(res.StatusCode)}
  if p=="/lab/delivery-archive"{var r DeliveryArchiveReport;if json.NewDecoder(res.Body).Decode(&r)!=nil||r.Status!="review_summary"{res.Body.Close();t.Fatal(r)}}
  res.Body.Close()
 }
}
func TestRedriveArchivedSiblingGuard(t *testing.T){
 n:=time.Now().UTC();old:=Notification{ID:uuid(),IncidentID:uuid(),Status:"failed",Attempts:1,CreatedAt:n}
 later:=deliveryaudit.Record{ID:uuid(),IncidentID:old.IncidentID,Domain:"capacity",Severity:"warning",Status:"delivered",Attempts:1,CreatedAt:n.Add(time.Second)}
 archive,e:=(deliveryaudit.Archive{}).Add(later,n.Add(time.Second));if e!=nil{t.Fatal(e)}
 s:=State{Notifications:[]Notification{old},DeliveryArchive:archive}
 if _,_,code:=applyNotificationRedrive(s,old.ID,NotificationRedriveRequest{0,"operator_retry"},n.Add(time.Second));code!=409{t.Fatal(code)}
}
