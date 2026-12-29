package restartknowledge

import (
 "regexp"
 "sort"
 "strings"
)

const SharedSoftwareLimit = 10

type ResourceProfile struct {
 CPUs int
 RAM uint64
 Volume uint64
}

type SoftwareRegistration struct {
 Name string `json:"name"`
 Publisher string `json:"publisher"`
 Version string `json:"version"`
}

// All supplied snapshots must be fresh, same-source and validated by the
// caller. Nil inventory/software denotes unavailable; driver aliases are
// endpoint-local and are deliberately never compared across devices.
type PeerConfiguration struct {
 Inventory *ResourceProfile
 Software []SoftwareRegistration
 DriverAvailable bool
}

type SharedRegistration struct {
 SoftwareRegistration
 Peers int `json:"matching_peers"`
}

type ConfigurationContext struct {
 TargetInventoryAvailable bool `json:"target_inventory_available"`
 InventoryCompared int `json:"inventory_compared_peers"`
 SameCPUs int `json:"same_visible_cpu_count"`
 SameRAM int `json:"same_visible_ram_bytes"`
 SameVolume int `json:"same_caller_visible_volume_bytes"`
 SameProfile int `json:"same_resource_profile"`
 TargetSoftwareAvailable bool `json:"target_software_available"`
 SoftwareCompared int `json:"software_compared_peers"`
 PeersSharingSoftware int `json:"peers_sharing_registration"`
 SharedTotal int `json:"shared_registration_total"`
 SharedTruncated bool `json:"shared_registration_truncated"`
 Shared []SharedRegistration `json:"shared_registrations"`
 TargetDriverAvailable bool `json:"target_driver_available"`
 DriverEligiblePeers int `json:"driver_eligible_peers"`
 Limitation string `json:"limitation"`
}

var configLabel=regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._()+,&-]{0,79}$`)
var configVersion=regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._()+-]{0,39}$`)

func validProfile(p *ResourceProfile)bool{return p!=nil&&p.CPUs>=1&&p.CPUs<=65536&&p.RAM>0&&p.Volume>0}
func registrationSet(rows []SoftwareRegistration)map[SoftwareRegistration]bool{
 if len(rows)==0||len(rows)>100{return nil}
 out:=map[SoftwareRegistration]bool{}
 for _,v:=range rows{
  if !configLabel.MatchString(v.Name)||!configLabel.MatchString(v.Publisher)||!configVersion.MatchString(v.Version)||strings.TrimSpace(v.Name)!=v.Name||strings.TrimSpace(v.Publisher)!=v.Publisher||strings.TrimSpace(v.Version)!=v.Version{return nil}
  out[v]=true
 }
 return out
}

// Called only with distinct same-source peers in one numeric-code cohort.
// Compare current snapshots, not configurations at failure onset.
func compareConfiguration(target *PeerConfiguration,peers []*PeerConfiguration) ConfigurationContext{
 out:=ConfigurationContext{Shared:[]SharedRegistration{},Limitation:"Current eligible snapshots only, not configuration at failure onset. Resource equality is not hardware model identity. Exact machine-wide software registration tuples are not verified installations. Only target registrations with observed matches are shown. Driver coverage only: INF aliases are endpoint-local. Within-cohort descriptive counts only; no common-cause inference."}
 if target==nil{target=&PeerConfiguration{}}
 out.TargetInventoryAvailable=validProfile(target.Inventory)
 registrations:=registrationSet(target.Software)
 out.TargetSoftwareAvailable=registrations!=nil
 out.TargetDriverAvailable=target.DriverAvailable
 counts:=map[SoftwareRegistration]int{}
 for _,p:=range peers{
  if p==nil{continue}
  if p.DriverAvailable{out.DriverEligiblePeers++}
  if out.TargetInventoryAvailable&&validProfile(p.Inventory){
   out.InventoryCompared++
   if p.Inventory.CPUs==target.Inventory.CPUs{out.SameCPUs++}
   if p.Inventory.RAM==target.Inventory.RAM{out.SameRAM++}
   if p.Inventory.Volume==target.Inventory.Volume{out.SameVolume++}
   if *p.Inventory==*target.Inventory{out.SameProfile++}
  }
  if !out.TargetSoftwareAvailable{continue}
  set:=registrationSet(p.Software);if set==nil{continue}
  out.SoftwareCompared++;matched:=false
  for v:=range set{if registrations[v]{counts[v]++;matched=true}}
  if matched{out.PeersSharingSoftware++}
 }
 for v,n:=range counts{out.Shared=append(out.Shared,SharedRegistration{v,n})}
 sort.Slice(out.Shared,func(i,j int)bool{a,b:=out.Shared[i],out.Shared[j];if a.Peers!=b.Peers{return a.Peers>b.Peers};if a.Name!=b.Name{return a.Name<b.Name};if a.Publisher!=b.Publisher{return a.Publisher<b.Publisher};return a.Version<b.Version})
 out.SharedTotal=len(out.Shared)
 if out.SharedTotal>SharedSoftwareLimit{out.SharedTruncated=true;out.Shared=out.Shared[:SharedSoftwareLimit]}
 return out
}
