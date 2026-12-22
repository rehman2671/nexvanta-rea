package main

import (
 "html/template"
 "net/http"
 "net/url"
 "strconv"
 "time"
 "eop.local/s1lab/internal/deliveryaudit"
)
func projectDeliveryRecord(n Notification)deliveryaudit.Record{
 p:=projectAlert(n)
 return deliveryaudit.Record{ID:n.ID,IncidentID:n.IncidentID,DeviceID:n.DeviceID,Domain:p.Domain,Rule:n.Rule,Source:n.Source,Kind:n.Kind,Severity:n.Severity,Status:n.Status,Attempts:n.Attempts,CreatedAt:n.CreatedAt,Audit:n.DeliveryAudit}
}
type DeliveryArchiveReport struct{
 deliveryaudit.ArchiveReport
 Previous string `json:"previous,omitempty"`
 Next string `json:"next,omitempty"`
 Limitation string `json:"limitation"`
}
func parseDeliveryArchiveFilter(raw string)(deliveryaudit.ArchiveFilter,bool){
 f:=deliveryaudit.ArchiveFilter{Page:1}
 if len(raw)>1024{return f,false}
 v,e:=url.ParseQuery(raw);if e!=nil{return f,false}
 for k,x:=range v{
  if len(x)!=1{return f,false}
  switch k{case "domain":f.Domain=x[0];case "status":f.Status=x[0];case "id":f.ID=x[0];case "incident":f.Incident=x[0];case "page":p,e:=strconv.Atoi(x[0]);if e!=nil||strconv.Itoa(p)!=x[0]{return f,false};f.Page=p;default:return f,false}
 }
 return f,deliveryaudit.ValidArchiveFilter(f)
}
func deliveryArchiveLink(f deliveryaudit.ArchiveFilter,p int)string{
 v:=url.Values{"page":{strconv.Itoa(p)}}
 if f.Domain!=""{v.Set("domain",f.Domain)};if f.Status!=""{v.Set("status",f.Status)};if f.ID!=""{v.Set("id",f.ID)};if f.Incident!=""{v.Set("incident",f.Incident)}
 return "/lab/delivery-archive-report?"+v.Encode()
}
func makeDeliveryArchive(a deliveryaudit.Archive,q []Notification,f deliveryaudit.ArchiveFilter,now time.Time)DeliveryArchiveReport{
 r:=DeliveryArchiveReport{Limitation:"Retained live outbox plus independently retained pruned delivered metadata in the same lab state file. At most 512 archived rows; oldest archival insertion evicted at capacity. Eviction count is not historical volume. Analytics count recorded attempts only; legacy or pre-commit attempts may be absent. Receiver acceptance is not administrator acknowledgment. Redrive outcomes are per retained record, not a cohort or calibrated success rate. Counts are global before filters, not all-time statistics. No raw payload, independent backup, tamper evidence or exactly-once guarantee."}
 if len(q)>deliveryaudit.LiveLimit||len(a.Records)>deliveryaudit.ArchiveLimit{
  r.ArchiveReport=deliveryaudit.ArchiveReport{Status:"scan_limit_exceeded",AsOf:now,Filter:f,Live:len(q),Archived:len(a.Records),Evicted:a.Evicted,Rows:[]deliveryaudit.Record{},Domains:[]deliveryaudit.DomainMetrics{}}
  return r
 }
 live:=make([]deliveryaudit.Record,0,len(q));for _,n:=range q{live=append(live,projectDeliveryRecord(n))}
 r.ArchiveReport=deliveryaudit.BuildArchive(a,live,f,now)
 if r.Status=="review_summary"{if f.Page>1{r.Previous=deliveryArchiveLink(f,f.Page-1)};if f.Page<r.Pages{r.Next=deliveryArchiveLink(f,f.Page+1)}}
 return r
}
func(a *app)readDeliveryArchive(w http.ResponseWriter,r *http.Request)(DeliveryArchiveReport,bool){
 if !a.admin(w,r){return DeliveryArchiveReport{},false}
 f,ok:=parseDeliveryArchiveFilter(r.URL.RawQuery);if !ok{fail(w,400,"invalid archive filter");return DeliveryArchiveReport{},false}
 a.s.mu.Lock();now:=time.Now().UTC();archive:=a.s.s.DeliveryArchive;q:=a.s.s.Notifications
 if len(q)>deliveryaudit.LiveLimit||len(archive.Records)>deliveryaudit.ArchiveLimit{v:=makeDeliveryArchive(archive,q,f,now);a.s.mu.Unlock();return v,true}
 archive.Records=append([]deliveryaudit.Record(nil),archive.Records...);q=append([]Notification(nil),q...);a.s.mu.Unlock()
 return makeDeliveryArchive(archive,q,f,now),true
}
func(a *app)getDeliveryArchive(w http.ResponseWriter,r *http.Request){if v,ok:=a.readDeliveryArchive(w,r);ok{jsonOut(w,200,v)}}
var deliveryArchiveTemplate=template.Must(template.New("delivery-archive").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Delivery archive and analytics</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337;margin:0}main{max-width:1200px;margin:auto;padding:24px}section{background:white;padding:18px;margin:16px 0;border:1px solid #dae1e9;border-radius:8px}table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.5rem;border-bottom:1px solid #ddd;overflow-wrap:anywhere}th{background:#e8edf4}form{display:flex;flex-wrap:wrap;gap:12px;align-items:end}label{display:grid;gap:4px}input,select,button{font:inherit;padding:6px;max-width:100%}.scroll{overflow:auto}</style><main><nav><a href="/lab/alert-center-report">Alert Center</a> · <a href="/lab/delivery-channel-health-report">Channel health</a> · <a href="/lab/delivery-archive">JSON</a></nav><h1>Delivery archive and analytics</h1><p>{{.AsOf}} · {{.Status}}</p><p>{{.Limitation}}</p>{{if eq .Status "review_summary"}}<section><h2>Retained delivery outcomes</h2><p>Live {{.Live}} · Archived {{.Archived}} · Archive evictions {{.Evicted}} · Invalid/duplicate {{.Invalid}}</p><p>Pending {{.Totals.Pending}} · Receiver accepted {{.Totals.Accepted}} · Terminal failed {{.Totals.Failed}}</p><p>Recorded attempts {{.Totals.Attempts}} · Accepted {{.Totals.AcceptedAttempts}} · Nonaccepted {{.Totals.NonAcceptedAttempts}} · Records without history {{.Totals.WithoutHistory}}</p><p>Redriven {{.Totals.Redriven}} · Accepted {{.Totals.RedriveAccepted}} · Failed {{.Totals.RedriveFailed}} · Pending {{.Totals.RedrivePending}}</p><div class="scroll"><table><tr><th>Domain</th><th>Records</th><th>Pending</th><th>Accepted</th><th>Failed</th><th>Recorded attempts</th></tr>{{range .Domains}}<tr><td>{{.Domain}}</td><td>{{.Records}}</td><td>{{.Pending}}</td><td>{{.Accepted}}</td><td>{{.Failed}}</td><td>{{.Attempts}}</td></tr>{{end}}</table></div></section><section><h2>Historical search</h2><form method="get" action="/lab/delivery-archive-report"><label>Domain<select name="domain"><option value="">All</option>{{range $d:=.Domains}}<option {{if eq $.Filter.Domain $d.Domain}}selected{{end}}>{{$d.Domain}}</option>{{end}}</select></label><label>Status<select name="status"><option value="">All</option><option {{if eq .Filter.Status "pending"}}selected{{end}}>pending</option><option {{if eq .Filter.Status "delivered"}}selected{{end}}>delivered</option><option {{if eq .Filter.Status "failed"}}selected{{end}}>failed</option></select></label><label>Exact notification ID<input name="id" maxlength="160" value="{{.Filter.ID}}"></label><label>Exact incident ID<input name="incident" maxlength="160" value="{{.Filter.Incident}}"></label><button>Search</button><a href="/lab/delivery-archive-report">Reset</a></form><p>Matched {{.Matched}} · Page {{.Filter.Page}} of {{.Pages}} {{if .Previous}}<a href="{{.Previous}}">Previous</a>{{end}} {{if .Next}}<a href="{{.Next}}">Next</a>{{end}}</p><div class="scroll"><table><tr><th>Identity</th><th>Domain / source</th><th>Outcome</th><th>Recorded audit</th></tr>{{range .Rows}}<tr><td>{{.ID}}<br>Incident {{.IncidentID}} · <a href="/lab/incident-delivery?incident={{.IncidentID | urlquery}}">Timeline JSON</a><br>{{.CreatedAt}}{{with .ArchivedAt}}<br>Archived {{.}}{{end}}</td><td>{{.Domain}} · {{.Rule}}<br>{{.Source}} · {{.Kind}}</td><td>{{.Status}} · Attempts in cycle {{.Attempts}}</td><td>{{range .Audit.History}}<p>{{.At}} · {{.Actor}} · {{.Action}} · {{.Status}} · {{.Result}} · {{.Reason}}</p>{{else}}No recorded audit suffix.{{end}}</td></tr>{{else}}<tr><td colspan="4">No matching retained records.</td></tr>{{end}}</table></div></section>{{else}}<p>Scan skipped; counts unavailable.</p>{{end}}</main></html>`))
func(a *app)deliveryArchivePage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readDeliveryArchive(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = deliveryArchiveTemplate.Execute(w,v)}}
