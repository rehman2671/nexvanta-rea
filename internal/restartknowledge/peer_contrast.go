package restartknowledge

import "sort"

type RegistrationContrast struct {
 SoftwareRegistration
 Matching int `json:"matching_code_peers"`
 Other int `json:"code_not_observed_peers"`
}

type ConfigurationContrast struct {
 Status string `json:"status"`
 MatchingPeers int `json:"matching_code_peers"`
 OtherPeers int `json:"code_not_observed_peers"`
 Other ConfigurationContext `json:"code_not_observed_configuration"`
 RegistrationTotal int `json:"target_registration_total"`
 RegistrationTruncated bool `json:"registration_comparison_truncated"`
 Registrations []RegistrationContrast `json:"registration_comparisons"`
 Limitation string `json:"limitation"`
}

// The two cohorts are disjoint for this code, not healthy versus unhealthy.
// Display target registrations in lexical order independent of observed counts.
func compareCohorts(target *PeerConfiguration, matching, other []*PeerConfiguration, m ConfigurationContext) ConfigurationContrast {
 out:=ConfigurationContrast{Status:"insufficient_cohorts",MatchingPeers:len(matching),OtherPeers:len(other),Other:compareConfiguration(target,other),Registrations:[]RegistrationContrast{},Limitation:"Descriptive counts only, from current eligible snapshots. Code not observed means absent from the bounded eligible dossier, not healthy or a verified negative. Denominators vary by stream. No matched controls, exposure timing, causal inference, risk score or driver identity comparison."}
 if len(matching)==0||len(other)==0{return out}
 out.Status="insufficient_comparable_configuration"
 if m.InventoryCompared>0&&out.Other.InventoryCompared>0||m.SoftwareCompared>0&&out.Other.SoftwareCompared>0{out.Status="descriptive_comparison_available"}
 if target==nil||m.SoftwareCompared==0||out.Other.SoftwareCompared==0{return out}
 set:=registrationSet(target.Software)
 if set==nil{return out}
 for v:=range set{out.Registrations=append(out.Registrations,RegistrationContrast{SoftwareRegistration:v})}
 sort.Slice(out.Registrations,func(i,j int)bool{a,b:=out.Registrations[i],out.Registrations[j];if a.Name!=b.Name{return a.Name<b.Name};if a.Publisher!=b.Publisher{return a.Publisher<b.Publisher};return a.Version<b.Version})
 out.RegistrationTotal=len(out.Registrations)
 if len(out.Registrations)>SharedSoftwareLimit{out.RegistrationTruncated=true;out.Registrations=out.Registrations[:SharedSoftwareLimit]}
 for i,cohort:=range [][]*PeerConfiguration{matching,other}{
  for _,p:=range cohort{
   if p==nil{continue};rows:=registrationSet(p.Software);if rows==nil{continue}
   for j:=range out.Registrations{r:=&out.Registrations[j];if rows[r.SoftwareRegistration]{if i==0{r.Matching++}else{r.Other++}}}
  }
 }
 return out
}
