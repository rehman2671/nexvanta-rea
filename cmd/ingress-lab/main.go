// Separate disposable loopback ingress. Never expose this lab on a public interface.
package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"errors"
	"flag"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"eop.local/s1lab/internal/ops"
	"time"

	"eop.local/s1lab/internal/ingestion"
	"eop.local/s1lab/internal/storage"
	_ "github.com/lib/pq"
)

func labDSN(raw string) bool {
	u,e:=url.Parse(raw)
	if e!=nil || u.Scheme!="postgres" || u.Hostname()!="127.0.0.1" || u.User==nil || u.Fragment!="" || u.Path!="/nexvanta_test" {return false}
	port,e:=strconv.Atoi(u.Port());if e!=nil || port<1024 || port>65535 {return false}
	q,e:=url.ParseQuery(u.RawQuery)
	return e==nil && len(q)==2 && len(q["sslmode"])==1 && q.Get("sslmode")=="disable" && len(q["connect_timeout"])==1 && q.Get("connect_timeout")=="3"
}

func run() error {
	cert:=flag.String("cert","","lab TLS server certificate")
	key:=flag.String("key","","lab TLS server key")
	ca:=flag.String("client-ca","","lab client CA PEM")
	flag.Parse()
	raw:=os.Getenv("NEXVANTA_LAB_DB_DSN")
	if !labDSN(raw) || *cert=="" || *key=="" || *ca=="" || flag.NArg()!=0 {return errors.New("invalid disposable lab configuration")}
	roots:=x509.NewCertPool()
	pem,e:=os.ReadFile(*ca)
	if e!=nil || !roots.AppendCertsFromPEM(pem) {return errors.New("invalid lab client CA")}
	db,e:=sql.Open("postgres",raw)
	if e!=nil {return errors.New("database configuration unavailable")}
	defer db.Close()
	db.SetMaxOpenConns(ingestion.MaxConcurrent)
	db.SetMaxIdleConns(ingestion.MaxConcurrent)
	db.SetConnMaxLifetime(15*time.Minute)
	ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second)
	e=db.PingContext(ctx);cancel()
	if e!=nil {return errors.New("database unavailable")}
	var version int
	ctx,cancel=context.WithTimeout(context.Background(),3*time.Second)
	e=db.QueryRowContext(ctx,"SELECT max(version) FROM nexvanta.schema_version").Scan(&version);cancel()
	if e!=nil || version!=19 {return errors.New("expected schema version 19")}
	ctx,cancel=context.WithTimeout(context.Background(),3*time.Second)
	e=storage.RequireServiceRole(ctx,db,"nexvanta_ingest");cancel()
	if e!=nil{return e}
	counters:=&ops.Counters{}
	var opsDone <-chan error
	if token:=os.Getenv("NEXVANTA_LAB_OPS_TOKEN");token!="" {
		h,e:=ops.New(token,"ingress",counters,db,func(context.Context)(*ops.Queue,error){return nil,nil});if e!=nil{return e}
		osrv,done,e:=ops.Start("8445",h);if e!=nil{return e};defer osrv.Close();opsDone=done
	}
	s:=&http.Server{Addr:"127.0.0.1:8444",Handler:counters.Wrap(ingestion.New(storage.PostgresInbox{DB:db})),TLSConfig:&tls.Config{MinVersion:tls.VersionTLS13,ClientAuth:tls.RequireAndVerifyClientCert,ClientCAs:roots},ReadHeaderTimeout:3*time.Second,ReadTimeout:8*time.Second,WriteTimeout:12*time.Second,IdleTimeout:15*time.Second,MaxHeaderBytes:8192}
	ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
	done:=make(chan error,1)
	go func(){done<-s.ListenAndServeTLS(*cert,*key)}()
	defer s.Close()
	select {
	case <-opsDone:
		return errors.New("operations listener stopped")
	case e=<-done:
		if e!=nil && e!=http.ErrServerClosed {return errors.New("lab TLS listener unavailable")}
	case <-ctx.Done():
		c,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
		if s.Shutdown(c)!=nil {_=s.Close();return errors.New("shutdown deadline")}
		<-done
	}
	return nil
}
func main(){if e:=run();e!=nil {log.Fatal(e)}}
