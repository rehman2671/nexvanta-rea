package main

import (
 "context"
 "fmt"
 "io"
 "net/http"
 "reflect"
 "strings"
 "testing"
 "time"
)

type deliveryIntegrityTransport func(*http.Request)(*http.Response,error)
func(f deliveryIntegrityTransport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}

func TestNotificationDeliveryIntegrity(t *testing.T){
 n:=time.Date(2026,12,15,0,0,0,0,time.UTC)
 pending:=func(id,incident string)Notification{return Notification{ID:id,IncidentID:incident,Status:"pending",NextAttempt:n}}
 for _,tc:=range []struct{name string;queue func()[]Notification}{
  {"duplicate ID",func()[]Notification{return []Notification{pending("a","one"),pending("a","one")}}},
  {"exhausted attempts",func()[]Notification{v:=pending("a","one");v.Attempts=notificationAttempts;return []Notification{v}}},
  {"negative attempts",func()[]Notification{v:=pending("a","one");v.Attempts=-1;return []Notification{v}}},
  {"missing retry time",func()[]Notification{v:=pending("a","one");v.NextAttempt=time.Time{};return []Notification{v}}},
  {"missing incident identity",func()[]Notification{return []Notification{pending("a","")}}},
  {"missing notification identity",func()[]Notification{return []Notification{pending("","one")}}},
  {"unknown preceding state",func()[]Notification{v:=pending("a","one");v.Status="unknown";return []Notification{v,pending("b","one")}}},
  {"overflow",func()[]Notification{q:=[]Notification{};for i:=0;i<=notificationLimit;i++{q=append(q,pending(fmt.Sprint(i),"one"))};return q}},
 }{t.Run(tc.name,func(t *testing.T){
  q:=tc.queue();before:=append([]Notification(nil),q...)
  s:=&store{dir:t.TempDir(),s:State{Notifications:q}}
  calls:=0
  c:=&http.Client{Transport:deliveryIntegrityTransport(func(*http.Request)(*http.Response,error){calls++;return &http.Response{StatusCode:204,Body:io.NopCloser(strings.NewReader(""))},nil})}
  ok,err:=deliverOne(context.Background(),s,c,"http://127.0.0.1:8444/notifications",n)
  if ok||err==nil||calls!=0||!reflect.DeepEqual(before,s.s.Notifications){t.Fatalf("invalid queue sent or changed: ok=%v err=%v calls=%d",ok,err,calls)}
 })}
}

func TestNotificationDeliveryOrderingAndRetry(t *testing.T){
 n:=time.Date(2026,12,15,0,0,0,0,time.UTC)
 first:=payloadCapacityNotice("00000000-0000-4000-8000-000000000002","opened",n)
 first.Severity="warning";first.UsageBP=8800;first.ForecastStatus="projected_threshold";first.NextAttempt=n.Add(5*time.Second)
 second:=payloadCapacityNotice(first.IncidentID,"severity_increased",n)
 other:=payloadCapacityNotice("00000000-0000-4000-8000-000000000003","opened",n)
 q:=[]Notification{first,second,other}
 s:=&store{dir:t.TempDir(),s:State{Notifications:q}}
 calls:=[]string{}
 c:=&http.Client{Transport:deliveryIntegrityTransport(func(r *http.Request)(*http.Response,error){
  key:=r.Header.Get("Idempotency-Key");calls=append(calls,key);code:=204
  if key==first.ID{code=503}
  return &http.Response{StatusCode:code,Body:io.NopCloser(strings.NewReader(""))},nil
 })}
 run:=func(at time.Time,want bool){t.Helper();if ok,err:=deliverOne(context.Background(),s,c,"http://127.0.0.1:8444/notifications",at);ok!=want||err!=nil{t.Fatal(ok,err)}}
 run(n,true);run(n,false)
 if !reflect.DeepEqual(calls,[]string{other.ID}){t.Fatal(calls)}
 at:=n.Add(5*time.Second)
 for i:=0;i<notificationAttempts;i++{
  run(at,true)
  if i<notificationAttempts-1{want:=at.Add(time.Duration(1<<uint(i))*5*time.Second);if !s.s.Notifications[0].NextAttempt.Equal(want){t.Fatal(s.s.Notifications[0])};run(at,false);at=want}
 }
 if s.s.Notifications[0].Status!="failed"||s.s.Notifications[0].Attempts!=notificationAttempts||!s.s.Notifications[0].NextAttempt.IsZero(){t.Fatal(s.s.Notifications[0])}
 run(at,true);run(at,false)
 want:=[]string{other.ID,first.ID,first.ID,first.ID,first.ID,first.ID,second.ID}
 if !reflect.DeepEqual(calls,want)||s.s.Notifications[1].Status!="delivered"{t.Fatal(calls,s.s.Notifications)}
}
