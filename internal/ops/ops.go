// Package ops exposes fixed, low-cardinality lab diagnostics.
// The listener is private loopback and requires a separate operator token.
package ops

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"regexp"
	"sync/atomic"
	"time"
)

var tokenRE=regexp.MustCompile(`^[a-f0-9]{64}$`)
type Counters struct{
	Requests atomic.Uint64
	Accepted atomic.Uint64
	Duplicates atomic.Uint64
	Rejected atomic.Uint64
	Backpressure atomic.Uint64
	Other atomic.Uint64
	InFlight atomic.Int64
	Completed atomic.Uint64
	WorkerErrors atomic.Uint64
}
type response struct{http.ResponseWriter;code int}
func (r *response) WriteHeader(code int){if r.code==0{r.code=code;r.ResponseWriter.WriteHeader(code)}}
func (r *response) Write(b []byte)(int,error){if r.code==0{r.WriteHeader(200)};return r.ResponseWriter.Write(b)}
func (c *Counters) Wrap(next http.Handler)http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		c.Requests.Add(1);c.InFlight.Add(1);defer c.InFlight.Add(-1)
		v:=&response{ResponseWriter:w}
		next.ServeHTTP(v,r)
		switch v.code{case 201:c.Accepted.Add(1);case 200:c.Duplicates.Add(1);case 429,503:c.Backpressure.Add(1);default:if v.code>=400 && v.code<500{c.Rejected.Add(1)}else{c.Other.Add(1)}}
	})
}
type Queue struct{
	Pending int64 `json:"pending"`
	Leased int64 `json:"leased"`
	Processed int64 `json:"processed"`
	Quarantined int64 `json:"quarantined"`
	Exhausted int64 `json:"exhausted"`
	OldestSeconds float64 `json:"oldest_outstanding_seconds"`
}
type Probe func(context.Context)(*Queue,error)
type Handler struct{
	token,service string
	c *Counters
	db *sql.DB
	probe Probe
	slots chan struct{}
}
func New(token,service string,c *Counters,db *sql.DB,probe Probe)(*Handler,error){
	if !tokenRE.MatchString(token) || (service!="ingress" && service!="worker") || c==nil || db==nil || probe==nil{return nil,errors.New("invalid operations configuration")}
	return &Handler{token:token,service:service,c:c,db:db,probe:probe,slots:make(chan struct{},2)},nil
}
func SchemaProbe(db *sql.DB)error{
	ctx,cancel:=context.WithTimeout(context.Background(),2*time.Second);defer cancel()
	return checkSchema(ctx,db)
}
func checkSchema(ctx context.Context,db *sql.DB)error{
	var version int
	if e:=db.QueryRowContext(ctx,"SELECT max(version) FROM nexvanta.schema_version").Scan(&version);e!=nil || version!=19{return errors.New("schema unavailable")}
	return nil
}
func emit(w http.ResponseWriter,code int,v any){
	w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store")
	w.WriteHeader(code);_ = json.NewEncoder(w).Encode(v)
}
func (h *Handler) ServeHTTP(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Cache-Control","no-store")
	host,_,e:=net.SplitHostPort(r.RemoteAddr)
	if e!=nil || net.ParseIP(host)==nil || !net.ParseIP(host).IsLoopback(){emit(w,403,map[string]string{"status":"denied"});return}
	if r.Method!="GET" || r.URL.RawQuery!=""{emit(w,404,map[string]string{"status":"not_found"});return}
	a:=r.Header.Values("Authorization")
	if len(a)!=1 || subtle.ConstantTimeCompare([]byte(a[0]),[]byte("Bearer "+h.token))!=1{emit(w,401,map[string]string{"status":"denied"});return}
	switch r.URL.Path{
	case "/live":emit(w,200,map[string]string{"status":"live","service":h.service});return
	case "/ready","/metrics":
	default:emit(w,404,map[string]string{"status":"not_found"});return
	}
	select {case h.slots<-struct{}{}:defer func(){<-h.slots}();default:emit(w,503,map[string]string{"status":"probe_busy"});return}
	ctx,cancel:=context.WithTimeout(r.Context(),2*time.Second);defer cancel()
	if checkSchema(ctx,h.db)!=nil{emit(w,503,map[string]string{"status":"not_ready"});return}
	if r.URL.Path=="/ready"{emit(w,200,map[string]string{"status":"ready","service":h.service});return}
	q,e:=h.probe(ctx)
	if e!=nil{emit(w,503,map[string]string{"status":"metrics_unavailable"});return}
	p:=h.db.Stats()
	out:=map[string]any{"service":h.service,"as_of":time.Now().UTC(),"requests":h.c.Requests.Load(),"created_responses":h.c.Accepted.Load(),"duplicate_responses":h.c.Duplicates.Load(),"rejected_responses":h.c.Rejected.Load(),"backpressure_responses":h.c.Backpressure.Load(),"other_responses":h.c.Other.Load(),"in_flight":h.c.InFlight.Load(),"completed_worker_steps":h.c.Completed.Load(),"worker_step_errors":h.c.WorkerErrors.Load(),"pool_open":p.OpenConnections,"pool_in_use":p.InUse,"pool_wait_count":p.WaitCount,"pool_wait_ms":float64(p.WaitDuration)/float64(time.Millisecond)}
	if q!=nil{
		out["queue"]=q
		out["backlog_review"]=q.OldestSeconds>=60 && q.Pending+q.Leased>0
		out["retained_failure_review"]=q.Quarantined+q.Exhausted>0
	}
	emit(w,200,out)
}
// Start binds synchronously. Never publish outside the local host.
// Caller owns lifecycle; an unexpected serve error is surfaced on done.
func Start(port string,h *Handler)(*http.Server,<-chan error,error){
	if port!="8445" && port!="8446"{return nil,nil,errors.New("invalid lab operations port")}
	ln,e:=net.Listen("tcp","127.0.0.1:"+port);if e!=nil{return nil,nil,errors.New("operations listener unavailable")}
	s:=&http.Server{Handler:h,ReadHeaderTimeout:2*time.Second,ReadTimeout:3*time.Second,WriteTimeout:4*time.Second,IdleTimeout:5*time.Second,MaxHeaderBytes:4096}
	done:=make(chan error,1)
	go func(){done<-s.Serve(ln)}()
	return s,done,nil
}
