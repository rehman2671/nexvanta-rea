package main

import (
	"html/template"
	"net/http"
	"time"

	"eop.local/s1lab/internal/channelhealth"
)

func buildDeliveryChannelHealth(state channelhealth.State, notifications []Notification, now time.Time) channelhealth.Report {
	pending, due := 0, 0
	var oldest *time.Time
	for _, n := range notifications {
		if n.Status != "pending" {
			continue
		}
		pending++
		if !n.NextAttempt.After(now) {
			due++
		}
		if !n.CreatedAt.IsZero() && (oldest == nil || n.CreatedAt.Before(*oldest)) {
			v := n.CreatedAt
			oldest = &v
		}
	}
	return channelhealth.BuildReport(state, pending, due, oldest, now)
}

func (a *app) readDeliveryChannelHealth(w http.ResponseWriter, r *http.Request) (channelhealth.Report, bool) {
	if !a.admin(w, r) {
		return channelhealth.Report{}, false
	}
	a.s.mu.Lock()
	state := a.s.s.DeliveryChannel
	notifications := append([]Notification(nil), a.s.s.Notifications...)
	now := time.Now().UTC()
	a.s.mu.Unlock()
	if len(notifications) > notificationLimit {
		fail(w, 503, "notification queue exceeds channel health scan limit")
		return channelhealth.Report{}, false
	}
	return buildDeliveryChannelHealth(state, notifications, now), true
}

func (a *app) getDeliveryChannelHealth(w http.ResponseWriter, r *http.Request) {
	if report, ok := a.readDeliveryChannelHealth(w, r); ok {
		jsonOut(w, 200, report)
	}
}

var deliveryChannelHealthTemplate = template.Must(template.New("delivery-channel-health").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Notification channel health</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337;margin:0}main{max-width:1000px;margin:auto;padding:24px}section{background:white;border:1px solid #dae1e9;border-radius:8px;padding:18px;margin:16px 0}dt{font-weight:650;margin-top:12px}dd{margin:3px 0 0;overflow-wrap:anywhere}a{color:#195c9c}</style><main><nav><a href="/lab/alert-center-report">Alert Center</a> · <a href="/lab/delivery-archive-report">Delivery archive</a> · <a href="/lab/delivery-channel-health">JSON</a> · <a href="/lab/delivery-channel-history">Recovery history JSON</a> · <a href="/lab/notification-backlog-report">Backlog intelligence</a></nav><h1>Notification channel health</h1><p>{{.AsOf}} · <strong>{{.Status}}</strong></p><section><h2>Circuit breaker</h2><dl><dt>State</dt><dd>{{.Circuit}}</dd><dt>Consecutive unavailable responses</dt><dd>{{.ConsecutiveFailures}}</dd><dt>Successful receiver acceptances in current streak</dt><dd>{{.ConsecutiveSuccesses}}</dd><dt>Open cycles</dt><dd>{{.OpenCount}}</dd>{{if .NextProbeAt}}<dt>Next permitted probe</dt><dd>{{.NextProbeAt}}</dd>{{end}}{{if .InFlightNotification}}<dt>Active attempt lease until</dt><dd>{{.InFlightUntil}}</dd>{{else if .LeaseExpired}}<dt>Previous attempt lease</dt><dd>Expired; the next worker may reclaim it.</dd>{{end}}<dt>Last attempt</dt><dd>{{if .LastAttemptAt}}{{.LastAttemptAt}}{{else}}Not observed{{end}}</dd><dt>Last receiver acceptance</dt><dd>{{if .LastAcceptedAt}}{{.LastAcceptedAt}}{{else}}Not observed{{end}}</dd><dt>Last reachable response</dt><dd>{{if .LastReachableAt}}{{.LastReachableAt}}{{else}}Not observed{{end}}</dd><dt>Last unavailable response</dt><dd>{{if .LastUnavailableAt}}{{.LastUnavailableAt}}{{else}}Not observed{{end}}</dd><dt>Last outcome</dt><dd>{{if .LastOutcome}}{{.LastOutcome}}{{else}}Not observed{{end}}</dd></dl></section><section><h2>Queue impact</h2><p>Pending notifications: {{.Pending}}</p><p>Due notifications: {{.Due}}</p><p>Oldest pending: {{if .OldestPendingAt}}{{.OldestPendingAt}}{{else}}None{{end}}</p><p>{{.Limitation}}</p></section></main></html>`))

func (a *app) deliveryChannelHealthPage(w http.ResponseWriter, r *http.Request) {
	if report, ok := a.readDeliveryChannelHealth(w, r); ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = deliveryChannelHealthTemplate.Execute(w, report)
	}
}

func (a *app) getDeliveryChannelHistory(w http.ResponseWriter, r *http.Request) {
 if !a.admin(w,r){return}
 a.s.mu.Lock()
 report:=channelhealth.BuildHistory(a.s.s.DeliveryChannelHistory,time.Now().UTC())
 a.s.mu.Unlock()
 jsonOut(w,200,report)
}
