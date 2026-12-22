package managementqueue

import (
 "context"
 "database/sql"
 "fmt"
 "database/sql/driver"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)

type bindingConnector struct{connector; principal Principal; allowed bool}
func(c bindingConnector)Connect(context.Context)(driver.Conn,error){return c,nil}
func(c bindingConnector)QueryContext(ctx context.Context,q string,a []driver.NamedValue)(driver.Rows,error){
 if q==bindingSQL{return &stubRows{cols:[]string{"allowed","tenant","role","login","oid"},values:[][]driver.Value{{c.allowed,c.principal.Tenant,c.principal.Role,c.principal.Login,c.principal.OID}}},nil}
 return c.connector.QueryContext(ctx,q,a)
}
func sessionRequest(c *http.Cookie)*http.Request{
 r:=httptest.NewRequest("GET","https://localhost"+DashboardPath,nil);r.AddCookie(c);return r
}
func TestSessionBrokerLifecycle(t *testing.T){
 p:=Principal{Tenant:dev(1),Login:"nx_test_manager",Role:"manager",OID:42}
 now:=time.Date(2026,12,6,1,0,0,0,time.UTC)
 calls,releases:=0,0
 actual:=p
 b,e:=NewSessionBroker(func(_ context.Context,expected Principal)(*sql.DB,func(),error){
  calls++;if expected!=p{t.Fatal("principal changed")}
  db:=sql.OpenDB(bindingConnector{connector{&fixture{}},actual,true});return db,func(){releases++;db.Close()},nil
 });if e!=nil{t.Fatal(e)};b.now=func()time.Time{return now}
 c,e:=b.Issue(p);if e!=nil||!c.Secure||!c.HttpOnly||c.SameSite!=http.SameSiteStrictMode||c.Domain!=""||c.Path!="/"||c.Name!=SessionCookie||len(c.Value)!=43{t.Fatal("cookie contract",e)}
 if _,e=b.Issue(Principal{});e==nil{t.Fatal("invalid principal")}
 deny:=func(r *http.Request){t.Helper();db,release,e:=b.Resolve(context.Background(),r);if e==nil||db!=nil||release!=nil{t.Fatal("unexpected admission")}}
 r:=httptest.NewRequest("GET","http://localhost"+DashboardPath,nil);r.AddCookie(c);deny(r)
 r=sessionRequest(c);r.AddCookie(c);deny(r)
 r=sessionRequest(c);r.Header.Set("Authorization","Bearer other");deny(r)
 r=sessionRequest(&http.Cookie{Name:SessionCookie,Value:"invalid"});deny(r)
 if calls!=0{t.Fatal("invalid cookie acquired pool")}
 actual.Tenant=dev(2);deny(sessionRequest(c));actual=p
 if calls!=1||releases!=1{t.Fatal("binding mismatch leaked resource")}
 var leases []func()
 for i:=0;i<sessionParallel;i++{_,release,e:=b.Resolve(context.Background(),sessionRequest(c));if e!=nil{t.Fatal(e)};leases=append(leases,release)}
 deny(sessionRequest(c))
 for _,release:=range leases{release();release()}
 if releases!=1+sessionParallel{t.Fatal("non-idempotent release",releases)}
 now=now.Add(sessionIdle-time.Second)
 _,release,e:=b.Resolve(context.Background(),sessionRequest(c));if e!=nil{t.Fatal(e)};release()
 now=now.Add(sessionIdle);deny(sessionRequest(c))
 c,e=b.Issue(p);if e!=nil{t.Fatal(e)}
 if !b.Revoke(c.Value)||b.Revoke(c.Value){t.Fatal("revocation")}
 deny(sessionRequest(c))
}
func TestSessionCapacityAndPendingRevocation(t *testing.T){
 p:=Principal{Tenant:dev(1),Login:"nx_test_manager",Role:"manager",OID:42}
 now:=time.Date(2026,12,6,1,0,0,0,time.UTC)
 b,e:=NewSessionBroker(func(context.Context,Principal)(*sql.DB,func(),error){return nil,nil,errSession});if e!=nil{t.Fatal(e)}
 b.now=func()time.Time{return now}
 for i:=0;i<sessionLimit;i++{if _,e=b.Issue(p);e!=nil{t.Fatal(e)}}
 if _,e=b.Issue(p);e==nil{t.Fatal("capacity exceeded")}
 now=now.Add(sessionLifetime);if _,e=b.Issue(p);e!=nil{t.Fatal("expired entries not pruned")}
 entered,proceed:=make(chan struct{}),make(chan struct{})
 released:=make(chan struct{},1)
 b,e=NewSessionBroker(func(context.Context,Principal)(*sql.DB,func(),error){
  close(entered);<-proceed
  db:=sql.OpenDB(bindingConnector{connector{&fixture{}},p,true})
  return db,func(){db.Close();released<-struct{}{}},nil
 });if e!=nil{t.Fatal(e)}
 c,e:=b.Issue(p);if e!=nil{t.Fatal(e)}
 result:=make(chan error,1)
 go func(){_,release,e:=b.Resolve(context.Background(),sessionRequest(c));if release!=nil{release()};result<-e}()
 <-entered
 if !b.Revoke(c.Value){t.Fatal("pending revocation")}
 close(proceed)
 if e=<-result;e==nil{t.Fatal("revoked acquisition admitted")}
 select{case <-released:default:t.Fatal("pool not released")}
}

func TestBrokerOutstandingLeaseBound(t *testing.T){
 calls:=0
 b,e:=NewSessionBroker(func(_ context.Context,p Principal)(*sql.DB,func(),error){
  calls++
  db:=sql.OpenDB(bindingConnector{connector{&fixture{}},p,true})
  return db,func(){db.Close()},nil
 });if e!=nil{t.Fatal(e)}
 now:=time.Date(2026,12,6,1,0,0,0,time.UTC)
 b.now=func()time.Time{return now}
 var leases []func()
 for i:=0;i<brokerParallel;i++{
  p:=Principal{Tenant:dev(1),Login:fmt.Sprintf("nx_test_%d",i),Role:"manager",OID:int64(100+i)}
  c,e:=b.Issue(p);if e!=nil{t.Fatal(e)}
  _,release,e:=b.Resolve(context.Background(),sessionRequest(c));if e!=nil{t.Fatal(e)}
  leases=append(leases,release);t.Cleanup(release)
  if i%2==0&&!b.Revoke(c.Value){t.Fatal("revoke")}
 }
 now=now.Add(sessionIdle)
 p:=Principal{Tenant:dev(1),Login:"nx_test_extra",Role:"manager",OID:1000}
 c,e:=b.Issue(p);if e!=nil{t.Fatal(e)}
 if db,release,e:=b.Resolve(context.Background(),sessionRequest(c));e==nil||db!=nil||release!=nil{t.Fatal("expired or revoked leases bypassed broker cap")}
 if calls!=brokerParallel{t.Fatal("saturated broker called provider")}
 leases[0]();leases[0]()
 _,release,e:=b.Resolve(context.Background(),sessionRequest(c));if e!=nil{t.Fatal(e)};t.Cleanup(release)
 if db,done,e:=b.Resolve(context.Background(),sessionRequest(c));e==nil||db!=nil||done!=nil{t.Fatal("double release opened extra slot")}
}
func TestBrokerFailedAcquisitionReturnsSlot(t *testing.T){
 p:=Principal{Tenant:dev(1),Login:"nx_test_manager",Role:"manager",OID:42}
 fail:=true
 b,e:=NewSessionBroker(func(context.Context,Principal)(*sql.DB,func(),error){
  if fail{return nil,nil,errSession}
  db:=sql.OpenDB(bindingConnector{connector{&fixture{}},p,true})
  return db,func(){db.Close()},nil
 });if e!=nil{t.Fatal(e)}
 c,e:=b.Issue(p);if e!=nil{t.Fatal(e)}
 for i:=0;i<brokerParallel*2;i++{
  if _,_,e:=b.Resolve(context.Background(),sessionRequest(c));e==nil{t.Fatal("failed acquisition admitted")}
 }
 fail=false
 _,release,e:=b.Resolve(context.Background(),sessionRequest(c));if e!=nil{t.Fatal("failed acquisitions leaked capacity",e)};release()
}
