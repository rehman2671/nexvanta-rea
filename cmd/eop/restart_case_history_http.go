package main

import (
 "html/template"
 "net/http"
 "time"
)

func (a *app) readRestartCaseHistory(w http.ResponseWriter,r *http.Request)(RestartCaseHistory,bool){
 if !a.admin(w,r){return RestartCaseHistory{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 id:=r.PathValue("id");d,ok:=a.s.s.Devices[id]
 if !ok||d.ID!=id||!uuidRE.MatchString(id){fail(w,404,"device not found");return RestartCaseHistory{},false}
 return makeRestartCaseHistory(d,time.Now().UTC()),true
}
func (a *app) getRestartCaseHistory(w http.ResponseWriter,r *http.Request){
 if out,ok:=a.readRestartCaseHistory(w,r);ok{jsonOut(w,200,out)}
}
var restartCaseHistoryTemplate=template.Must(template.New("restart-case-history").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>Restart case history</title><h1>Restart case history</h1><p><a href="/lab/unified-diagnostics-report/{{.DeviceID}}">Current diagnostics</a> · <a href="/lab/restart-case-history/{{.DeviceID}}">JSON</a></p><p>{{.DeviceID}} · {{.AsOf}} · {{.Status}}</p><p>{{.Limitation}}</p><p>Rejected closed cases: {{.Rejected}}</p>{{range .Cases}}<article><h2>{{.IncidentID}}</h2><p>{{.Source}} · Opened {{.OpenedAt}} · Closed unverified {{.ClosedAt}}</p><p>Opening evidence {{.EvidenceAt}} · Record IDs {{.OpeningRecords}} · Numeric bugcheck codes {{.Codes}}</p><p>Last reported action revision {{.ActionRevision}} · {{.ActionAt}} · Verified resolution: {{.Verified}}</p><p>Post-action evidence: {{.Resolution.Status}}{{with .Resolution.LastReceived}} · Last received {{.}}{{end}}{{if .Resolution.RecurrenceRecord}} · Recurrence record {{.Resolution.RecurrenceRecord}} · {{.Resolution.SignatureRelation}}{{if .Resolution.RecurrenceCode}} · Reported bugcheck {{.Resolution.RecurrenceCode}}{{end}}{{end}}{{if .Resolution.Samples}} · Retained sample count {{.Resolution.Samples}}{{end}}. Not a verified fix.</p></article>{{else}}<p>No eligible retained closed restart case.</p>{{end}}</html>`))
func (a *app) restartCaseHistoryPage(w http.ResponseWriter,r *http.Request){
 if out,ok:=a.readRestartCaseHistory(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = restartCaseHistoryTemplate.Execute(w,out)}
}
