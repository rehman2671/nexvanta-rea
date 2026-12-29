package main

import (
	"html/template"
	"net/http"
	"time"

	"eop.local/s1lab/internal/restartknowledge"
)

type FleetWorkspaceReport struct {
	Source string `json:"source_class"`
	Code uint32 `json:"code"`
	Status string `json:"status"`
	ClusterStatus string `json:"cluster_status"`
	CurrentMembers int `json:"current_matching_members"`
	Workspace *restartknowledge.ClusterWorkspace `json:"workspace,omitempty"`
	Limitation string `json:"limitation"`
}

// Validate every retained record and reject duplicate source/code keys.
func workspaceIndex(s State, sel restartknowledge.ClusterSelector, now time.Time) (int,bool) {
	if len(s.ClusterWorkspaces)>restartknowledge.WorkspaceLimit{return -1,false}
	type key struct{source string;code uint32}
	seen:=map[key]bool{}
	index:=-1
	for i,w:=range s.ClusterWorkspaces{
		k:=key{w.Source,w.Code}
		if seen[k]||!restartknowledge.ValidWorkspace(w,now){return -1,false}
		seen[k]=true
		if w.Source==sel.Source&&w.Code==sel.Code{index=i}
	}
	return index,true
}

func workspaceReport(s State,sel restartknowledge.ClusterSelector,now time.Time)FleetWorkspaceReport{
	out:=FleetWorkspaceReport{Source:sel.Source,Code:sel.Code,Status:"history_invalid",Limitation:"Lab administrator reported reviews only, not evidence of inspection, executed maintenance or verified repair. History may include former members. Current membership is recomputed. No automatic remediation or closure."}
	i,ok:=workspaceIndex(s,sel,now)
	if !ok{return out}
	d:=makeFleetClusterDetail(s,sel,now)
	out.ClusterStatus=d.Status
	out.CurrentMembers=d.Total
	out.Status="not_opened"
	if i>=0{
		w:=s.ClusterWorkspaces[i]
		w.Reviews=append([]restartknowledge.WorkspaceReview{},w.Reviews...)
		out.Workspace=&w
		out.Status="retained_history"
	}
	return out
}

func applyFleetWorkspace(s State,sel restartknowledge.ClusterSelector,in restartknowledge.WorkspaceRequest,now time.Time)(State,*restartknowledge.ClusterWorkspace,int){
	i,ok:=workspaceIndex(s,sel,now)
	if !ok||len(s.Devices)>restartknowledge.PeerSignatureLimit{return s,nil,409}
	rows,_:=fleetClusterInputs(s,now)
	d:=restartknowledge.SelectClusterDetail(sel,rows)
	present:=d.Status=="review_available"&&d.Total>=2
	member:=false
	if present&&in.Device!=""{
		for _,r:=range rows{
			if r.Device!=in.Device||r.Source!=sel.Source{continue}
			for _,c:=range r.Codes{if c==sel.Code{member=true;break}}
		}
	}
	var current *restartknowledge.ClusterWorkspace
	if i>=0{current=&s.ClusterWorkspaces[i]}else if len(s.ClusterWorkspaces)>=restartknowledge.WorkspaceLimit{return s,nil,409}
	w,code:=restartknowledge.ChangeWorkspace(current,sel.Source,sel.Code,in,present,member,now)
	if code!=200{return s,nil,code}
	next:=s
	next.ClusterWorkspaces=append([]restartknowledge.ClusterWorkspace{},s.ClusterWorkspaces...)
	if i>=0{next.ClusterWorkspaces[i]=*w}else{next.ClusterWorkspaces=append(next.ClusterWorkspaces,*w)}
	return next,w,200
}

func workspaceSelector(w http.ResponseWriter,r *http.Request)(restartknowledge.ClusterSelector,bool){
	sel,ok:=restartknowledge.ParseClusterSelector(r.PathValue("source"),r.PathValue("code"),"")
	if !ok||r.URL.RawQuery!=""{fail(w,422,"invalid workspace selector");return restartknowledge.ClusterSelector{},false}
	return sel,true
}

func (a *app) readFleetWorkspace(w http.ResponseWriter,r *http.Request)(FleetWorkspaceReport,bool){
	if !a.admin(w,r){return FleetWorkspaceReport{},false}
	sel,ok:=workspaceSelector(w,r);if !ok{return FleetWorkspaceReport{},false}
	a.s.mu.Lock()
	out:=workspaceReport(a.s.s,sel,time.Now().UTC())
	a.s.mu.Unlock()
	return out,true
}

func (a *app) getFleetWorkspace(w http.ResponseWriter,r *http.Request){
	if out,ok:=a.readFleetWorkspace(w,r);ok{jsonOut(w,200,out)}
}

func (a *app) changeFleetWorkspace(w http.ResponseWriter,r *http.Request){
	if !a.admin(w,r){return}
	if r.Header.Get("Origin")!=""||r.Header.Get("Sec-Fetch-Site")!=""{fail(w,403,"browser mutation not supported");return}
	sel,ok:=workspaceSelector(w,r);if !ok{return}
	var in restartknowledge.WorkspaceRequest
	if !decode(w,r,&in){return}
	a.s.mu.Lock();defer a.s.mu.Unlock()
	next,out,code:=applyFleetWorkspace(a.s.s,sel,in,time.Now().UTC())
	if code!=200{fail(w,code,"workspace request rejected");return}
	if a.s.save(next)!=nil{fail(w,503,"workspace persistence unavailable");return}
	jsonOut(w,200,out)
}

var fleetWorkspaceTemplate=template.Must(template.New("fleet-workspace").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Fleet investigation workspace</title><style>body{font:16px system-ui;max-width:1000px;margin:2rem auto;padding:1rem;color:#172337}table{border-collapse:collapse;width:100%}td,th{padding:.5rem;text-align:left;border-bottom:1px solid #ddd}</style><nav><a href="/lab/fleet-cluster-report/{{.Source}}/{{.Code}}">Cluster members</a> · <a href="/lab/fleet-workspace/{{.Source}}/{{.Code}}">JSON</a></nav><h1>Fleet investigation workspace</h1><p>{{.Source}} · Numeric stop code {{.Code}} · {{.Status}}</p><p>Current cluster {{.ClusterStatus}} · Current matching members {{.CurrentMembers}}</p><p>{{.Limitation}}</p>{{with .Workspace}}<p>Opened {{.OpenedAt}} · Revision {{.Revision}}</p><h2>Retained operator review history</h2><table><tr><th>Revision</th><th>Recorded at</th><th>Historical endpoint</th><th>Reported finding</th></tr>{{range .Reviews}}<tr><td>{{.Revision}}</td><td>{{.At}}</td><td>{{.Device}}</td><td>{{.Finding}}</td></tr>{{else}}<tr><td colspan="4">No review recorded.</td></tr>{{end}}</table>{{else}}<p>No valid retained workspace available.</p>{{end}}<p>Changes are accepted only through the authorized JSON API, with the expected revision and an eligible current cluster member for record_review.</p></html>`))

func (a *app) fleetWorkspacePage(w http.ResponseWriter,r *http.Request){
	if out,ok:=a.readFleetWorkspace(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = fleetWorkspaceTemplate.Execute(w,out)}
}
