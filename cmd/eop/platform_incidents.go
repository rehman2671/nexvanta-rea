package main

import (
 "context"
 "html/template"
 "log"
 "net/http"
 "time"

 "eop.local/s1lab/internal/selfhealth"
)
func scanPlatformIncidents(s *store)error{
 s.mu.Lock();defer s.mu.Unlock()
 if s.healthEpoch==""{s.healthEpoch=uuid()}
 now:=time.Now().UTC()
 s.incidentScanAt=now
 s.incidentScanStatus="scan_failed"
 next,changed,err:=selfhealth.Evaluate(s.s.PlatformIncidents,s.health.Report(now),s.healthEpoch)
 if err!=nil{return err}
 if changed{
  state:=clone(s.s);state.PlatformIncidents=next
  // A bookkeeping write must not manufacture successful business persistence
  // observations or a false recovery of a persistence incident.
  if err=s.saveRaw(state);err!=nil{return err}
 }
 s.incidentScanStatus="completed"
 return nil
}
func runPlatformIncidentWorker(ctx context.Context,s *store){
 ticker:=time.NewTicker(selfhealth.IncidentInterval);defer ticker.Stop()
 for ctx.Err()==nil{
  if err:=scanPlatformIncidents(s);err!=nil{log.Print("platform incident scan failed")}
  if err:=scanPlatformPreventive(s);err!=nil{log.Print("platform preventive scan failed")}
  if err:=scanWorkerRecovery(s);err!=nil{log.Print("worker recovery audit update failed")}
  if err:=scanCaseEscalations(s);err!=nil{log.Print("case escalation scan failed")}
  if err:=scanProblemObjectives(s);err!=nil{log.Print("corrective objective scan failed")}
  if err:=scanEvidenceCampaigns(s);err!=nil{log.Print("evidence campaign scan failed")}
  select{case <-ctx.Done():return;case <-ticker.C:}
 }
}
type PlatformIncidentReport struct {
 Health selfhealth.Report `json:"health"`
 Incidents selfhealth.Ledger `json:"incidents"`
 Correlation selfhealth.CorrelationReport `json:"correlation"`
 ScanStatus string `json:"scan_status"`
 LastScanAt *time.Time `json:"last_scan_at,omitempty"`
 Limitation string `json:"limitation"`
}
func(a *app)readPlatformIncidents(w http.ResponseWriter,r *http.Request)(PlatformIncidentReport,bool){
 if !a.admin(w,r){return PlatformIncidentReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 now:=time.Now().UTC()
 v:=PlatformIncidentReport{Health:a.s.health.Report(now),Incidents:a.s.s.PlatformIncidents,ScanStatus:a.s.incidentScanStatus,Limitation:"One open incident per component. Co-occurring incidents are review context, not proven shared cause. Recovery requires two fresh successful work completions; idle notification cycles prove worker progress only. Scan bookkeeping writes are excluded from ordinary persistence metrics. A failed save may leave incidents unrecorded. No external watchdog, automatic remediation or notification dispatch."}
 if a.s.incidentScanAt.IsZero(){v.ScanStatus="not_observed"}else{stamp:=a.s.incidentScanAt;v.LastScanAt=&stamp;if now.Before(stamp){v.ScanStatus="clock_conflict"}else if now.Sub(stamp)>3*selfhealth.IncidentInterval{v.ScanStatus="stale"}}
 v.Correlation=selfhealth.Correlate(v.Incidents,v.Health,a.s.healthEpoch,v.ScanStatus)
 return v,true
}
func(a *app)getPlatformIncidents(w http.ResponseWriter,r *http.Request){if v,ok:=a.readPlatformIncidents(w,r);ok{jsonOut(w,200,v)}}
var platformIncidentTemplate=template.Must(template.New("platform-incidents").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Platform incident intelligence</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337}main{max-width:1100px;margin:auto;padding:24px}section{background:white;border:1px solid #dae1e9;border-radius:8px;padding:16px;margin:16px 0}td,th{padding:.6rem;border-bottom:1px solid #ddd;text-align:left}table{border-collapse:collapse;width:100%}a{color:#195c9c}.scroll{overflow:auto}</style><main><nav><a href="/lab/platform-health-report">Self-health</a> · <a href="/lab/platform-incidents">JSON</a> · <a href="/lab/platform-correlation">Correlation JSON</a> · <a href="/lab/platform-risk-report">Preventive risk</a></nav><h1>Platform incident intelligence</h1><p>Scan {{.ScanStatus}} · {{if .LastScanAt}}{{.LastScanAt}}{{else}}Not observed{{end}}</p><p>{{.Limitation}}</p><section><h2>Open incidents ({{len .Incidents.Active}})</h2>{{range .Incidents.Active}}<article><h3>{{.Component}} — {{.Rule}} (#{{.ID}})</h3><p>Opened {{.OpenedAt}}</p><p>{{.Hypothesis}}</p><p><strong>Next check:</strong> {{.NextCheck}}</p></article>{{else}}<p>No persisted open incidents; review scan freshness and current health before concluding operational health.</p>{{end}}</section><section><h2>Dependency correlation and investigation order</h2><p>{{.Correlation.Status}} · {{.Correlation.Limitation}}</p>{{range .Correlation.Links}}<p>Incident #{{.UpstreamID}} → #{{.DownstreamID}} · {{.Classification}} · detection gap {{.DetectionGapSeconds}} seconds</p>{{else}}<p>No qualifying current correlation links.</p>{{end}}<ol>{{range .Correlation.Queue}}<li>#{{.ID}} · {{.Component}} · {{.Classification}} · {{.CurrentStatus}}<p>{{.NextCheck}}</p></li>{{end}}</ol><h3>Known lab save dependencies</h3>{{range .Correlation.Dependencies}}<p>{{.Upstream}} → {{.Downstream}}: {{.Description}}</p>{{end}}</section><section><h2>Current component context</h2><div class="scroll"><table><tr><th>Component</th><th>Status</th><th>Failure streak</th><th>Blocked streak</th><th>Successful streak</th></tr>{{range .Health.Rows}}<tr><td>{{.Component}}</td><td>{{.Status}}</td><td>{{.FailureStreak}}</td><td>{{.BlockedStreak}}</td><td>{{.GoodStreak}}</td></tr>{{end}}</table></div></section><section><h2>Recovered incident history</h2><p>Evicted history records {{.Incidents.Evicted}}</p>{{range .Incidents.History}}<p>#{{.ID}} · {{.Component}} · {{.Rule}}<br>{{.OpenedAt}} → {{.RecoveredAt}}</p>{{else}}<p>No retained recovery history.</p>{{end}}</section></main></html>`))
func(a *app)platformIncidentPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readPlatformIncidents(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = platformIncidentTemplate.Execute(w,v)}}

func(a *app)getPlatformCorrelation(w http.ResponseWriter,r *http.Request){if v,ok:=a.readPlatformIncidents(w,r);ok{jsonOut(w,200,v.Correlation)}}
