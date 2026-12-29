package managementqueue

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "net/http"
 "net/url"
 "time"
)

const IncidentsPath="/v2/management/incidents"
const HistoryPath="/v2/management/maintenance-history"
const RestartReviewPath="/v2/management/restart-review"

type investigationRequest struct {
 path,device,kind string
 cursor *IncidentCursor
 issue IncidentCursor
}

func parseInvestigation(path,raw string)(investigationRequest,error){
 v:=investigationRequest{path:path}
 if len(raw)>512{return v,errors.New("invalid query")}
 q,e:=url.ParseQuery(raw);if e!=nil{return v,errors.New("invalid query")}
 allowed:=map[string]bool{"device":true,"kind":true}
 switch path{
 case IncidentsPath:allowed["after_source"]=true;allowed["after_issue"]=true
 case HistoryPath,RestartReviewPath:allowed["source"]=true;allowed["issue"]=true
 default:return v,errors.New("invalid path")
 }
 for k,values:=range q{if !allowed[k]||len(values)!=1||values[0]==""{return v,errors.New("invalid query")}}
 v.device,v.kind=q.Get("device"),q.Get("kind")
 if !devicePattern.MatchString(v.device)||incidentSQL(v.kind)==""{return v,errors.New("invalid scope")}
 if path==IncidentsPath{
  if q.Has("after_source")||q.Has("after_issue"){
   c:=IncidentCursor{Source:q.Get("after_source"),Issue:q.Get("after_issue")}
   if v.kind!="security"||!validIncidentKey(v.kind,c){return v,errors.New("invalid cursor")}
   v.cursor=&c
  }
 }else{
  v.issue=IncidentCursor{Source:q.Get("source"),Issue:q.Get("issue")}
  if !validIncidentKey(v.kind,v.issue){return v,errors.New("invalid issue")}
  if path==RestartReviewPath&&(v.kind!="reliability"||v.issue.Issue!="EW-RESTART"){return v,errors.New("invalid restart scope")}
 }
 return v,nil
}

// NewInvestigationHandler exposes three fixed GET-only routes. The resolver
// must authenticate the request and bind its DB pool to the same principal.
// No real authentication, listener or deployment is provided here.
func NewInvestigationHandler(resolve SessionResolver)(http.Handler,error){
 if resolve==nil{return nil,errors.New("authenticated session resolver required")}
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store")
  w.Header().Set("Content-Type","application/json")
  w.Header().Set("X-Content-Type-Options","nosniff")
  fail:=func(status int,code string){w.WriteHeader(status);_ = json.NewEncoder(w).Encode(struct{Error string `json:"error"`}{code})}
  if (r.URL.Path!=IncidentsPath&&r.URL.Path!=HistoryPath&&r.URL.Path!=RestartReviewPath)||r.URL.RawPath!=""{fail(404,"not_found");return}
  if r.Method!=http.MethodGet{w.Header().Set("Allow","GET");fail(405,"method_not_allowed");return}
  if r.ContentLength!=0||len(r.TransferEncoding)!=0{fail(400,"invalid_request");return}
  v,e:=parseInvestigation(r.URL.Path,r.URL.RawQuery)
  if e!=nil{fail(400,"invalid_query");return}
  ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
  db,release,e:=resolve(ctx,r.WithContext(ctx));if release!=nil{defer release()}
  if e!=nil{fail(401,"session_required");return}
  if db==nil||release==nil{fail(503,"investigation_unavailable");return}
  var result any
  switch v.path{
  case IncidentsPath:result,e=ReadIncidents(ctx,db,v.device,v.kind,v.cursor)
  case HistoryPath:result,e=ReadHistory(ctx,db,v.device,v.kind,v.issue)
  case RestartReviewPath:result,e=ReadRestartReview(ctx,db,v.device,v.issue.Source)
  }
  // Deliberately same public error for missing/foreign scope, denied
  // database binding, timeouts and backend errors; no SQL text.
  if e!=nil{fail(503,"investigation_unavailable");return}
  b,e:=json.Marshal(result);if e!=nil{fail(503,"investigation_unavailable");return}
  w.WriteHeader(200);_,_=w.Write(b)
 }),nil
}

// Keep the required resolver signature explicit at compile time.
var _ SessionResolver = func(context.Context,*http.Request)(*sql.DB,func(),error){return nil,nil,errors.New("no session")}
