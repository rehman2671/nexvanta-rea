package hardwarecorrelation

import (
 "sort"
)

const FleetLimit=10000
const FleetQueueLimit=100
const FleetSampleLimit=10

type FleetTask struct {
 ID,Code,Source,Stage string
}
type FleetEndpoint struct {
 ID string
 Eligible []string
 Findings []Finding
 Tasks []FleetTask
}
type FleetGroup struct {
 Code string `json:"code"`
 Current int `json:"distinct_current_devices"`
 Retained int `json:"retained_tasks"`
 Sample []string `json:"current_device_sample"`
}
type FleetRow struct {
 DeviceID string `json:"device_id"`
 Priority string `json:"priority"`
 CurrentCodes []string `json:"current_codes"`
 Tasks []FleetTask `json:"retained_tasks"`
}
type FleetSource struct {
 Source string `json:"source_class"`
 Eligible int `json:"devices_with_eligible_context"`
 Current int `json:"distinct_current_devices"`
 HistoricalOnly int `json:"devices_with_tasks_but_no_current_pair"`
 Retained int `json:"retained_tasks"`
 Groups []FleetGroup `json:"groups"`
 Queue []FleetRow `json:"queue"`
 Omitted int `json:"omitted_queue_rows"`
}
type FleetReport struct {
 Status string `json:"status"`
 Current int `json:"distinct_current_devices"`
 EligibleNoCurrent int `json:"eligible_without_current_pair"`
 Unavailable int `json:"no_eligible_context"`
 InvalidTasks int `json:"invalid_or_duplicate_task_rows"`
 Sources []FleetSource `json:"sources"`
}
func validFleetCode(code string)bool{for _,r:=range rules{if r.code==code{return true}};return false}
func validFleetStage(s string)bool{switch s{case "proposed","assigned","investigating","awaiting_reassessment":return true};return false}
func rankFleetPriority(s string)int{switch s{case "priority_review":return 0;case "review":return 1;default:return 2}}

// AggregateFleet takes bounded, prevalidated endpoint report projections.
// No cross-source joining, no writes and no assumption of common cause.
func AggregateFleet(in []FleetEndpoint)FleetReport{
 r:=FleetReport{Status:"review_summary",Sources:[]FleetSource{}}
 if len(in)>FleetLimit{r.Status="scan_limit_exceeded";return r}
 seen:=map[string]bool{}
 for _,d:=range in{if d.ID==""||seen[d.ID]||len(d.Eligible)>2||len(d.Findings)>6||len(d.Tasks)>14{r.Status="invalid_projection";return r};seen[d.ID]=true}
 endpoints:=append([]FleetEndpoint(nil),in...)
 sort.Slice(endpoints,func(i,j int)bool{return endpoints[i].ID<endpoints[j].ID})
 current,eligible:=map[string]bool{},map[string]bool{}
 for _,source:=range []string{"native","synthetic"}{
  s:=FleetSource{Source:source,Groups:[]FleetGroup{},Queue:[]FleetRow{}}
  groups:=map[string]*FleetGroup{}
  group:=func(code string)*FleetGroup{if groups[code]==nil{groups[code]=&FleetGroup{Code:code,Sample:[]string{}}};return groups[code]}
  for _,d:=range endpoints{
   for _,v:=range d.Eligible{if v==source{s.Eligible++;eligible[d.ID]=true;break}}
   row:=FleetRow{DeviceID:d.ID,Priority:"historical_task_review",CurrentCodes:[]string{},Tasks:[]FleetTask{}}
   codes:=map[string]bool{}
   for _,f:=range d.Findings{
    if f.Source!=source||!validFleetCode(f.Code)||codes[f.Code]||(f.Priority!="priority_review"&&f.Priority!="review"){continue}
    codes[f.Code]=true;row.CurrentCodes=append(row.CurrentCodes,f.Code)
    if rankFleetPriority(f.Priority)<rankFleetPriority(row.Priority){row.Priority=f.Priority}
    g:=group(f.Code);g.Current++;if len(g.Sample)<FleetSampleLimit{g.Sample=append(g.Sample,d.ID)}
   }
   taskCodes:=map[string]bool{}
   for _,t:=range d.Tasks{
    if t.Source!=source{continue}
    if t.ID==""||!validFleetCode(t.Code)||!validFleetStage(t.Stage)||taskCodes[t.Code]{r.InvalidTasks++;continue}
    taskCodes[t.Code]=true;row.Tasks=append(row.Tasks,t);group(t.Code).Retained++;s.Retained++
   }
   if len(row.CurrentCodes)>0{current[d.ID]=true;s.Current++}else if len(row.Tasks)>0{s.HistoricalOnly++}
   if len(row.CurrentCodes)+len(row.Tasks)==0{continue}
   sort.Strings(row.CurrentCodes);sort.Slice(row.Tasks,func(i,j int)bool{return row.Tasks[i].Code<row.Tasks[j].Code})
   s.Queue=append(s.Queue,row)
  }
  for _,g:=range groups{s.Groups=append(s.Groups,*g)}
  sort.Slice(s.Groups,func(i,j int)bool{a,b:=s.Groups[i],s.Groups[j];if a.Current!=b.Current{return a.Current>b.Current};return a.Code<b.Code})
  sort.Slice(s.Queue,func(i,j int)bool{a,b:=s.Queue[i],s.Queue[j];if rankFleetPriority(a.Priority)!=rankFleetPriority(b.Priority){return rankFleetPriority(a.Priority)<rankFleetPriority(b.Priority)};if len(a.CurrentCodes)!=len(b.CurrentCodes){return len(a.CurrentCodes)>len(b.CurrentCodes)};return a.DeviceID<b.DeviceID})
  if len(s.Queue)>FleetQueueLimit{s.Omitted=len(s.Queue)-FleetQueueLimit;s.Queue=s.Queue[:FleetQueueLimit]}
  r.Sources=append(r.Sources,s)
 }
 r.Current=len(current)
 for _,d:=range endpoints{if current[d.ID]{continue};if eligible[d.ID]{r.EligibleNoCurrent++}else{r.Unavailable++}}
 return r
}
