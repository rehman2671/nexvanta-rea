// Package diagnosticgovernance is a pure, offline admission state machine.
// The caller must authenticate a tenant operator and atomically persist each
// transition before using it. This package cannot dispatch or grant access.
package diagnosticgovernance

import (
 "errors"
 "regexp"
 "time"
)

const (
 DailyLimit = 10
 AuditLimit = 128
 ApprovalLifetime = 24*time.Hour
 Cooldown = 5*time.Minute
 ReservationLifetime = 30*time.Second
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

type Policy struct {
 Revision int
 Approved bool
 Fingerprint string
 ChangedAt time.Time
}
type Reservation struct {
 ID string
 PolicyRevision int
 Fingerprint string
 RequestDigest string
 StartedAt time.Time
 FinishedAt time.Time
 Outcome string
}
type State struct {
 Tenant string
 Policy Policy
 Audit []Reservation
}

// Validate rejects malformed history, including clock rollback, duplicate IDs,
// overlapping reservations, and unfinished reservations before later entries.
func Validate(s State, now time.Time) error {
 if !uuidPattern.MatchString(s.Tenant) || now.IsZero() || s.Policy.Revision<0 || len(s.Audit)>AuditLimit {return errors.New("invalid state")}
 p:=s.Policy
 if p.Revision==0 {
  if p.Approved || p.Fingerprint!="" || !p.ChangedAt.IsZero() || len(s.Audit)!=0 {return errors.New("invalid initial policy")}
 } else if p.ChangedAt.IsZero() || p.ChangedAt.After(now) || (p.Approved && !digestPattern.MatchString(p.Fingerprint)) || (!p.Approved && p.Fingerprint!="") {return errors.New("invalid policy")}
 ids:=map[string]bool{}; var prior time.Time; priorRevision:=0; dayCounts:=map[string]int{}
 var revisionFingerprint string; var revisionFirstStart,lastFailure time.Time; failures:=0
 for i,a:=range s.Audit {
  if !uuidPattern.MatchString(a.ID) || ids[a.ID] || a.PolicyRevision<1 || a.PolicyRevision<priorRevision || a.PolicyRevision>p.Revision || !digestPattern.MatchString(a.Fingerprint) || !digestPattern.MatchString(a.RequestDigest) || a.StartedAt.IsZero() || a.StartedAt.Before(prior) || a.StartedAt.After(now) {return errors.New("invalid audit")}
  if a.PolicyRevision==p.Revision && (!p.Approved || a.Fingerprint!=p.Fingerprint || a.StartedAt.Before(p.ChangedAt) || !a.StartedAt.Before(p.ChangedAt.Add(ApprovalLifetime))) {return errors.New("invalid current policy audit")}
  // Replay the admission constraints for all retained revisions, not just
  // the latest policy. Without prior policy rows these are necessary, not
  // sufficient, conditions for a historically authorized request.
  if a.PolicyRevision!=priorRevision {revisionFingerprint=a.Fingerprint;revisionFirstStart=a.StartedAt}
  if a.Fingerprint!=revisionFingerprint || !a.StartedAt.Before(revisionFirstStart.Add(ApprovalLifetime)) {return errors.New("inconsistent historical policy audit")}
  if failures>=3 && a.StartedAt.Before(lastFailure.Add(Cooldown)){return errors.New("invalid historical circuit admission")}
  ids[a.ID]=true; priorRevision=a.PolicyRevision; day:=a.StartedAt.UTC().Format("2006-01-02");dayCounts[day]++;if dayCounts[day]>DailyLimit{return errors.New("invalid audit budget")}
  if a.Outcome=="reserved" {
   if i!=len(s.Audit)-1 || !a.FinishedAt.IsZero() || a.PolicyRevision!=p.Revision {return errors.New("invalid reservation")}
   prior=a.StartedAt
  } else {
   switch a.Outcome {case "accepted","provider_unavailable","invalid_response","abandoned":default:return errors.New("invalid outcome")}
   if a.FinishedAt.IsZero() || a.FinishedAt.Before(a.StartedAt) || a.FinishedAt.After(now) {return errors.New("invalid completion")}
   if a.Outcome=="abandoned" && a.FinishedAt.Before(a.StartedAt.Add(ReservationLifetime)) {return errors.New("early abandonment")}
   if a.Outcome!="abandoned" && !a.FinishedAt.Before(a.StartedAt.Add(ReservationLifetime)) {return errors.New("late completion")}
   if a.Outcome=="accepted"{failures=0}else{failures++;lastFailure=a.FinishedAt}
   prior=a.FinishedAt
  }
 }
 if len(s.Audit)>0 && p.Revision>priorRevision && p.ChangedAt.Before(prior){return errors.New("policy clock regression")}
 return nil
}
func pending(s State) bool {return len(s.Audit)>0 && s.Audit[len(s.Audit)-1].Outcome=="reserved"}

// ChangePolicy is a revision-CAS transition, not an authorization decision.
func ChangePolicy(s State, expected int, approve bool, fingerprint string, now time.Time)(State,error){
 if Validate(s,now)!=nil || expected!=s.Policy.Revision || expected==int(^uint(0)>>1) || pending(s) || (approve && !digestPattern.MatchString(fingerprint)) || (!approve && fingerprint!="") {return s,errors.New("policy change rejected")}
 s.Policy=Policy{Revision:expected+1,Approved:approve,Fingerprint:fingerprint,ChangedAt:now};return s,nil
}

// Reserve returns a new state. Persist with CAS before any potential dispatch.
// The circuit counts consecutive failures across policy changes; reapproval is
// not a reset. Abandoned reservations consume budget and count as failures.
func Reserve(s State, expected int, fingerprint, requestDigest, id string, now time.Time)(State,error){
 if Validate(s,now)!=nil || expected!=s.Policy.Revision || !s.Policy.Approved || s.Policy.Fingerprint!=fingerprint || !now.Before(s.Policy.ChangedAt.Add(ApprovalLifetime)) || pending(s) || len(s.Audit)>=AuditLimit || !digestPattern.MatchString(requestDigest) || !uuidPattern.MatchString(id){return s,errors.New("admission rejected")}
 daily, failures:=0,0;var lastFailure time.Time
 for _,a:=range s.Audit{
  if a.ID==id{return s,errors.New("duplicate reservation")}
  if a.StartedAt.UTC().Format("2006-01-02")==now.UTC().Format("2006-01-02"){daily++}
  if a.Outcome=="accepted"{failures=0}else{failures++;lastFailure=a.FinishedAt}
 }
 if daily>=DailyLimit || (failures>=3 && now.Before(lastFailure.Add(Cooldown))){return s,errors.New("budget or circuit rejected")}
 s.Audit=append(append([]Reservation(nil),s.Audit...),Reservation{ID:id,PolicyRevision:expected,Fingerprint:fingerprint,RequestDigest:requestDigest,StartedAt:now,Outcome:"reserved"})
 return s,nil
}

// Finish fences completion to the active ID, policy revision and request digest.
// A late response is rejected; only explicit abandonment may release it.
func Finish(s State,id,requestDigest,outcome string,now time.Time)(State,error){
 if Validate(s,now)!=nil || !pending(s){return s,errors.New("no valid reservation")}
 i:=len(s.Audit)-1;a:=s.Audit[i]
 if a.ID!=id || a.RequestDigest!=requestDigest || a.PolicyRevision!=s.Policy.Revision{return s,errors.New("completion fence rejected")}
 switch outcome{
 case "accepted","provider_unavailable","invalid_response":if !now.Before(a.StartedAt.Add(ReservationLifetime)){return s,errors.New("reservation expired")}
 case "abandoned":if now.Before(a.StartedAt.Add(ReservationLifetime)){return s,errors.New("reservation still active")}
 default:return s,errors.New("invalid outcome")
 }
 a.Outcome=outcome;a.FinishedAt=now;s.Audit=append([]Reservation(nil),s.Audit...);s.Audit[i]=a;return s,nil
}
