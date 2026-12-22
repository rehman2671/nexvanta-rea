package main

import (
 "context"
 "html/template"
 "log"
 "net/http"
 "time"

 "eop.local/s1lab/internal/selfhealth"
)

func (s *store) observeCycle(c selfhealth.Component,work func()selfhealth.Outcome) {
 start:=time.Now()
 s.health.Begin(c,start)
 outcome:=selfhealth.Failed
 defer func(){s.health.Finish(c,outcome,start,time.Now())}()
 outcome=work()
}
func runObservedNotificationWorker(ctx context.Context,s *store,c *http.Client,target string){
 defer s.health.Stop(selfhealth.Notification)
 for ctx.Err()==nil{
  failed:=false
  s.observeCycle(selfhealth.Notification,func()selfhealth.Outcome{
   worked,err:=deliverOne(ctx,s,c,target,time.Now().UTC())
   if err!=nil{failed=true;return selfhealth.Failed}
   if !worked{return selfhealth.Idle}
   return selfhealth.OK
  })
  if failed{log.Print("notification worker stopped: delivery cycle failed");return}
  timer:=time.NewTimer(time.Second)
  select{case <-ctx.Done():timer.Stop();return;case <-timer.C:}
 }
}
type ingestionResponse struct{http.ResponseWriter;status int}
func(w *ingestionResponse)WriteHeader(code int){if code>=200&&w.status==0{w.status=code};w.ResponseWriter.WriteHeader(code)}
func(w *ingestionResponse)Write(b []byte)(int,error){if w.status==0{w.status=200};return w.ResponseWriter.Write(b)}
func isIngestion(r *http.Request)bool{
 if r.Method!=http.MethodPost{return false}
 switch r.URL.Path{
 case "/agent/v1/enroll","/agent/v1/heartbeat","/lab/agent/reliability","/lab/agent/application","/lab/agent/performance","/lab/agent/thermal-health","/lab/agent/storage-health","/lab/agent/inventory","/lab/agent/drivers","/lab/agent/software":return true
 }
 return false
}
func(a *app)serveObservedIngestion(m http.Handler,w http.ResponseWriter,r *http.Request){
 if !isIngestion(r){m.ServeHTTP(w,r);return}
 a.s.observeCycle(selfhealth.Ingestion,func()selfhealth.Outcome{
  capture:=&ingestionResponse{ResponseWriter:w}
  m.ServeHTTP(capture,r)
  switch{case capture.status>=500:return selfhealth.Failed;case capture.status>=400:return selfhealth.Rejected;default:return selfhealth.OK}
 })
}
func(a *app)getPlatformHealth(w http.ResponseWriter,r *http.Request){if a.admin(w,r){jsonOut(w,200,a.s.health.Report(time.Now()))}}
var selfHealthTemplate=template.Must(template.New("platform-health").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Platform self-health</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337}main{max-width:1100px;margin:auto;padding:24px}section{background:white;padding:16px;border:1px solid #dae1e9;border-radius:8px;overflow:auto}table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.6rem;border-bottom:1px solid #ddd}a{color:#195c9c}</style><main><nav><a href="/">Dashboard</a> · <a href="/lab/notification-backlog-report">Backlog</a> · <a href="/lab/platform-health">JSON</a> · <a href="/lab/platform-incidents-report">Platform incidents</a> · <a href="/lab/platform-risk-report">Preventive risk</a> · <a href="/lab/platform-command-report">Command center</a></nav><h1>Platform self-health</h1><p>{{.AsOf}} · Current process observations</p><section><table><tr><th>Component</th><th>Status</th><th>Last outcome / completion</th><th>Active / completed</th><th>Failed / blocked / rejected</th><th>Last / max duration (ms)</th></tr>{{range .Rows}}<tr><td>{{.Component}}</td><td>{{.Status}}</td><td>{{.LastOutcome}}<br>{{if .LastFinished}}{{.LastFinished}}{{else}}Not observed{{end}}</td><td>{{.Active}} / {{.Completed}}</td><td>{{.Failures}} / {{.Blocked}} / {{.Rejected}}</td><td>{{.LastDurationMS}} / {{.MaxDurationMS}}</td></tr>{{end}}</table></section><p>{{.Limitation}}</p><p>Review stale or stopped workers, repeated failures, and blocked cycles. A completed notification cycle does not establish receiver acceptance; review channel health separately.</p></main></html>`))
func(a *app)platformHealthPage(w http.ResponseWriter,r *http.Request){if !a.admin(w,r){return};w.Header().Set("Content-Type","text/html; charset=utf-8");_ = selfHealthTemplate.Execute(w,a.s.health.Report(time.Now()))}
