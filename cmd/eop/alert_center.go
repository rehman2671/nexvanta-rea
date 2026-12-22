package main

import (
 "html/template"
 "net/http"
 "net/url"
 "strconv"
 "time"
 "eop.local/s1lab/internal/alertcenter"
 "eop.local/s1lab/internal/deliveryaudit"
)

type AlertCenterReport struct{
 DeliveryAudits map[string]deliveryaudit.Audit `json:"delivery_audits"`
 alertcenter.Report
 Previous string `json:"previous,omitempty"`
 Next string `json:"next,omitempty"`
 Limitation string `json:"limitation"`
}
func projectAlert(n Notification)alertcenter.Item{
 domain,path:="unknown","/lab/notifications"
 var due *time.Time
 switch n.Rule{
 case "":domain,path="capacity","/lab/incidents-report"
 case "REL-002","REL-003":domain,path="reliability","/lab/diagnostic-incidents-report"
 case fleetIncidentRule:domain,path="fleet","/lab/fleet-incidents"
 case securityIncidentRule:domain,path="security","/lab/security-incidents-report"
 case securitySLARule:domain,path="security","/lab/security-sla-report";due=n.SecuritySLADueAt
 case caseSLARule:domain,path="platform","/lab/diagnostic-case-queue-report";due=n.CaseSLADueAt
 case platformPreventiveRule:domain,path="platform","/lab/platform-preventive-report";due=n.PlatformPreventiveDueAt
 default:
  if isHardwareOpeningRule(n.Rule){
   domain,path="hardware","/lab/maintenance-report"
   if isHardwareSLAMilestone(n.Kind){path="/lab/hardware-sla-report";due=n.HardwareSLADueAt}else if uuidRE.MatchString(n.DeviceID){path+="/"+n.DeviceID}
  }
 }
 return alertcenter.Item{ID:n.ID,IncidentID:n.IncidentID,DeviceID:n.DeviceID,Domain:domain,Rule:n.Rule,Source:n.Source,Kind:n.Kind,Severity:n.Severity,Status:n.Status,Attempts:n.Attempts,CreatedAt:n.CreatedAt,NextAttempt:n.NextAttempt,DueAt:due,DetailPath:path}
}
func parseAlertFilter(raw string)(alertcenter.Filter,bool){
 f:=alertcenter.Filter{Page:1}
 if len(raw)>512{return f,false}
 v,e:=url.ParseQuery(raw);if e!=nil{return f,false}
 for k,x:=range v{
  if len(x)!=1{return f,false}
  switch k{
  case "domain":f.Domain=x[0]
  case "status":f.Status=x[0]
  case "severity":f.Severity=x[0]
  case "page":p,e:=strconv.Atoi(x[0]);if e!=nil||strconv.Itoa(p)!=x[0]{return f,false};f.Page=p
  default:return f,false
  }
 }
 return f,alertcenter.ValidFilter(f)
}
func alertPageLink(f alertcenter.Filter,page int)string{
 v:=url.Values{"page":{strconv.Itoa(page)}}
 if f.Domain!=""{v.Set("domain",f.Domain)}
 if f.Status!=""{v.Set("status",f.Status)}
 if f.Severity!=""{v.Set("severity",f.Severity)}
 return "/lab/alert-center-report?"+v.Encode()
}
func makeAlertCenter(q []Notification,f alertcenter.Filter,now time.Time)AlertCenterReport{
 r:=AlertCenterReport{DeliveryAudits:map[string]deliveryaudit.Audit{},Limitation:"Retained notification records only; delivered rows may have been pruned. Counts are global before filters, not unique affected devices or current incidents. Source labels remain as recorded. Receiver acceptance does not establish human acknowledgment. Ready means eligible by retained queue timing, not worker availability or delivery guarantee. Display priority does not change delivery order. Historical deadline breaches and warnings may no longer be active. Read-only report; authorized redrive is a separate API. Delivery history is a bounded suffix and may omit older attempts. No external routing."}
 if len(q)>alertcenter.Limit{r.Report=alertcenter.Build(make([]alertcenter.Item,alertcenter.Limit+1),f,now);r.Retained=len(q);return r}
 items:=make([]alertcenter.Item,0,len(q))
 for _,n:=range q{items=append(items,projectAlert(n))}
 r.Report=alertcenter.Build(items,f,now)
 if r.Status=="review_summary"{
  byID:=map[string]deliveryaudit.Audit{}
  for _,n:=range q{if _,ok:=byID[n.ID];!ok{byID[n.ID]=n.DeliveryAudit}}
  for _,row:=range r.Rows{r.DeliveryAudits[row.ID]=byID[row.ID]}
  if f.Page>1{r.Previous=alertPageLink(f,f.Page-1)}
  if f.Page<r.Pages{r.Next=alertPageLink(f,f.Page+1)}
 }
 return r
}
func(a *app)readAlertCenter(w http.ResponseWriter,r *http.Request)(AlertCenterReport,bool){
 if !a.admin(w,r){return AlertCenterReport{},false}
 f,ok:=parseAlertFilter(r.URL.RawQuery);if !ok{fail(w,400,"invalid alert filter");return AlertCenterReport{},false}
 a.s.mu.Lock()
 // Copy only the bounded outbox and reference time. No fleet scan or store
 // mutation; release the mutex before sorting and rendering.
 now:=time.Now().UTC()
 count:=len(a.s.s.Notifications)
 if count>alertcenter.Limit{a.s.mu.Unlock();v:=makeAlertCenter(make([]Notification,alertcenter.Limit+1),f,now);v.Retained=count;return v,true}
 q:=append([]Notification{},a.s.s.Notifications...)
 a.s.mu.Unlock()
 return makeAlertCenter(q,f,now),true
}
func(a *app)getAlertCenter(w http.ResponseWriter,r *http.Request){if v,ok:=a.readAlertCenter(w,r);ok{jsonOut(w,200,v)}}
var alertCenterTemplate=template.Must(template.New("alert-center").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Nexvanta Alert Center</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337;margin:0}main{max-width:1200px;margin:auto;padding:24px}section{background:white;padding:18px;border:1px solid #dae1e9;border-radius:8px;margin:16px 0}table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.6rem;border-bottom:1px solid #ddd;overflow-wrap:anywhere}th{background:#e8edf4}.scroll{overflow:auto}form{display:flex;flex-wrap:wrap;gap:12px;align-items:end}label{display:grid;gap:4px}select,button{font:inherit;padding:6px}p{line-height:1.5}a{color:#195c9c}</style><main><nav><a href="/lab/operations-center-report">Operations center</a> · <a href="/lab/notifications">Raw outbox</a> · <a href="/lab/delivery-archive-report">Delivery archive and analytics</a> · <a href="/lab/delivery-channel-health-report">Channel health</a> · <a href="/lab/alert-center">JSON</a></nav><h1>Nexvanta Alert Center</h1><p>{{.AsOf}} · {{.Status}}</p><p>{{.Limitation}}</p>{{if eq .Status "review_summary"}}<section><h2>Retained delivery records</h2><p>Total {{.Retained}} · Pending {{.Pending}} · Receiver accepted {{.Accepted}} · Failed {{.Failed}} · Invalid/duplicate {{.Invalid}}</p><p>Ready {{.Ready}} · Waiting retry {{.Waiting}} · Blocked by prior pending {{.Blocked}}</p></section><section><h2>Filter and review</h2><form action="/lab/alert-center-report" method="get"><label>Domain<select name="domain"><option value="">All</option><option {{if eq .Filter.Domain "capacity"}}selected{{end}}>capacity</option><option {{if eq .Filter.Domain "reliability"}}selected{{end}}>reliability</option><option {{if eq .Filter.Domain "fleet"}}selected{{end}}>fleet</option><option {{if eq .Filter.Domain "hardware"}}selected{{end}}>hardware</option><option {{if eq .Filter.Domain "security"}}selected{{end}}>security</option><option {{if eq .Filter.Domain "platform"}}selected{{end}}>platform</option><option {{if eq .Filter.Domain "unknown"}}selected{{end}}>unknown</option></select></label><label>Delivery<select name="status"><option value="">All</option><option {{if eq .Filter.Status "pending"}}selected{{end}}>pending</option><option value="delivered" {{if eq .Filter.Status "delivered"}}selected{{end}}>receiver accepted</option><option {{if eq .Filter.Status "failed"}}selected{{end}}>failed</option></select></label><label>Severity<select name="severity"><option value="">All</option><option {{if eq .Filter.Severity "high"}}selected{{end}}>high</option><option {{if eq .Filter.Severity "warning"}}selected{{end}}>warning</option></select></label><button type="submit">Apply filters</button><a href="/lab/alert-center-report">Reset</a></form><p>Matched {{.Matched}} · Page {{.Filter.Page}} of {{.Pages}} {{if .Previous}} · <a href="{{.Previous}}">Previous</a>{{end}}{{if .Next}} · <a href="{{.Next}}">Next</a>{{end}}</p><div class="scroll"><table><tr><th>Domain / rule</th><th>Source / severity</th><th>Delivery</th><th>Created / due</th><th>Investigation</th></tr>{{range .Rows}}<tr><td>{{.Domain}} · {{.Rule}}<br>{{.Kind}}</td><td>{{.Source}}<br>{{.Severity}}</td><td>{{.Delivery}}<br>Attempts in cycle {{.Attempts}}{{with index $.DeliveryAudits .ID}}<details><summary>Delivery audit · revision {{.Revision}} · redrives {{.Redrives}}</summary>{{range .History}}<p>{{.At}} · {{.Actor}} · {{.Action}} · {{.Status}} · {{.Result}} · {{.Reason}}</p>{{else}}<p>No recorded audit suffix; older attempts may exist.</p>{{end}}</details>{{end}}{{if eq .Status "pending"}}<br>Next attempt {{.NextAttempt}}{{end}}</td><td>{{.CreatedAt}}{{with .DueAt}}<br>Milestone due {{.}}{{end}}</td><td><a href="{{.DetailPath}}">Related review</a><br>{{.IncidentID}}{{if .DeviceID}}<br>Device {{.DeviceID}}{{end}}<br>{{.ID}}</td></tr>{{else}}<tr><td colspan="5">No matching retained rows. Not proof of health or delivery.</td></tr>{{end}}</table></div></section>{{else}}<p>Scan skipped; counts unavailable.</p>{{end}}</main></html>`))
func(a *app)alertCenterPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readAlertCenter(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = alertCenterTemplate.Execute(w,v)}}
