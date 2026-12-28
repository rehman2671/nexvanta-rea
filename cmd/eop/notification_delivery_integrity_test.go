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

