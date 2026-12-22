package alertcenter

import (
 "sort"
 "time"
)

const Limit=256
const PageSize=50

type Item struct {
 ID string `json:"id"`
 IncidentID string `json:"incident_id"`
 DeviceID string `json:"device_id,omitempty"`
 Domain string `json:"domain"`
 Rule string `json:"rule,omitempty"`
 Source string `json:"source"`
 Kind string `json:"kind"`
 Severity string `json:"severity"`
 Status string `json:"status"`
 Attempts int `json:"attempts"`
 CreatedAt time.Time `json:"created_at"`
 NextAttempt time.Time `json:"next_attempt"`
 DueAt *time.Time `json:"due_at,omitempty"`
 DetailPath string `json:"detail_path"`
}
type Filter struct { Domain string `json:"domain"`; Status string `json:"status"`; Severity string `json:"severity"`; Page int `json:"page"` }
type Row struct { Item; Delivery string `json:"delivery_state"` }
type Report struct {
 Status string `json:"status"`
 AsOf time.Time `json:"as_of"`
 Filter Filter `json:"filter"`
 Retained int `json:"retained"`
 Pending int `json:"pending"`
 Accepted int `json:"receiver_accepted"`
 Failed int `json:"failed"`
 Invalid int `json:"invalid_or_duplicate"`
 Ready int `json:"ready"`
 Waiting int `json:"waiting_retry"`
 Blocked int `json:"blocked_by_prior_pending"`
 Matched int `json:"matched"`
 Pages int `json:"pages"`
 Rows []Row `json:"rows"`
}
func domain(v string)bool{switch v{case "capacity","reliability","fleet","hardware","security","platform","unknown":return true};return false}
func ValidFilter(f Filter)bool{return (f.Domain==""||domain(f.Domain))&&(f.Status==""||f.Status=="pending"||f.Status=="delivered"||f.Status=="failed")&&(f.Severity==""||f.Severity=="high"||f.Severity=="warning")&&f.Page>=1&&f.Page<=(Limit+PageSize-1)/PageSize}
func rank(r Row)int{if r.Status=="failed"{return 0};if r.Status=="pending"&&r.Severity=="high"{return 1};if r.Status=="pending"{return 2};return 3}
// Build is a read-only projection. Delivery order follows the retained outbox
// sequence, not the display priority; any earlier pending sibling blocks it.
func Build(items []Item, f Filter, now time.Time)Report{
 r:=Report{Status:"review_summary",AsOf:now,Filter:f,Retained:len(items),Rows:[]Row{}}
 if len(items)>Limit{r.Status="scan_limit_exceeded";return r}
 if !ValidFilter(f)||now.IsZero(){r.Status="invalid_filter";return r}
 rows:=[]Row{};seen:=map[string]bool{};prior:=map[string]bool{}
 for _,x:=range items{
  blocked:=prior[x.IncidentID]
  if x.Status=="pending"&&x.IncidentID!=""{prior[x.IncidentID]=true}
  if x.ID==""||x.IncidentID==""||seen[x.ID]||!domain(x.Domain)||x.CreatedAt.IsZero()||x.CreatedAt.After(now)||x.Attempts<0||x.Attempts>5||(x.Severity!="high"&&x.Severity!="warning"){r.Invalid++;continue}
  seen[x.ID]=true
  row:=Row{Item:x}
  switch x.Status{
  case "pending":
   if x.NextAttempt.IsZero()||x.Attempts>=5{r.Invalid++;continue}
   r.Pending++
   switch{case blocked:row.Delivery="blocked_by_prior_pending";r.Blocked++;case x.NextAttempt.After(now):row.Delivery="waiting_retry";r.Waiting++;default:row.Delivery="ready";r.Ready++}
  case "delivered":r.Accepted++;row.Delivery="receiver_accepted"
  case "failed":r.Failed++;row.Delivery="delivery_failed"
  default:r.Invalid++;continue
  }
  if (f.Domain==""||f.Domain==x.Domain)&&(f.Status==""||f.Status==x.Status)&&(f.Severity==""||f.Severity==x.Severity){rows=append(rows,row)}
 }
 sort.Slice(rows,func(i,j int)bool{a,b:=rows[i],rows[j];if rank(a)!=rank(b){return rank(a)<rank(b)};if a.Severity!=b.Severity{return a.Severity=="high"};if !a.CreatedAt.Equal(b.CreatedAt){return a.CreatedAt.Before(b.CreatedAt)};return a.ID<b.ID})
 r.Matched=len(rows);r.Pages=(r.Matched+PageSize-1)/PageSize
 start:=(f.Page-1)*PageSize
 if start<len(rows){end:=start+PageSize;if end>len(rows){end=len(rows)};r.Rows=append(r.Rows,rows[start:end]...)}
 return r
}
