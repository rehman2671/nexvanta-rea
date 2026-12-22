package diagnosticsession

import (
 "errors"
 "strings"
 "time"
 "unicode"
 "unicode/utf8"
)

const MaxSessions=12
const MaxCaptures=6
const MaxNotes=8
const MaxFacts=48
const MaxChecks=12
const MaxCaptureBytes=32768
const MaxNoteBytes=512

type Fact struct {
 Reference string `json:"reference"`
 SourceClass string `json:"source_class"`
 Statement string `json:"statement"`
}
type Capture struct {
 At time.Time `json:"at"`
 Status string `json:"status"`
 Answer string `json:"answer"`
 Facts []Fact `json:"facts"`
 Checks []string `json:"next_checks"`
 Limitation string `json:"limitation"`
}
type Note struct {
 At time.Time `json:"at"`
 Text string `json:"text"`
}
type Session struct {
 ID uint64 `json:"id"`
 Revision uint64 `json:"revision"`
 Scope string `json:"scope"`
 CreatedAt time.Time `json:"created_at"`
 UpdatedAt time.Time `json:"updated_at"`
 ClosedAt *time.Time `json:"closed_at,omitempty"`
 Captures []Capture `json:"captures"`
 CaptureEvicted uint64 `json:"capture_evicted"`
 Notes []Note `json:"notes"`
 Case *Case `json:"case,omitempty"`
}
type Ledger struct {
 Sequence uint64 `json:"sequence"`
 Evicted uint64 `json:"evicted"`
 Sessions []Session `json:"sessions"`
}
type Change struct {
 ExpectedRevision uint64 `json:"expected_revision"`
 Action string `json:"action"`
 Note string `json:"note"`
}
func Question(scope string)(string,bool){
 switch scope{
 case "all":return "platform summary",true
 case "persistence":return "persistence investigation",true
 case "ingestion":return "ingestion investigation",true
 case "notification_worker":return "notification investigation",true
 case "security_sla_worker":return "security sla investigation",true
 case "hardware_sla_worker":return "hardware sla investigation",true
 case "backlog_worker":return "backlog investigation",true
 }
 return "",false
}
func validText(s string,max int)bool{
 if !utf8.ValidString(s)||len(s)>max||strings.TrimSpace(s)==""{return false}
 for _,r:=range s{if unicode.IsControl(r){return false}}
 return true
}
func validCapture(c Capture,now time.Time)bool{
 if c.At.IsZero()||c.At.After(now)||(c.Status!="answered"&&c.Status!="evidence_unavailable")||len(c.Facts)>MaxFacts||len(c.Checks)>MaxChecks||!validText(c.Answer,2048)||!validText(c.Limitation,2048){return false}
 size:=len(c.Answer)+len(c.Limitation)
 for _,f:=range c.Facts{
  if !strings.HasPrefix(f.Reference,"/lab/")||!validText(f.Reference,128)||!validText(f.SourceClass,64)||!validText(f.Statement,2048){return false}
  size+=len(f.Reference)+len(f.SourceClass)+len(f.Statement)
 }
 for _,x:=range c.Checks{if !validText(x,2048){return false};size+=len(x)}
 return size<=MaxCaptureBytes
}
func Validate(l Ledger,now time.Time)bool{
 if now.IsZero()||len(l.Sessions)>MaxSessions||uint64(len(l.Sessions))>l.Sequence||l.Sequence-uint64(len(l.Sessions))!=l.Evicted{return false}
 var lastID uint64
 activeCases:=map[uint64]bool{}
 for _,s:=range l.Sessions{
  if s.ID==0||s.ID<=lastID||s.ID>l.Sequence||s.CreatedAt.IsZero()||s.UpdatedAt.Before(s.CreatedAt)||s.UpdatedAt.After(now)||len(s.Captures)==0||len(s.Captures)>MaxCaptures||len(s.Notes)>MaxNotes{return false};lastID=s.ID
  if _,ok:=Question(s.Scope);!ok{return false}
  count:=uint64(len(s.Captures)+len(s.Notes))
  if !validCase(s){return false}
  if s.Case!=nil{count+=uint64(1+len(s.Case.Assessments)+len(s.Case.Owners)+len(s.Case.Escalations)+len(s.Case.Notices)+len(s.Case.Responsibility));if s.ClosedAt==nil{if activeCases[s.Case.Link.IncidentID]{return false};activeCases[s.Case.Link.IncidentID]=true}}
  if s.ClosedAt!=nil{if !s.ClosedAt.Equal(s.UpdatedAt){return false};count++}
  if s.CaptureEvicted>^uint64(0)-count||s.Revision!=s.CaptureEvicted+count||(s.CaptureEvicted>0&&len(s.Captures)!=MaxCaptures){return false}
  var last time.Time
  for _,c:=range s.Captures{if !validCapture(c,now)||c.At.Before(s.CreatedAt)||c.At.After(s.UpdatedAt)||(!last.IsZero()&&!c.At.After(last)){return false};last=c.At}
  if s.CaptureEvicted==0&&!s.Captures[0].At.Equal(s.CreatedAt){return false}
  last=time.Time{}
  for _,n:=range s.Notes{if !validText(n.Text,MaxNoteBytes)||n.At.Before(s.CreatedAt)||n.At.After(s.UpdatedAt)||(!last.IsZero()&&!n.At.After(last)){return false};last=n.At}
 }
 return true
}
func copyCapture(c Capture)Capture{c.Facts=append([]Fact{},c.Facts...);c.Checks=append([]string{},c.Checks...);return c}
func Open(l Ledger,scope string,c Capture)(Ledger,Session,error){
 if !Validate(l,c.At)||!validCapture(c,c.At)||l.Sequence==^uint64(0){return l,Session{},errors.New("invalid session evidence")}
 if _,ok:=Question(scope);!ok{return l,Session{},errors.New("invalid scope")}
 next:=l;next.Sessions=append([]Session{},l.Sessions...)
 if len(next.Sessions)==MaxSessions{
  i:=-1
  for j,s:=range next.Sessions{if s.ClosedAt!=nil&&(i<0||s.ClosedAt.Before(*next.Sessions[i].ClosedAt)){i=j}}
  if i<0{return l,Session{},errors.New("active session capacity exhausted")}
  next.Sessions=append(next.Sessions[:i],next.Sessions[i+1:]...);next.Evicted++
 }
 next.Sequence++
 s:=Session{ID:next.Sequence,Revision:1,Scope:scope,CreatedAt:c.At,UpdatedAt:c.At,Captures:[]Capture{copyCapture(c)},Notes:[]Note{}}
 next.Sessions=append(next.Sessions,s);return next,s,nil
}
// Follow-up captures are supplied by the local assistant, never by clients.
func Apply(l Ledger,id uint64,in Change,c *Capture,now time.Time)(Ledger,Session,error){
 reject:=func()(Ledger,Session,error){return l,Session{},errors.New("session transition rejected")}
 if !Validate(l,now){return reject()}
 next:=l;next.Sessions=append([]Session{},l.Sessions...)
 for i,s:=range next.Sessions{
  if s.ID!=id{continue}
  if s.ClosedAt!=nil||s.Revision!=in.ExpectedRevision||s.Revision==^uint64(0)||!now.After(s.UpdatedAt){return reject()}
  switch in.Action{
  case "capture":
   if in.Note!=""||c==nil||!c.At.Equal(now)||!validCapture(*c,now){return reject()}
   s.Captures=append([]Capture{},s.Captures...)
   if len(s.Captures)==MaxCaptures{s.Captures=s.Captures[1:];s.CaptureEvicted++}
   s.Captures=append(s.Captures,copyCapture(*c))
  case "note":
   if c!=nil||!validText(in.Note,MaxNoteBytes)||len(s.Notes)>=MaxNotes{return reject()}
   s.Notes=append(append([]Note{},s.Notes...),Note{now,in.Note})
  case "close":
   if c!=nil||in.Note!=""{return reject()};stamp:=now;s.ClosedAt=&stamp
  default:return reject()
  }
  s.UpdatedAt=now;s.Revision++;next.Sessions[i]=s;return next,s,nil
 }
 return reject()
}
type Comparison struct{
 Status string `json:"status"`
 PreviousAt *time.Time `json:"previous_at,omitempty"`
 LatestAt *time.Time `json:"latest_at,omitempty"`
 Added []Fact `json:"added_facts"`
 Removed []Fact `json:"removed_facts"`
 Unchanged int `json:"unchanged_facts"`
 Limitation string `json:"limitation"`
}
// Exact fact multiset comparison. Timestamp/counter text can change without a
// new incident. A missing row may be caused by coverage or response limits.
func Compare(s Session)Comparison{
 v:=Comparison{Status:"insufficient_captures",Added:[]Fact{},Removed:[]Fact{},Limitation:"Exact retained fact text comparison only. Added or removed rows do not prove onset, resolution or causation; coverage and bounded output may differ. Session closure is not incident closure."}
 if len(s.Captures)<2{return v}
 a,b:=s.Captures[len(s.Captures)-2],s.Captures[len(s.Captures)-1]
 v.Status="compared";v.PreviousAt=&a.At;v.LatestAt=&b.At
 counts:=map[Fact]int{}
 for _,f:=range a.Facts{counts[f]++}
 for _,f:=range b.Facts{if counts[f]>0{counts[f]--;v.Unchanged++}else{v.Added=append(v.Added,f)}}
 for _,f:=range a.Facts{if counts[f]>0{v.Removed=append(v.Removed,f);counts[f]--}}
 return v
}
