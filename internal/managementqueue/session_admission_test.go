package managementqueue

import (
 "context"
 "database/sql"
 "fmt"
 "net/http"
 "sync"
 "testing"
 "time"
)

func TestSessionAdmissionAcrossCookies(t *testing.T){
 now:=time.Date(2026,12,6,1,0,0,0,time.UTC)
 calls,releases:=0,0
 b,e:=NewSessionBroker(func(_ context.Context,p Principal)(*sql.DB,func(),error){
  calls++
  db:=sql.OpenDB(bindingConnector{connector{&fixture{}},p,true})
  return db,func(){releases++;db.Close()},nil
 });if e!=nil{t.Fatal(e)};b.now=func()time.Time{return now}
 p:=Principal{Tenant:dev(1),Login:"nx_test_manager",Role:"manager",OID:42}
 issue:=func(p Principal)*http.Cookie{t.Helper();c,e:=b.Issue(p);if e!=nil{t.Fatal(e)};return c}
 reserve:=func(c *http.Cookie)func(){t.Helper();_,release,e:=b.Resolve(context.Background(),sessionRequest(c));if e!=nil||release==nil{t.Fatal("reservation denied",e)};return release}
 deny:=func(c *http.Cookie){t.Helper();before:=calls;db,release,e:=b.Resolve(context.Background(),sessionRequest(c));if e==nil||db!=nil||release!=nil||calls!=before{t.Fatal("overload acquired pool")}}
 var leases []func()
 for i:=0;i<principalParallel;i++{
  c:=issue(p);leases=append(leases,reserve(c))
  if !b.Revoke(c.Value){t.Fatal("revoke failed")}
 }
 replacement:=issue(p);deny(replacement)
 now=now.Add(sessionIdle)
 replacement=issue(p);deny(replacement)
 leases[0]();leases[0]()
 leases[0]=reserve(replacement)
 // Fill the remaining process budget with distinct principal OIDs.
 for i:=principalParallel;i<brokerParallel;i++{
  other:=Principal{Tenant:dev(1),Login:fmt.Sprintf("nx_test_%d",i),Role:"manager",OID:int64(100+i)}
  leases=append(leases,reserve(issue(other)))
 }
 extra:=issue(Principal{Tenant:dev(1),Login:"nx_test_extra",Role:"manager",OID:1000})
 deny(extra)
 leases[len(leases)-1]();leases[len(leases)-1]=reserve(extra)
 for _,release:=range leases{release();release()}
 if calls!=releases||b.outstanding!=0||len(b.activeByOID)!=0{t.Fatal("admission accounting leak",calls,releases,b.outstanding)}
}
func TestSessionConcurrentAdmissionAndFailure(t *testing.T){
 p:=Principal{Tenant:dev(1),Login:"nx_test_manager",Role:"manager",OID:42}
 entered:=make(chan struct{},principalParallel+1)
 proceed:=make(chan struct{})
 b,e:=NewSessionBroker(func(context.Context,Principal)(*sql.DB,func(),error){
  entered<-struct{}{};<-proceed
  return nil,nil,errSession
 });if e!=nil{t.Fatal(e)}
 cookies:=make([]*http.Cookie,principalParallel+1)
 for i:=range cookies{cookies[i],e=b.Issue(p);if e!=nil{t.Fatal(e)}}
 var wg sync.WaitGroup
 results:=make(chan error,principalParallel)
 for i:=0;i<principalParallel;i++{
  wg.Add(1);go func(c *http.Cookie){defer wg.Done();_,_,e:=b.Resolve(context.Background(),sessionRequest(c));results<-e}(cookies[i])
 }
 for i:=0;i<principalParallel;i++{
  select{case <-entered:case <-time.After(3*time.Second):close(proceed);wg.Wait();t.Fatal("acquisition did not enter")}
 }
 fifth:=make(chan error,1)
 go func(){_,_,e:=b.Resolve(context.Background(),sessionRequest(cookies[principalParallel]));fifth<-e}()
 bypass:=false
 select{
 case e=<-fifth:if e==nil{bypass=true}
 case <-entered:bypass=true
 case <-time.After(3*time.Second):bypass=true
 }
 close(proceed);wg.Wait();close(results)
 if bypass{t.Fatal("parallel limit bypassed or stalled")}
 for e:=range results{if e==nil{t.Fatal("failed pool admitted")}}
 if b.outstanding!=0||len(b.activeByOID)!=0{t.Fatal("failed acquisition leaked capacity")}
}
