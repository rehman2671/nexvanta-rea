package main

import (
 "html/template"
 "net/http"
 "strconv"
 "time"

 "eop.local/s1lab/internal/diagnosticsession"
)
type DiagnosticSessionOpen struct{Scope string `json:"scope"`}
type DiagnosticSessionItem struct{
 ID uint64 `json:"id"`
 Revision uint64 `json:"revision"`
 Scope string `json:"scope"`
 CreatedAt time.Time `json:"created_at"`
 UpdatedAt time.Time `json:"updated_at"`
 Closed bool `json:"closed"`
 Captures int `json:"retained_captures"`
 Notes int `json:"notes"`
}
type DiagnosticSessionList struct{
 AsOf time.Time `json:"as_of"`
 Evicted uint64 `json:"evicted"`
 Sessions []DiagnosticSessionItem `json:"sessions"`
 Limitation string `json:"limitation"`
}
type DiagnosticSessionDetail struct{
 Session diagnosticsession.Session `json:"session"`
 Comparison diagnosticsession.Comparison `json:"comparison"`
 Limitation string `json:"limitation"`
}
const sessionLimitation="Explicit local administrator captures only; no original question or provider plan retained. Notes are administrator-reported and stored in lab state: do not enter credentials, secrets or personal information. Bounded history may evict oldest captures and oldest closed sessions. Closing a session is not proof of repair or closure of any incident. No provider dispatch or automatic remediation."
func captureDiagnosticSession(s *store,scope string)(diagnosticsession.Capture,bool){
 q,ok:=diagnosticsession.Question(scope);if !ok{return diagnosticsession.Capture{},false}
 v,code:=makePlatformAssistant(s,DiagnosticAssistantRequest{Question:q},scope)
 if code!=200||v.ProviderPlan!=nil||v.ProviderStatus!="local_only"{return diagnosticsession.Capture{},false}
 c:=diagnosticsession.Capture{At:v.AsOf,Status:v.Status,Answer:v.Answer,Checks:v.NextChecks,Limitation:v.Limitation}
 for _,f:=range v.Facts{c.Facts=append(c.Facts,diagnosticsession.Fact{Reference:f.Reference,SourceClass:f.SourceClass,Statement:f.Statement})}
 return c,true
}
func(a *app)openDiagnosticSession(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 var in DiagnosticSessionOpen;if !decode(w,r,&in){return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 c,ok:=captureDiagnosticSession(a.s,in.Scope);if !ok{fail(w,422,"unsupported session scope");return}
 next,v,err:=diagnosticsession.Open(a.s.s.DiagnosticSessions,in.Scope,c)
 if err!=nil{fail(w,409,"session creation rejected");return}
 state:=clone(a.s.s);state.DiagnosticSessions=next
 if err=a.s.saveRaw(state);err!=nil{fail(w,503,"session persistence unavailable");return}
 jsonOut(w,201,v)
}
func sessionID(r *http.Request)(uint64,bool){
 id,err:=strconv.ParseUint(r.PathValue("id"),10,64);return id,err==nil&&id>0&&strconv.FormatUint(id,10)==r.PathValue("id")
}
func(a *app)changeDiagnosticSession(w http.ResponseWriter,r *http.Request){
 if !a.actionAdmin(w,r){return}
 id,ok:=sessionID(r);if !ok{fail(w,400,"invalid session id");return}
 var in diagnosticsession.Change;if !decode(w,r,&in){return}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 l:=a.s.s.DiagnosticSessions;now:=time.Now().UTC()
 if !diagnosticsession.Validate(l,now){fail(w,503,"session ledger unavailable");return}
 var target *diagnosticsession.Session
 for i:=range l.Sessions{if l.Sessions[i].ID==id{target=&l.Sessions[i];break}}
 if target==nil{fail(w,404,"session not found");return}
 if target.ClosedAt!=nil||target.Revision!=in.ExpectedRevision{fail(w,409,"stale or closed session");return}
 var capture *diagnosticsession.Capture
 if in.Action=="capture"{c,ok:=captureDiagnosticSession(a.s,target.Scope);if !ok{fail(w,503,"capture unavailable");return};capture=&c;now=c.At}
 next,v,err:=diagnosticsession.Apply(l,id,in,capture,now)
 if err!=nil{fail(w,409,"session transition rejected");return}
 state:=clone(a.s.s);state.DiagnosticSessions=next
 if err=a.s.saveRaw(state);err!=nil{fail(w,503,"session persistence unavailable");return}
 jsonOut(w,200,v)
}
func(a *app)readDiagnosticSessions(w http.ResponseWriter,r *http.Request)(DiagnosticSessionList,bool){
 if !a.admin(w,r){return DiagnosticSessionList{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 now:=time.Now().UTC();l:=a.s.s.DiagnosticSessions
 if !diagnosticsession.Validate(l,now){fail(w,503,"session ledger unavailable");return DiagnosticSessionList{},false}
 v:=DiagnosticSessionList{now,l.Evicted,[]DiagnosticSessionItem{},sessionLimitation}
 for i:=len(l.Sessions)-1;i>=0;i--{s:=l.Sessions[i];v.Sessions=append(v.Sessions,DiagnosticSessionItem{s.ID,s.Revision,s.Scope,s.CreatedAt,s.UpdatedAt,s.ClosedAt!=nil,len(s.Captures),len(s.Notes)})}
 return v,true
}
func(a *app)getDiagnosticSessions(w http.ResponseWriter,r *http.Request){if v,ok:=a.readDiagnosticSessions(w,r);ok{jsonOut(w,200,v)}}
func(a *app)readDiagnosticSession(w http.ResponseWriter,r *http.Request)(DiagnosticSessionDetail,bool){
 if !a.admin(w,r){return DiagnosticSessionDetail{},false}
 id,ok:=sessionID(r);if !ok{fail(w,400,"invalid session id");return DiagnosticSessionDetail{},false}
 a.s.mu.Lock();defer a.s.mu.Unlock()
 l:=a.s.s.DiagnosticSessions
 if !diagnosticsession.Validate(l,time.Now().UTC()){fail(w,503,"session ledger unavailable");return DiagnosticSessionDetail{},false}
 // Ledger transitions use copy-on-write for all changed slices.
 for _,s:=range l.Sessions{if s.ID==id{return DiagnosticSessionDetail{s,diagnosticsession.Compare(s),sessionLimitation},true}}
 fail(w,404,"session not found");return DiagnosticSessionDetail{},false
}
func(a *app)getDiagnosticSession(w http.ResponseWriter,r *http.Request){if v,ok:=a.readDiagnosticSession(w,r);ok{jsonOut(w,200,v)}}
var diagnosticSessionsTemplate=template.Must(template.New("sessions").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Diagnostic sessions</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337}main{max-width:1100px;margin:auto;padding:24px}section{background:white;padding:16px;margin:16px 0;border:1px solid #dae1e9}table{width:100%;border-collapse:collapse}td,th{padding:.6rem;text-align:left;border-bottom:1px solid #ddd}a{color:#195c9c}</style><main><nav><a href="/lab/diagnostic-assistant">Assistant</a> · <a href="/lab/platform-command-report">Command center</a> · <a href="/lab/diagnostic-sessions">JSON</a> · <a href="/lab/diagnostic-case-queue-report">Case review queue</a></nav><h1>Diagnostic investigation sessions</h1><p>{{.Limitation}}</p><p>{{.AsOf}} · Evicted closed sessions {{.Evicted}}</p><section><table><tr><th>Session</th><th>Scope / status</th><th>Retained captures / notes</th><th>Updated</th></tr>{{range .Sessions}}<tr><td><a href="/lab/diagnostic-session-report/{{.ID}}">#{{.ID}}</a> rev {{.Revision}}</td><td>{{.Scope}} · {{if .Closed}}closed{{else}}active{{end}}</td><td>{{.Captures}} / {{.Notes}}</td><td>{{.UpdatedAt}}</td></tr>{{else}}<tr><td colspan="4">No retained sessions.</td></tr>{{end}}</table></section></main></html>`))
var diagnosticSessionTemplate=template.Must(template.New("session").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Diagnostic session detail</title><style>body{font:16px system-ui;background:#f4f6fa;color:#172337}main{max-width:1100px;margin:auto;padding:24px}section,article{background:white;padding:16px;margin:16px 0;border:1px solid #dae1e9;overflow-wrap:anywhere}a{color:#195c9c}</style><main><nav><a href="/lab/diagnostic-sessions-report">Sessions</a> · <a href="/lab/diagnostic-sessions/{{.Session.ID}}">JSON</a>{{if .Session.Case}} · <a href="/lab/diagnostic-dossier-report/{{.Session.ID}}">Case dossier</a>{{end}}</nav><h1>Investigation #{{.Session.ID}}</h1><p>{{.Session.Scope}} · rev {{.Session.Revision}} · {{if .Session.ClosedAt}}closed{{else}}active{{end}}</p><p>{{.Limitation}}</p><section><h2>Latest two captures</h2><p>{{.Comparison.Status}} · Unchanged {{.Comparison.Unchanged}} · Added {{len .Comparison.Added}} · Removed {{len .Comparison.Removed}}</p><p>{{.Comparison.Limitation}}</p>{{range .Comparison.Added}}<p>Added · {{.SourceClass}} · {{.Statement}}</p>{{end}}{{range .Comparison.Removed}}<p>Removed · {{.SourceClass}} · {{.Statement}}</p>{{end}}</section><section><h2>Administrator notes</h2>{{range .Session.Notes}}<p>{{.At}} · {{.Text}}</p>{{else}}<p>No notes.</p>{{end}}</section><section><h2>Retained captures</h2><p>Evicted {{.Session.CaptureEvicted}}</p>{{range .Session.Captures}}<article><h3>{{.At}} · {{.Status}}</h3><p>{{.Answer}}</p>{{range .Facts}}<p>{{.SourceClass}} · {{.Statement}} · {{.Reference}}</p>{{end}}<h4>Next checks</h4>{{range .Checks}}<p>{{.}}</p>{{end}}<p>{{.Limitation}}</p></article>{{end}}</section></main></html>`))
func(a *app)diagnosticSessionsPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readDiagnosticSessions(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = diagnosticSessionsTemplate.Execute(w,v)}}
func(a *app)diagnosticSessionPage(w http.ResponseWriter,r *http.Request){if v,ok:=a.readDiagnosticSession(w,r);ok{w.Header().Set("Content-Type","text/html; charset=utf-8");_ = diagnosticSessionTemplate.Execute(w,v)}}
