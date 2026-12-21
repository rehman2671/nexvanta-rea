package hardwarecorrelation

import "time"

const MaxSignals = 256

type Signal struct {
 Source string `json:"source_class"`
 Kind string `json:"kind"`
 At time.Time `json:"at"`
 Ref uint64 `json:"reference"`
 Boot uint64 `json:"linked_boot_record,omitempty"`
 Detail string `json:"detail"`
}
type Finding struct {
 Code string `json:"code"`
 Source string `json:"source_class"`
 Priority string `json:"review_priority"`
 Evidence [2]Signal `json:"evidence"`
 GapSeconds int64 `json:"gap_seconds"`
 NextCheck string `json:"next_check"`
}
type Report struct {
 Status string `json:"status"`
 Findings []Finding `json:"findings"`
 Limitation string `json:"limitation"`
}
type rule struct { code,a,b,priority,next string; gap time.Duration; bootLink bool }
var rules = []rule{
 {"storage_provider_and_io_markers","storage_provider","storage_event","priority_review","Verify backups, identify the affected storage path and compare approved diagnostics; the provider row and event may refer to different disks.",30*time.Minute,false},
 {"thermal_and_cpu_pressure","thermal_zone","cpu_pressure","review","Review cooling, workload and independent component temperatures; simultaneous observations do not prove thermal throttling.",5*time.Minute,false},
 {"whea_and_unexpected_boot","whea_event","unexpected_boot","priority_review","Review authorized WHEA error details and crash evidence; the linked boot observation is not failure onset.",30*time.Minute,true},
}
func eligible(s Signal,now time.Time)bool{
 if (s.Source!="native"&&s.Source!="synthetic")||s.Ref==0||s.At.IsZero()||s.At.After(now)||len(s.Detail)>128{return false}
 age:=now.Sub(s.At)
 switch s.Kind{
 case "storage_provider","thermal_zone","cpu_pressure":return age<=15*time.Minute&&s.Boot==0
 case "storage_event":return age<=24*time.Hour&&s.Boot==0
 case "whea_event":return age<=24*time.Hour&&s.Boot!=0
 case "unexpected_boot":return age<=24*time.Hour&&s.Boot==s.Ref
 }
 return false
}
func gap(a,b time.Time)time.Duration{if a.After(b){return a.Sub(b)};return b.Sub(a)}
// At most one closest pair per rule and source. Deterministic tie breaking
// prefers the newer first observation, then the lower references.
func better(a,b Signal,oldA,oldB Signal)bool{
 g,h:=gap(a.At,b.At),gap(oldA.At,oldB.At)
 if g!=h{return g<h}
 if !a.At.Equal(oldA.At){return a.At.After(oldA.At)}
 if a.Ref!=oldA.Ref{return a.Ref<oldA.Ref}
 if b.Ref!=oldB.Ref{return b.Ref<oldB.Ref}
 return b.At.After(oldB.At)
}
func Evaluate(now time.Time,signals []Signal)Report{
 r:=Report{Status:"evidence_unavailable",Findings:[]Finding{},Limitation:"Review priorities only, not failure probabilities or confirmed causes. Source labels are assertions. Sensor ordinals are snapshot-local. Temporal proximity does not establish component identity, causation or future failure; no automatic remediation."}
 if now.IsZero()||len(signals)>MaxSignals{return r}
 valid:=[]Signal{}
 for _,s:=range signals{if eligible(s,now){valid=append(valid,s)}}
 if len(valid)==0{return r}
 r.Status="no_supported_pair"
 for _,source:=range []string{"native","synthetic"}{
  for _,rule:=range rules{
   var bestA,bestB Signal
   for _,a:=range valid{
    if a.Source!=source||a.Kind!=rule.a{continue}
    for _,b:=range valid{
     if b.Source!=source||b.Kind!=rule.b||gap(a.At,b.At)>rule.gap{continue}
     if rule.bootLink&&(a.Boot!=b.Ref||a.Ref==b.Ref||!a.At.Before(b.At)){continue}
     if bestA.Ref==0||better(a,b,bestA,bestB){bestA,bestB=a,b}
    }
   }
   if bestA.Ref!=0{r.Findings=append(r.Findings,Finding{rule.code,source,rule.priority,[2]Signal{bestA,bestB},int64(gap(bestA.At,bestB.At)/time.Second),rule.next})}
  }
 }
 if len(r.Findings)>0{r.Status="correlated_review_findings"}
 return r
}
