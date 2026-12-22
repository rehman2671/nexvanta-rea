package main

import (
 "eop.local/s1lab/internal/selfhealth"
 "context"
 "html/template"
 "log"
 "net/http"
 "time"
 "eop.local/s1lab/internal/backloghealth"
 "eop.local/s1lab/internal/channelhealth"
)
func measureBacklog(q []Notification,now time.Time)(backloghealth.Sample,error){
 if len(q)>backloghealth.Capacity{return backloghealth.Measure(make([]backloghealth.Item,backloghealth.Capacity+1),now)}
 items:=make([]backloghealth.Item,0,len(q))
 for _,n:=range q{items=append(items,backloghealth.Item{ID:n.ID,Incident:n.IncidentID,Status:n.Status,Severity:n.Severity,Created:n.CreatedAt,Next:n.NextAttempt})}
 return backloghealth.Measure(items,now)
}
func sampleBacklog(s *store)error{
 s.mu.Lock();defer s.mu.Unlock()
 current,err:=measureBacklog(s.s.Notifications,time.Now().UTC());if err!=nil{return err}
 h,changed,err:=backloghealth.Record(s.s.NotificationBacklog,current);if err!=nil||!changed{return err}
 next:=clone(s.s);next.NotificationBacklog=h
 return s.save(next)
}
func runBacklogWorker(ctx context.Context,s *store){
 defer s.health.Stop(selfhealth.Backlog)
 for {
  if ctx.Err()!=nil{return}
  s.observeCycle(selfhealth.Backlog,func()selfhealth.Outcome{if err:=sampleBacklog(s);err!=nil{log.Print("notification backlog sample unavailable");return selfhealth.Failed};return selfhealth.OK})
  timer:=time.NewTimer(backloghealth.Interval)
  select{case <-ctx.Done():timer.Stop();return;case <-timer.C:}
 }
}
type BacklogReport struct{
 backloghealth.Report
 Channel channelhealth.Report `json:"channel"`
 RecoveryStatus string `json:"recovery_status"`
 ReceiverEpoch uint64 `json:"receiver_epoch"`
 AcceptedRecoveries int `json:"accepted_recoveries"`
 ReachableRejections int `json:"reachable_rejections"`
 ActiveEpisodes int `json:"active_episodes"`
 Limitation string `json:"limitation"`
}
func(a *app)readBacklog(w http.ResponseWriter,r *http.Request)(BacklogReport,bool){
 if !a.admin(w,r){return BacklogReport{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 now:=time.Now().UTC()
 current,err:=measureBacklog(a.s.s.Notifications,now);if err!=nil{fail(w,503,"backlog observation unavailable");return BacklogReport{},false}
 h:=channelhealth.BuildHistory(a.s.s.DeliveryChannelHistory,now)
 v:=BacklogReport{Report:backloghealth.Build(a.s.s.NotificationBacklog,current),Channel:buildDeliveryChannelHealth(a.s.s.DeliveryChannel,a.s.s.Notifications,now),RecoveryStatus:h.Status,ReceiverEpoch:h.Epoch,Limitation:"Ready means queue eligible, not guaranteed dispatch. Samples are bounded and not reconstructed. Recovery counts cover retained episodes for the latest observed receiver epoch, not an uptime SLA or operator acknowledgment. Review thresholds are provisional; no automatic remediation or notification dispatch."}
 if h.Status=="review_summary"{for _,e:=range h.Episodes{if e.Epoch!=h.Epoch{continue};switch e.EndReason{case "accepted":v.AcceptedRecoveries++;case "receiver_rejected":v.ReachableRejections++;case "":v.ActiveEpisodes++}}}
 return v,true
}
func(a *app)getBacklog(w http.ResponseWriter,r *http.Request){if v,ok:=a.readBacklog(w,r);ok{jsonOut(w,200,v)}}
var backlogTemplate=template.Must(template.New("backlog").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Notification backlog intelligence</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337}main{max-width:1000px;margin:auto;padding:24px}section{background:white;padding:18px;margin:16px 0;border-radius:8px;border:1px solid #dae1e9}table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.5rem;border-bottom:1px solid #ddd}.scroll{overflow:auto}a{color:#195c9c}</style><main><nav><a href="/lab/alert-center-report">Alert Center</a> · <a href="/lab/delivery-channel-health-report">Channel health</a> · <a href="/lab/notification-backlog">JSON</a></nav><h1>Notification backlog intelligence</h1><p>{{.Status}} · {{.Current.At}}</p><section><h2>Queue pressure</h2><p>Pending {{.Current.Pending}} · Ready {{.Current.Ready}} · Waiting {{.Current.Waiting}} · Blocked {{.Current.Blocked}} · Failed {{.Current.Failed}}</p><p>Oldest pending seconds {{.Current.OldestSeconds}} · High priority delayed {{.Current.HighDelayed}} · Delayed {{.Current.Delayed}}</p><p>Trend: {{.Trend}}</p>{{range .Findings}}<p><strong>{{.Code}} — {{.Priority}}</strong><br>{{.Recommendation}}</p>{{else}}<p>No qualifying review finding in available observations.</p>{{end}}</section><section><h2>Receiver recovery</h2><p>{{.Channel.Status}} · {{.RecoveryStatus}} · Epoch {{.ReceiverEpoch}}</p><p>Accepted recoveries {{.AcceptedRecoveries}} · Reachable rejections {{.ReachableRejections}} · Active episodes {{.ActiveEpisodes}}</p></section><section><h2>Retained samples</h2><div class="scroll"><table><tr><th>Time (UTC)</th><th>Pending</th><th>Ready</th><th>Blocked</th><th>Failed</th></tr>{{range .Samples}}<tr><td>{{.At}}</td><td>{{.Pending}}</td><td>{{.Ready}}</td><td>{{.Blocked}}</td><td>{{.Failed}}</td></tr>{{end}}</table></div></section><p>{{.Limitation}}</p></main></html>`))
func(a *app)backlogPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readBacklog(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = backlogTemplate.Execute(w,v)}}
