package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"eop.local/s1lab/internal/evidencerequest"
)

// Jobs are independently scheduled, with no overlap within a job.
type monitorJob struct {
	name     string
	interval time.Duration
	run      func() error
}

func retryDelay(failures int, base, ceiling time.Duration) time.Duration {
	d := base
	for i := 1; i < failures && d < ceiling; i++ {
		if d > ceiling/2 {
			return ceiling
		}
		d *= 2
	}
	if d > ceiling {
		return ceiling
	}
	return d
}
func runMonitorJob(ctx context.Context, j monitorJob, base, ceiling time.Duration, report func(string, bool)) {
	failures := 0
	for ctx.Err() == nil {
		err := j.run()
		report(j.name, err == nil)
		delay := j.interval
		if err != nil {
			if failures < 64 {
				failures++
			}
			delay = retryDelay(failures, base, ceiling)
			if delay > j.interval {
				delay = j.interval
			}
		} else {
			failures = 0
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
func runMonitorJobs(ctx context.Context, jobs []monitorJob, base, ceiling time.Duration, report func(string, bool)) {
	var wg sync.WaitGroup
	for _, j := range jobs {
		wg.Add(1)
		go func(j monitorJob) { defer wg.Done(); runMonitorJob(ctx, j, base, ceiling, report) }(j)
	}
	wg.Wait()
}

// A stale lock requires operator verification before manual removal.
func withCollectionLock(dir string, run func() error) error {
	path := filepath.Join(dir, "collection.lock")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("collection lock: %w", err)
	}
	if err = f.Close(); err != nil {
		_ = os.Remove(path)
		return err
	}
	defer os.Remove(path)
	return run()
}
func monitorAgent(dir string) error {
	if runtime.GOOS != "windows" {
		return errors.New("native monitor is Windows-only; use isolated synthetic tests on other platforms")
	}
	return withCollectionLock(dir, func() error {
		cert, err := tls.LoadX509KeyPair(filepath.Join(dir, "agent.pem"), filepath.Join(dir, "agent.key"))
		if err != nil {
			return err
		}
		cl, err := client(dir, &cert)
		if err != nil {
			return err
		}
		defer cl.CloseIdleConnections()
		id, err := read(dir, "device-id")
		if err != nil {
			return err
		}
		if !uuidRE.MatchString(string(id)) {
			return errors.New("invalid device identity")
		}
		// Execution ID, not an authoritative OS boot identity.
		h := Heartbeat{string(id), uuid(), version, []string{"heartbeat"}, 0, 0}
		mailbox := &evidencerequest.Mailbox{}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		jobs := []monitorJob{
			{"heartbeat", 30 * time.Second, func() error { var p Presence; if err:=post(cl, origin+"/agent/v1/heartbeat", "", h, &p, 200);err!=nil{return err};if err:=pollMonitorEvidence(cl,string(id),mailbox);err!=nil{log.Print("diagnostic poll failed")};return nil }},
			evidenceMonitorJob(cl,mailbox,"software",6*time.Hour,func()error{return submitSoftware(dir)}),
			evidenceMonitorJob(cl,mailbox,"drivers",6*time.Hour,func()error{return submitDrivers(dir)}),
			evidenceMonitorJob(cl,mailbox,"inventory",6*time.Hour,func()error{return submitInventory(dir)}),
			evidenceMonitorJob(cl,mailbox,"performance",60*time.Second,func()error{return submitPerformance(dir,"")}),
			evidenceMonitorJob(cl,mailbox,"system",5*time.Minute,func()error{return submitReliability(dir,"")}),
			evidenceMonitorJob(cl,mailbox,"application",5*time.Minute,func()error{return submitApplication(dir,"")}),
		}
		runMonitorJobs(ctx, jobs, 15*time.Second, 2*time.Minute, func(name string, ok bool) {
			if ok {
				log.Printf("monitor %s accepted", name)
			} else {
				log.Printf("monitor %s failed; bounded retry scheduled", name)
			}
		})
		return nil
	})
}
