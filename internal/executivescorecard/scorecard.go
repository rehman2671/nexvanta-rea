package executivescorecard

import (
 "sort"
 "strings"
)

const Limit=128

type Metric struct {
 Scope string `json:"scope"`
 Source string `json:"source"`
 Key string `json:"key"`
 Unit string `json:"unit"`
 Count *int `json:"count"`
 Status string `json:"status"`
 Priority int `json:"review_priority"`
 Path string `json:"detail_path"`
}
type Report struct {
 Status string `json:"status"`
 Metrics []Metric `json:"metrics"`
 Review []Metric `json:"review"`
}
// Keep distinct units and source classes separate. Zero is an observed count,
// not an all-clear; unavailable data has no numeric value.
func Build(in []Metric)Report{
 bad:=Report{Status:"invalid_projection",Metrics:[]Metric{},Review:[]Metric{}}
 if len(in)>Limit{return bad}
 out:=Report{Status:"review_summary",Metrics:[]Metric{},Review:[]Metric{}}
 seen:=map[[3]string]bool{}
 for _,m:=range in{
  k:=[3]string{m.Scope,m.Source,m.Key}
  if m.Scope==""||m.Source==""||m.Key==""||seen[k]||m.Priority<0||m.Priority>3||!strings.HasPrefix(m.Path,"/lab/"){return bad};seen[k]=true
  switch m.Unit{case "devices","incident records","tasks","objectives","cases","CVE groups","notices","stream observations":default:return bad}
  switch m.Status{case "observed","partial":if m.Count==nil||*m.Count<0{return bad};n:=*m.Count;m.Count=&n
  case "unavailable":if m.Count!=nil{return bad}
  default:return bad}
  out.Metrics=append(out.Metrics,m)
  if m.Priority>0&&(m.Status!="observed"||*m.Count>0){out.Review=append(out.Review,m)}
 }
 less:=func(a,b Metric)bool{if a.Scope!=b.Scope{return a.Scope<b.Scope};if a.Source!=b.Source{return a.Source<b.Source};return a.Key<b.Key}
 sort.Slice(out.Metrics,func(i,j int)bool{return less(out.Metrics[i],out.Metrics[j])})
 sort.Slice(out.Review,func(i,j int)bool{a,b:=out.Review[i],out.Review[j];if a.Priority!=b.Priority{return a.Priority<b.Priority};return less(a,b)})
 return out
}
