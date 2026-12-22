// Disposable loopback worker. No agent installation or external delivery.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"log"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"eop.local/s1lab/internal/ops"
	"time"

	"eop.local/s1lab/internal/worker"
	"eop.local/s1lab/internal/storage"
	_ "github.com/lib/pq"
)
func labDSN(raw string) bool {
	u,e:=url.Parse(raw)
	if e!=nil || u.Scheme!="postgres" || u.Hostname()!="127.0.0.1" || u.User==nil || u.Fragment!="" || u.Path!="/nexvanta_test"{return false}
	p,e:=strconv.Atoi(u.Port());if e!=nil || p<1024 || p>65535{return false}
	q,e:=url.ParseQuery(u.RawQuery)
	return e==nil && len(q)==2 && len(q["sslmode"])==1 && q.Get("sslmode")=="disable" && len(q["connect_timeout"])==1 && q.Get("connect_timeout")=="3"
}
func run()error{
	n:=flag.Int("workers",2,"lab concurrent workers (1–4)")
	stats:=flag.Bool("stats",false,"read aggregate queue counts and exit")
	flag.Parse()
	raw:=os.Getenv("NEXVANTA_LAB_DB_DSN")
	if !labDSN(raw) || *n<1 || *n>4 || flag.NArg()!=0{return errors.New("invalid lab configuration")}
	db,e:=sql.Open("postgres",raw);if e!=nil{return errors.New("database unavailable")}
	defer db.Close()
	db.SetMaxOpenConns(*n);db.SetMaxIdleConns(*n)
	ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second)
	var version int
	e=db.QueryRowContext(ctx,"SELECT max(version) FROM nexvanta.schema_version").Scan(&version);cancel()
	if e!=nil || version!=19{return errors.New("expected schema version 19")}
	ctx,cancel=context.WithTimeout(context.Background(),3*time.Second)
	e=storage.RequireServiceRole(ctx,db,"nexvanta_worker");cancel()
	if e!=nil{return e}
	q:=worker.Queue{DB:db}
	if *stats {
		ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
		s,e:=q.Stats(ctx);if e!=nil{return errors.New("queue stats unavailable")}
		return json.NewEncoder(os.Stdout).Encode(s)
	}
	counters:=&ops.Counters{}
	var opsDone <-chan error
	if token:=os.Getenv("NEXVANTA_LAB_OPS_TOKEN");token!="" {
		h,e:=ops.New(token,"worker",counters,db,func(ctx context.Context)(*ops.Queue,error){s,e:=q.Stats(ctx);if e!=nil{return nil,e};return &ops.Queue{Pending:s.Pending,Leased:s.Leased,Processed:s.Processed,Quarantined:s.Quarantined,Exhausted:s.Exhausted,OldestSeconds:s.OldestOutstandingSeconds},nil});if e!=nil{return e}
		osrv,done,e:=ops.Start("8446",h);if e!=nil{return e};defer osrv.Close();opsDone=done
	}
	ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
	var wg sync.WaitGroup
	for i:=0;i<*n;i++ {
		wg.Add(1)
		go func(){defer wg.Done()
			for ctx.Err()==nil {
				c,cancel:=context.WithTimeout(ctx,5*time.Second)
				ok,e:=q.Step(c);cancel()
				if e!=nil {counters.WorkerErrors.Add(1);log.Print("event=worker_step_unavailable recovery=lease")}
				if ok && e==nil{counters.Completed.Add(1);continue}
				select {case <-ctx.Done():return;case <-time.After(time.Second):}
			}
		}()
	}
	done:=make(chan struct{})
	go func(){wg.Wait();close(done)}()
	select {case <-opsDone:stop();<-done;return errors.New("operations listener stopped");case <-done:return nil}
}
func main(){if e:=run();e!=nil{log.Fatal(e)}}
