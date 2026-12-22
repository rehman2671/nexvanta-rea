package deliveryaudit

import (
 "errors"
 "strconv"
 "strings"
 "time"
)

const MaxAttempts=5
const MaxRedrives=1
const MaxHistory=11

type Event struct {
 Revision int `json:"revision"`
 At time.Time `json:"at"`
 Action string `json:"action"`
 Actor string `json:"actor"`
 Attempts int `json:"attempts_in_cycle"`
 Status string `json:"status"`
 Result string `json:"result,omitempty"`
 Reason string `json:"reason,omitempty"`
}
type Audit struct {
 Revision int `json:"revision"`
 Redrives int `json:"redrives"`
 History []Event `json:"history,omitempty"`
}
func validResult(s string)bool{
 if s=="transport_error"||s=="encode_error"||s=="request_error"{return true}
 if !strings.HasPrefix(s,"http_"){return false};v,e:=strconv.Atoi(s[5:]);return e==nil&&v>=100&&v<=599&&strconv.Itoa(v)==s[5:]
}
func ValidReason(s string)bool{return s=="receiver_restored"||s=="configuration_corrected"||s=="operator_retry"}
// Validate a bounded audit suffix. Empty history supports legacy records;
// historical attempts before this feature are not reconstructed.
func valid(a Audit,attempts int,status string,now time.Time)bool{
 if now.IsZero()||a.Revision!=len(a.History)||len(a.History)>MaxHistory||a.Redrives<0||a.Redrives>MaxRedrives||attempts<0||attempts>MaxAttempts{return false}
 redrives:=0
 var prev Event
 for i,e:=range a.History{
  if e.Revision!=i+1||e.At.IsZero()||e.At.After(now)||(i>0&&e.At.Before(prev.At)){return false}
  switch e.Action{
  case "attempt":
   if e.Actor!="delivery-worker"||!validResult(e.Result)||e.Reason!=""||e.Attempts<1||e.Attempts>MaxAttempts||(e.Status!="pending"&&e.Status!="delivered"&&e.Status!="failed")||(e.Status=="pending"&&e.Attempts==MaxAttempts){return false}
   if i>0&&(prev.Status!="pending"||e.Attempts!=prev.Attempts+1){return false}
  case "redrive":
   if e.Actor!="lab-admin"||!ValidReason(e.Reason)||e.Result!=""||e.Attempts!=0||e.Status!="pending"||(i>0&&prev.Status!="failed"){return false};redrives++
  default:return false
  }
  prev=e
 }
 return redrives==a.Redrives&&(len(a.History)==0||(prev.Attempts==attempts&&prev.Status==status))
}
func CanAttempt(a Audit,attempts int,now time.Time)bool{return valid(a,attempts,"pending",now)&&attempts<MaxAttempts&&len(a.History)<MaxHistory}
func appendEvent(a Audit,e Event)Audit{
 a.Revision++;e.Revision=a.Revision;a.History=append(append([]Event{},a.History...),e);return a
}
func RecordAttempt(a Audit,attempts int,status,result string,now time.Time)(Audit,error){
 if !CanAttempt(a,attempts,now)||!validResult(result)||(status!="pending"&&status!="failed"&&status!="delivered")||(status=="pending"&&attempts+1>=MaxAttempts){return a,errors.New("invalid attempt audit")}
 return appendEvent(a,Event{At:now.UTC(),Action:"attempt",Actor:"delivery-worker",Attempts:attempts+1,Status:status,Result:result}),nil
}
func Redrive(a Audit,expected,attempts int,reason string,now time.Time)(Audit,error){
 if expected!=a.Revision||!ValidReason(reason)||!valid(a,attempts,"failed",now)||attempts<1||a.Redrives>=MaxRedrives||len(a.History)>=MaxHistory{return a,errors.New("redrive rejected")}
 a.Redrives++
 return appendEvent(a,Event{At:now.UTC(),Action:"redrive",Actor:"lab-admin",Status:"pending",Reason:reason}),nil
}
