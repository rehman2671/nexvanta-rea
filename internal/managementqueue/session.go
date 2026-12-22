package managementqueue

import (
 "context"
 "crypto/rand"
 "crypto/sha256"
 "database/sql"
 "encoding/base64"
 "errors"
 "net/http"
 "regexp"
 "sync"
 "time"
)

const SessionCookie="__Host-nx_management"
const sessionLimit=128
const sessionIdle=15*time.Minute
const sessionLifetime=8*time.Hour
const sessionParallel=4
const principalParallel=4
// Limit pending and admitted leases across all records, including revoked or expired records.
const brokerParallel=32

var loginPattern=regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)
var errSession=errors.New("session unavailable")

// Principal must come from a trusted, independently authenticated identity
// mapping. It is never constructed from browser parameters or headers.
type Principal struct{
 Tenant,Login,Role string
 OID int64
}
func validPrincipal(p Principal)bool{
 return devicePattern.MatchString(p.Tenant)&&loginPattern.MatchString(p.Login)&&(p.Role=="manager"||p.Role=="technician")&&p.OID>0&&p.OID<=4294967295
}
// PrincipalPool acquires an exclusively principal-bound pool or lease from
// trusted configuration. The login and tenant binding must remain stable
// for the duration of that lease. No owner pool or runtime SET ROLE.
type PrincipalPool func(context.Context,Principal)(*sql.DB,func(),error)
type sessionRecord struct{principal Principal;created,seen time.Time;active int}
type SessionBroker struct{
 mu sync.Mutex
 records map[[32]byte]*sessionRecord
 outstanding int
 activeByOID map[int64]int
 audit sessionAudit
 acquire PrincipalPool
 now func()time.Time
}
func NewSessionBroker(acquire PrincipalPool)(*SessionBroker,error){
 if acquire==nil{return nil,errSession}
 return &SessionBroker{records:make(map[[32]byte]*sessionRecord),activeByOID:make(map[int64]int),acquire:acquire,now:time.Now},nil
}
func sessionDigest(token string)([32]byte,bool){
 var zero [32]byte
 if len(token)!=43{return zero,false}
 raw,e:=base64.RawURLEncoding.Strict().DecodeString(token)
 if e!=nil||len(raw)!=32||base64.RawURLEncoding.EncodeToString(raw)!=token{return zero,false}
 return sha256.Sum256(raw),true
}
func expired(s *sessionRecord,now time.Time)bool{
 return now.Before(s.seen)||now.Before(s.created)||!now.Before(s.created.Add(sessionLifetime))||!now.Before(s.seen.Add(sessionIdle))
}
func(b *SessionBroker)prune(now time.Time){
 for k,s:=range b.records{if expired(s,now){delete(b.records,k)}}
}
// Issue is an internal trusted-call boundary, NOT a login endpoint. The
// caller must establish identity, MFA/SSO policy and the principal mapping
// before issuance. Tokens are opaque, random and stored only as digests.
func(b *SessionBroker)Issue(p Principal)(*http.Cookie,error){
 if b==nil{return nil,errSession}
 if !validPrincipal(p){b.observe(auditIssueDenied);return nil,errSession}
 var raw [32]byte
 if _,e:=rand.Read(raw[:]);e!=nil{b.observe(auditIssueDenied);return nil,errSession}
 token:=base64.RawURLEncoding.EncodeToString(raw[:]);digest:=sha256.Sum256(raw[:])
 b.mu.Lock();defer b.mu.Unlock()
 now:=b.now().UTC();b.prune(now)
 if len(b.records)>=sessionLimit||b.records[digest]!=nil{b.observe(auditIssueDenied);return nil,errSession}
 b.records[digest]=&sessionRecord{principal:p,created:now,seen:now}
 b.observe(auditIssued)
 return &http.Cookie{Name:SessionCookie,Value:token,Path:"/",Secure:true,HttpOnly:true,SameSite:http.SameSiteStrictMode,Expires:now.Add(sessionLifetime),MaxAge:int(sessionLifetime/time.Second)},nil
}
// Revoke is called only by trusted logout/session administration. Already
// admitted reads can finish; later admission and pending acquisition fail.
func(b *SessionBroker)Revoke(token string)bool{
 digest,ok:=sessionDigest(token);if b==nil||!ok{return false}
 b.mu.Lock();defer b.mu.Unlock()
 if b.records[digest]==nil{return false}
 delete(b.records,digest);b.observe(auditRevoked);return true
}
const bindingSQL=`SELECT (`+authorizationSQL+`),nexvanta.session_tenant()::text,nexvanta.session_access(),session_user::text,r.oid::bigint FROM pg_catalog.pg_roles r WHERE r.rolname=session_user`
func verifyPrincipal(ctx context.Context,db *sql.DB,expected Principal)error{
 tx,e:=db.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelRepeatableRead,ReadOnly:true});if e!=nil{return errSession};defer tx.Rollback()
 var allowed bool;var got Principal
 if e=tx.QueryRowContext(ctx,bindingSQL).Scan(&allowed,&got.Tenant,&got.Role,&got.Login,&got.OID);e!=nil||!allowed||got!=expected{return errSession}
 if tx.Commit()!=nil{return errSession};return nil
}
// Resolve implements SessionResolver. Requires exactly one secure cookie
// on a TLS request. An upstream proxy must establish trusted TLS context;
// arbitrary forwarded headers are deliberately ignored.
func(b *SessionBroker)Resolve(ctx context.Context,r *http.Request)(*sql.DB,func(),error){
 if b==nil{return nil,nil,errSession}
 if r==nil||r.TLS==nil||len(r.Header.Values("Authorization"))!=0{b.observe(auditRequestDenied);return nil,nil,errSession}
 cookies:=r.CookiesNamed(SessionCookie)
 if len(cookies)!=1{b.observe(auditRequestDenied);return nil,nil,errSession}
 digest,ok:=sessionDigest(cookies[0].Value);if !ok{b.observe(auditRequestDenied);return nil,nil,errSession}
 ctx,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel()
 b.mu.Lock()
 now:=b.now().UTC();b.prune(now)
 s:=b.records[digest]
 if s==nil{b.mu.Unlock();b.observe(auditUnknownSession);return nil,nil,errSession}
 if s.active>=sessionParallel||b.outstanding>=brokerParallel||b.activeByOID[s.principal.OID]>=principalParallel{b.mu.Unlock();b.observe(auditPressure);return nil,nil,errSession}
 s.active++
 b.outstanding++
 p:=s.principal
 b.activeByOID[p.OID]++
 b.mu.Unlock()
 var once sync.Once
 var releasePool func()
 release:=func(){once.Do(func(){
  if releasePool!=nil{releasePool()}
  b.mu.Lock();s.active--;b.outstanding--;b.activeByOID[p.OID]--;if b.activeByOID[p.OID]==0{delete(b.activeByOID,p.OID)};b.mu.Unlock()
 })}
 db,done,e:=b.acquire(ctx,p);releasePool=done
 if e!=nil||db==nil||done==nil{b.observe(auditProviderFailure);release();return nil,nil,errSession}
 if verifyPrincipal(ctx,db,p)!=nil||ctx.Err()!=nil{b.observe(auditVerificationFailure);release();return nil,nil,errSession}
 b.mu.Lock()
 now=b.now().UTC()
 if b.records[digest]!=s||expired(s,now){b.mu.Unlock();b.observe(auditLifecycleDenied);release();return nil,nil,errSession}
 s.seen=now
 b.mu.Unlock()
 b.observe(auditAdmitted)
 return db,release,nil
}
