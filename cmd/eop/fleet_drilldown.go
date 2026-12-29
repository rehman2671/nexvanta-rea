package main

import (
	"html/template"
	"net/http"
	"net/url"
	"time"

	"eop.local/s1lab/internal/restartknowledge"
)

func makeFleetClusterDetail(s State, sel restartknowledge.ClusterSelector, now time.Time) restartknowledge.ClusterDetail {
	if len(s.Devices) > restartknowledge.PeerSignatureLimit {
		return restartknowledge.EmptyClusterDetail(sel, "scan_limit_exceeded")
	}
	rows, _ := fleetClusterInputs(s, now)
	return restartknowledge.SelectClusterDetail(sel, rows)
}

func (a *app) readFleetClusterDetail(w http.ResponseWriter, r *http.Request) (restartknowledge.ClusterDetail, bool) {
	if !a.admin(w,r) { return restartknowledge.ClusterDetail{},false }
	q,e:=url.ParseQuery(r.URL.RawQuery)
	if e!=nil {fail(w,422,"invalid cluster selector");return restartknowledge.ClusterDetail{},false}
	for k,v:=range q {if k!="after"||len(v)!=1||v[0]=="" {fail(w,422,"invalid cluster selector");return restartknowledge.ClusterDetail{},false}}
	sel,ok:=restartknowledge.ParseClusterSelector(r.PathValue("source"),r.PathValue("code"),q.Get("after"))
	if !ok {fail(w,422,"invalid cluster selector");return restartknowledge.ClusterDetail{},false}
	a.s.mu.Lock()
	out:=makeFleetClusterDetail(a.s.s,sel,time.Now().UTC())
	a.s.mu.Unlock()
	w.Header().Set("Cache-Control","no-store")
	return out,true
}

func (a *app) getFleetClusterDetail(w http.ResponseWriter,r *http.Request) {
	if out,ok:=a.readFleetClusterDetail(w,r);ok{jsonOut(w,200,out)}
}

var fleetClusterDetailTemplate=template.Must(template.New("fleet-cluster-detail").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Fleet cluster detail</title><style>body{font:16px system-ui;max-width:1100px;margin:2rem auto;padding:1rem;color:#172337}table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.5rem;border-bottom:1px solid #ddd}p{line-height:1.5}.scroll{overflow:auto}</style><nav><a href="/lab/fleet-proactive-report">Fleet proactive review</a> · <a href="/lab/fleet-cluster/{{.Source}}/{{.Code}}{{if .After}}?after={{.After}}{{end}}">JSON</a></nav><h1>Fleet diagnostic cluster detail</h1><p><a href="/lab/fleet-workspace-report/{{.Source}}/{{.Code}}">Investigation workspace</a></p><p>{{.Source}} · Numeric stop code (decimal) {{.Code}} · {{.Status}}</p><p>{{.Limitation}}</p>{{if or (eq .Status "review_available") (eq .Status "page_empty")}}<p>Same-source eligible devices {{.Eligible}} · Matching devices {{.Total}} · Displayed {{len .Members}}</p><div class="scroll"><table><tr><th>Endpoint and review links</th><th>Matching boot observations</th><th>Current eligible configuration</th><th>Historical restart review context</th></tr>{{range .Members}}<tr><td>{{.Device}}<p><a href="/lab/unified-diagnostics-report/{{.Device}}">Diagnostics</a> · <a href="/lab/endpoint-knowledge-report/{{.Device}}">Knowledge</a> · <a href="/lab/maintenance-report/{{.Device}}">Maintenance</a></p></td><td>{{.Observations}}</td><td>Inventory {{.Inventory}} · Software {{.Software}} · Driver coverage {{.Drivers}}</td><td>History {{.History}} · Reviewed finding {{.ReviewedFinding}} · Persistent {{.PersistentFinding}} · Reported gap {{.GapFinding}}</td></tr>{{else}}<tr><td colspan="4">No members on this page.</td></tr>{{end}}</table></div>{{else}}<p>No eligible repeated cluster membership available; not proof of health.</p>{{end}}<p><a href="/lab/fleet-cluster-report/{{.Source}}/{{.Code}}">First page</a>{{if .Next}} · <a href="/lab/fleet-cluster-report/{{.Source}}/{{.Code}}?after={{.Next}}">Next page</a>{{end}}</p></html>`))

func (a *app) fleetClusterDetailPage(w http.ResponseWriter,r *http.Request) {
	if out,ok:=a.readFleetClusterDetail(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = fleetClusterDetailTemplate.Execute(w,out)}
}
