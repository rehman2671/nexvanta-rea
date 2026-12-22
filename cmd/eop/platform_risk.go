package main

import (
 "html/template"
 "net/http"
 "time"
)

func(a *app)getPlatformRisk(w http.ResponseWriter,r *http.Request){if a.admin(w,r){jsonOut(w,200,a.s.health.Risk(time.Now()))}}
var platformRiskTemplate=template.Must(template.New("platform-risk").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Platform preventive risk</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337}main{max-width:1100px;margin:auto;padding:24px}section{background:white;padding:16px;border:1px solid #dae1e9;border-radius:8px;overflow:auto}table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.6rem;border-bottom:1px solid #ddd;vertical-align:top}a{color:#195c9c}</style><main><nav><a href="/lab/platform-health-report">Self-health</a> · <a href="/lab/platform-incidents-report">Incidents</a> · <a href="/lab/platform-risk">JSON</a> · <a href="/lab/platform-preventive-report">Preventive maintenance</a></nav><h1>Platform preventive risk</h1><p>Completed observation windows ending {{.WindowEnd}} UTC</p><p>{{.Limitation}}</p><section><table><tr><th>Component</th><th>Baseline work / failures / mean ms</th><th>Recent work / failures / mean ms</th><th>Risk observations</th><th>Recommended check</th></tr>{{range .Rows}}<tr><td>{{.Component}}</td><td>{{.Baseline.Work}} / {{.Baseline.Failed}} / {{if .Baseline.MeanMS}}{{printf "%.1f" .Baseline.MeanMS}}{{else}}Unknown{{end}}</td><td>{{.Recent.Work}} / {{.Recent.Failed}} / {{if .Recent.MeanMS}}{{printf "%.1f" .Recent.MeanMS}}{{else}}Unknown{{end}}</td><td>{{.FailureStatus}}<br>{{.LatencyStatus}}</td><td>{{.NextCheck}}</td></tr>{{end}}</table></section><p>Review emerging risk together with current component status. No automatic incident closure, remediation or notification dispatch.</p></main></html>`))
func(a *app)platformRiskPage(w http.ResponseWriter,r *http.Request){if !a.admin(w,r){return};w.Header().Set("Content-Type","text/html; charset=utf-8");_ = platformRiskTemplate.Execute(w,a.s.health.Risk(time.Now()))}
