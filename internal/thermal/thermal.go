package thermal

import (
 "bytes"
 "encoding/json"
 "errors"
 "fmt"
 "io"
)

const Limit = 16
const MaxBytes = 32768
const NearTripDeciK = 50

// All temperatures are firmware-reported tenths of Kelvin. Null is unknown.
// Zone identities and raw provider objects never leave the collector.
type Reading struct {
 Active *bool `json:"active"`
 Current *uint32 `json:"current_deci_k"`
 Passive *uint32 `json:"passive_deci_k"`
 Critical *uint32 `json:"critical_deci_k"`
}
func Valid(r Reading) bool {
 for _,v:=range []*uint32{r.Current,r.Passive,r.Critical}{if v!=nil&&(*v<2332||*v>4232){return false}}
 return true
}
func(r *Reading)UnmarshalJSON(raw []byte)error{
 d:=json.NewDecoder(bytes.NewReader(raw));tok,e:=d.Token()
 if e!=nil||tok!=json.Delim('{'){return errors.New("thermal object required")}
 var x Reading
 seen:=map[string]bool{}
 for d.More(){
  tok,e=d.Token();k,ok:=tok.(string);if e!=nil||!ok||seen[k]{return errors.New("invalid thermal field")};seen[k]=true
  switch k{case "active":e=d.Decode(&x.Active);case "current_deci_k":e=d.Decode(&x.Current);case "passive_deci_k":e=d.Decode(&x.Passive);case "critical_deci_k":e=d.Decode(&x.Critical);default:return errors.New("unknown thermal field")}
  if e!=nil{return e}
 }
 if _,e=d.Token();e!=nil||len(seen)!=4||d.Decode(new(any))!=io.EOF||!Valid(x){return errors.New("invalid thermal reading")}
 *r=x;return nil
}
func Parse(raw []byte)([]Reading,bool,error){
 if len(raw)>MaxBytes{return nil,false,errors.New("thermal output too large")}
 var rows []Reading
 d:=json.NewDecoder(bytes.NewReader(raw))
 if d.Decode(&rows)!=nil||rows==nil||d.Decode(new(any))!=io.EOF||len(rows)>Limit+1{return nil,false,errors.New("invalid thermal output")}
 truncated:=len(rows)>Limit;if truncated{rows=rows[:Limit]}
 return rows,truncated,nil
}
func Celsius(v *uint32)string{if v==nil{return "unknown"};return fmt.Sprintf("%.1f",float64(*v)/10-273.15)}
type Review struct{
 Ordinal int `json:"snapshot_ordinal"`
 Reading Reading `json:"reading"`
 CurrentC string `json:"current_celsius"`
 PassiveC string `json:"passive_celsius"`
 CriticalC string `json:"critical_celsius"`
 Status string `json:"status"`
 NextCheck string `json:"next_check"`
}
func Evaluate(r Reading,ordinal int)Review{
 x:=Review{Ordinal:ordinal,Reading:r,CurrentC:Celsius(r.Current),PassiveC:Celsius(r.Passive),CriticalC:Celsius(r.Critical),Status:"insufficient_evidence",NextCheck:"Verify supported firmware thermal sensors and authorized cooling diagnostics."}
 if !Valid(r)||r.Active==nil||!*r.Active||r.Current==nil{return x}
 if r.Passive!=nil&&r.Critical!=nil&&*r.Passive>=*r.Critical{x.Status="conflicting_trip_points";return x}
 current:=*r.Current
 switch{
 case r.Critical!=nil&&current>=*r.Critical:
  x.Status="critical_trip_at_or_above";x.NextCheck="Promptly review authorized thermal and cooling evidence; follow device safety guidance. Do not infer shutdown or sensor accuracy."
 case r.Critical!=nil&&*r.Critical-current<=NearTripDeciK:
  x.Status="near_critical_trip";x.NextCheck="Review cooling, airflow and workload; verify firmware trip point and sensor accuracy."
 case r.Passive!=nil&&current>=*r.Passive:
  x.Status="passive_trip_at_or_above";x.NextCheck="Review workload, cooling and independent throttling evidence. This reading does not establish throttling."
 case r.Passive!=nil&&*r.Passive-current<=NearTripDeciK:
  x.Status="near_passive_trip";x.NextCheck="Review cooling and workload before the reported passive threshold is crossed."
 case r.Passive!=nil||r.Critical!=nil:
  x.Status="below_reported_trip_points";x.NextCheck="Continue observation; below a reported threshold does not establish component health."
 }
 return x
}
