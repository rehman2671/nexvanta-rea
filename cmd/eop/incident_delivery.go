package main
import("net/http";"net/url";"time";"eop.local/s1lab/internal/deliveryaudit")
func(a *app)getIncidentDelivery(w http.ResponseWriter,r *http.Request){
 if !a.admin(w,r){return}
 q,e:=url.ParseQuery(r.URL.RawQuery)
 if e!=nil||len(r.URL.RawQuery)>1024||len(q)!=1||len(q["incident"])!=1{fail(w,400,"exact incident required");return}
 a.s.mu.Lock()
 now:=time.Now().UTC()
 archive:=a.s.s.DeliveryArchive
 notifications:=a.s.s.Notifications
 if len(notifications)>deliveryaudit.LiveLimit||len(archive.Records)>deliveryaudit.ArchiveLimit{a.s.mu.Unlock();fail(w,503,"delivery scan limit exceeded");return}
 live:=make([]deliveryaudit.Record,0,len(notifications))
 for _,n:=range notifications{live=append(live,projectDeliveryRecord(n))}
 report:=deliveryaudit.BuildIncident(archive,live,q.Get("incident"),now)
 a.s.mu.Unlock()
 if report.Status=="invalid_filter"{fail(w,400,"invalid incident");return}
 jsonOut(w,200,report)
}
