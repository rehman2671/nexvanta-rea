package deliveryaudit

import (
 "errors"
 "sort"
 "time"
 "unicode"
 "unicode/utf8"
)

const ArchiveLimit=512
const LiveLimit=256
const ArchivePageSize=50
const ArchiveMaxPages=(ArchiveLimit+LiveLimit+ArchivePageSize-1)/ArchivePageSize

// Only delivery metadata and bounded audit events. No original payload,
// raw response, credentials, or free-text operator notes.
type Record struct {
 ID string `json:"id"`
 IncidentID string `json:"incident_id"`
 DeviceID string `json:"device_id,omitempty"`
 Domain string `json:"domain"`
 Rule string `json:"rule,omitempty"`
 Source string `json:"source"`
 Kind string `json:"kind"`
 Severity string `json:"severity"`
 Status string `json:"status"`
 Attempts int `json:"attempts_in_cycle"`
 CreatedAt time.Time `json:"created_at"`
 ArchivedAt *time.Time `json:"archived_at,omitempty"`
 Audit Audit `json:"audit"`
}
type Archive struct{
 Records []Record `json:"records,omitempty"`
 Evicted uint64 `json:"evicted_records"`
}
func ValidDomain(s string)bool{switch s{case "capacity","reliability","fleet","hardware","security","platform","unknown":return true};return false}
func boundedLabel(s string,n int)bool{
 if len(s)>n||!utf8.ValidString(s){return false}
 for _,r:=range s{if unicode.IsControl(r){return false}}
 return true
}
func validRecord(r Record,now time.Time)bool{
 if r.ID==""||r.IncidentID==""||!boundedLabel(r.ID,160)||!boundedLabel(r.IncidentID,160)||!boundedLabel(r.DeviceID,64)||!boundedLabel(r.Rule,64)||!boundedLabel(r.Source,128)||!boundedLabel(r.Kind,64)||!ValidDomain(r.Domain)||(r.Severity!="high"&&r.Severity!="warning")||r.CreatedAt.IsZero()||r.CreatedAt.After(now){return false}
 switch r.Status{case "pending":if r.Attempts>=MaxAttempts{return false};case "delivered","failed":if r.Attempts<1{return false};default:return false}
 cutoff:=now
 if r.ArchivedAt!=nil{if r.Status!="delivered"||r.ArchivedAt.Before(r.CreatedAt)||r.ArchivedAt.After(now){return false};cutoff=*r.ArchivedAt}
 if !valid(r.Audit,r.Attempts,r.Status,cutoff){return false}
 for _,e:=range r.Audit.History{if e.At.Before(r.CreatedAt){return false}}
 return true
}
// Copy on write, oldest archival insertion evicted only when capacity is
// reached. The caller commits the archive and queue removal together.
func(a Archive)Add(r Record,now time.Time)(Archive,error){
 if len(a.Records)>ArchiveLimit||r.ArchivedAt!=nil||r.Status!="delivered"||!validRecord(r,now){return a,errors.New("invalid delivered archive record")}
 for _,v:=range a.Records{if v.ID==r.ID{return a,errors.New("duplicate archive identity")}}
 if len(a.Records)>0{last:=a.Records[len(a.Records)-1].ArchivedAt;if last==nil||now.Before(*last){return a,errors.New("archive chronology conflict")}}
 if len(a.Records)==ArchiveLimit&&a.Evicted==^uint64(0){return a,errors.New("archive eviction counter exhausted")}
 rows:=append([]Record{},a.Records...)
 if len(rows)==ArchiveLimit{rows=rows[1:];a.Evicted++}
 stamp:=now.UTC();r.ArchivedAt=&stamp;r.Audit.History=append([]Event(nil),r.Audit.History...)
 a.Records=append(rows,r);return a,nil
}
type ArchiveFilter struct{
 Domain string `json:"domain"`
 Status string `json:"status"`
 ID string `json:"id"`
 Incident string `json:"incident"`
 Page int `json:"page"`
}
func ValidArchiveFilter(f ArchiveFilter)bool{return (f.Domain==""||ValidDomain(f.Domain))&&(f.Status==""||f.Status=="pending"||f.Status=="delivered"||f.Status=="failed")&&boundedLabel(f.ID,160)&&boundedLabel(f.Incident,160)&&f.Page>=1&&f.Page<=ArchiveMaxPages}
type Metrics struct{
 Records int `json:"records"`
 Pending int `json:"pending"`
 Accepted int `json:"receiver_accepted"`
 Failed int `json:"terminal_failed"`
 Attempts int `json:"observed_attempts"`
 AcceptedAttempts int `json:"accepted_attempts"`
 NonAcceptedAttempts int `json:"nonaccepted_attempts"`
 Redriven int `json:"redriven_records"`
 RedriveAccepted int `json:"redrive_accepted"`
 RedriveFailed int `json:"redrive_failed"`
 RedrivePending int `json:"redrive_pending"`
 WithoutHistory int `json:"records_without_recorded_history"`
}
func(m *Metrics)add(r Record){
 m.Records++
 switch r.Status{case "pending":m.Pending++;case "delivered":m.Accepted++;case "failed":m.Failed++}
 if len(r.Audit.History)==0{m.WithoutHistory++}
 for _,e:=range r.Audit.History{if e.Action=="attempt"{m.Attempts++;if e.Status=="delivered"{m.AcceptedAttempts++}else{m.NonAcceptedAttempts++}}}
 if r.Audit.Redrives>0{m.Redriven++;switch r.Status{case "pending":m.RedrivePending++;case "delivered":m.RedriveAccepted++;case "failed":m.RedriveFailed++}}
}
type DomainMetrics struct{Domain string `json:"domain"`; Metrics}
type ArchiveReport struct{
 Status string `json:"status"`
 AsOf time.Time `json:"as_of"`
 Filter ArchiveFilter `json:"filter"`
 Live int `json:"live_rows"`
 Archived int `json:"archived_rows"`
 Evicted uint64 `json:"evicted_archive_rows"`
 Invalid int `json:"invalid_or_duplicate_rows"`
 Totals Metrics `json:"totals"`
 Domains []DomainMetrics `json:"domains"`
 Matched int `json:"matched"`
 Pages int `json:"pages"`
 Rows []Record `json:"rows"`
}
func BuildArchive(a Archive,live []Record,f ArchiveFilter,now time.Time)ArchiveReport{
 r:=ArchiveReport{Status:"review_summary",AsOf:now,Filter:f,Live:len(live),Archived:len(a.Records),Evicted:a.Evicted,Domains:[]DomainMetrics{},Rows:[]Record{}}
 if len(live)>LiveLimit||len(a.Records)>ArchiveLimit{r.Status="scan_limit_exceeded";return r}
 if now.IsZero()||!ValidArchiveFilter(f){r.Status="invalid_filter";return r}
 seen:=map[string]bool{};byDomain:=map[string]Metrics{};rows:=[]Record{}
 consume:=func(v Record,archived bool){
  if (v.ArchivedAt!=nil)!=archived||!validRecord(v,now)||seen[v.ID]{r.Invalid++;return}
  seen[v.ID]=true;r.Totals.add(v);m:=byDomain[v.Domain];m.add(v);byDomain[v.Domain]=m
  if (f.Domain==""||f.Domain==v.Domain)&&(f.Status==""||f.Status==v.Status)&&(f.ID==""||f.ID==v.ID)&&(f.Incident==""||f.Incident==v.IncidentID){rows=append(rows,v)}
 }
 for _,v:=range live{consume(v,false)}
 for _,v:=range a.Records{consume(v,true)}
 for _,d:=range []string{"capacity","reliability","fleet","hardware","security","platform","unknown"}{if m,ok:=byDomain[d];ok{r.Domains=append(r.Domains,DomainMetrics{d,m})}}
 sort.Slice(rows,func(i,j int)bool{if !rows[i].CreatedAt.Equal(rows[j].CreatedAt){return rows[i].CreatedAt.After(rows[j].CreatedAt)};return rows[i].ID<rows[j].ID})
 r.Matched=len(rows);r.Pages=(r.Matched+ArchivePageSize-1)/ArchivePageSize
 start:=(f.Page-1)*ArchivePageSize
 if start<len(rows){end:=start+ArchivePageSize;if end>len(rows){end=len(rows)};r.Rows=append(r.Rows,rows[start:end]...)}
 return r
}
