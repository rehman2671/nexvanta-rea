package alertcenter

import (
 "fmt"
 "testing"
 "time"
)
func TestDeliveryProjection(t *testing.T){
 n:=time.Now().UTC();mk:=func(id,incident,status,severity string,due time.Time)Item{return Item{ID:id,IncidentID:incident,Domain:"hardware",Severity:severity,Status:status,CreatedAt:n,NextAttempt:due}}
 items:=[]Item{mk("a","i","pending","warning",n.Add(time.Minute)),mk("b","i","pending","high",n),mk("c","j","pending","high",n),mk("d","k","failed","warning",time.Time{}),mk("e","l","delivered","warning",time.Time{})}
 r:=Build(items,Filter{Page:1},n)
 if r.Pending!=3||r.Blocked!=1||r.Waiting!=1||r.Ready!=1||r.Accepted!=1||r.Failed!=1||r.Rows[0].ID!="d"||r.Rows[1].ID!="b"||r.Rows[1].Delivery!="blocked_by_prior_pending"{t.Fatal(r)}
 r=Build(items,Filter{Page:1,Status:"pending",Severity:"high"},n)
 if r.Matched!=2||r.Pending!=3||r.Rows[0].Delivery!="blocked_by_prior_pending"{t.Fatal(r)}
}
func TestBoundsAndInvalid(t *testing.T){
 n:=time.Now().UTC();items:=[]Item{}
 for i:=0;i<103;i++{items=append(items,Item{ID:fmt.Sprint(i),IncidentID:fmt.Sprint(i),Domain:"capacity",Severity:"warning",Status:"pending",CreatedAt:n,NextAttempt:n})}
 items=append(items,items[0]);r:=Build(items,Filter{Page:3},n)
 if r.Matched!=103||r.Pages!=3||len(r.Rows)!=3||r.Invalid!=1{t.Fatal(r)}
 if r=Build(make([]Item,Limit+1),Filter{Page:1},n);r.Status!="scan_limit_exceeded"||len(r.Rows)!=0{t.Fatal(r)}
 if r=Build(items,Filter{Page:0},n);r.Status!="invalid_filter"{t.Fatal(r)}
}
