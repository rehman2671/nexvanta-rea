package restartknowledge

import "time"

const FindingRecordLimit = 8

// TechnicianFinding is an operator assertion with server-captured snapshot
// context. It is not proof the operator inspected every referenced record.
type TechnicianFinding struct {
 Kind string `json:"kind"`
 Source string `json:"source_class"`
 Stream string `json:"stream,omitempty"`
 CollectedAt *time.Time `json:"collected_at,omitempty"`
 Records []uint64 `json:"record_ids,omitempty"`
 SampleAt *time.Time `json:"sample_at,omitempty"`
}

func FindingStream(rule,kind string) string {
 switch rule {
 case "EW-CPU","EW-RAM":if kind=="resource_evidence_reviewed"{return "performance"}
 case "EW-RESTART":if kind=="restart_evidence_reviewed"{return "system"}
 case "EW-APP":if kind=="application_evidence_reviewed"{return "application"}
 default:return ""
 }
 if kind=="evidence_gap_reported"{return "gap"}
 return ""
}

// ValidFinding also validates persisted history. Nil represents legacy actions.
func ValidFinding(f *TechnicianFinding,rule,source,action string,at time.Time) bool {
 if f==nil{return true}
 if action!="record_action"||at.IsZero()||f.Source!=source||(source!="native"&&source!="synthetic"){return false}
 stream:=FindingStream(rule,f.Kind)
 if stream==""{return false}
 if stream=="gap"{return f.Stream==""&&f.CollectedAt==nil&&len(f.Records)==0&&f.SampleAt==nil}
 if f.Stream!=stream||f.CollectedAt==nil||f.CollectedAt.IsZero()||f.CollectedAt.After(at){return false}
 if stream=="performance"{return len(f.Records)==0&&f.SampleAt!=nil&&!f.SampleAt.IsZero()&&!f.SampleAt.After(*f.CollectedAt)&&!f.SampleAt.Before(f.CollectedAt.Add(-30*time.Minute))}
 if f.SampleAt!=nil||len(f.Records)==0||len(f.Records)>FindingRecordLimit{return false}
 seen:=map[uint64]bool{}
 for _,id:=range f.Records{if id==0||seen[id]{return false};seen[id]=true}
 return true
}
