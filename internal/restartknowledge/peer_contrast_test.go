package restartknowledge

import (
 "fmt"
 "testing"
)

func TestPeerConfigurationContrast(t *testing.T){
 a:=SoftwareRegistration{"Editor","Vendor","1"};b:=SoftwareRegistration{"Other","Vendor","2"};c:=SoftwareRegistration{"Zero","Vendor","3"}
 profile:=ResourceProfile{8,16,256};different:=ResourceProfile{4,16,256}
 target:=PeerSignatureInput{Device:"t",Source:"native",Codes:[]uint32{159,292},Configuration:&PeerConfiguration{Inventory:&profile,Software:[]SoftwareRegistration{c,b,a}}}
 peers:=[]PeerSignatureInput{
  {Device:"m",Source:"native",Codes:[]uint32{159,159},Configuration:&PeerConfiguration{Inventory:&profile,Software:[]SoftwareRegistration{a,a}}},
  {Device:"o",Source:"native",Codes:[]uint32{292},Configuration:&PeerConfiguration{Inventory:&different,Software:[]SoftwareRegistration{b}}},
  {Device:"missing",Source:"native",Codes:[]uint32{159}},
  {Device:"empty",Source:"native"},
  {Device:"foreign",Source:"synthetic",Codes:[]uint32{159},Configuration:target.Configuration},
 }
 r:=ComparePeerSignatures(target,peers,1)
 x:=r.Groups[0];v:=x.Contrast
 if v.Status!="descriptive_comparison_available"||v.MatchingPeers!=2||v.OtherPeers!=2||x.Configuration.InventoryCompared!=1||v.Other.InventoryCompared!=1||v.Other.SameProfile!=0||v.Other.SoftwareCompared!=1||len(v.Registrations)!=3||v.RegistrationTotal!=3{t.Fatal(v)}
 if v.Registrations[0].SoftwareRegistration!=a||v.Registrations[0].Matching!=1||v.Registrations[0].Other!=0||v.Registrations[1].Other!=1||v.Registrations[2].Matching!=0||v.Registrations[2].Other!=0{t.Fatal(v.Registrations)}
 y:=r.Groups[1].Contrast
 if y.MatchingPeers!=1||y.OtherPeers!=3||y.Registrations[0].Matching!=0||y.Registrations[0].Other!=1{t.Fatal(y)}
 for _,tc:=range []struct{name string;target *PeerConfiguration;matching,other []*PeerConfiguration;want string;rows int}{
  {"no other",target.Configuration,[]*PeerConfiguration{target.Configuration},nil,"insufficient_cohorts",0},
  {"no matching",target.Configuration,nil,[]*PeerConfiguration{target.Configuration},"insufficient_cohorts",0},
  {"missing target",nil,[]*PeerConfiguration{target.Configuration},[]*PeerConfiguration{target.Configuration},"insufficient_comparable_configuration",0},
  {"missing peer",target.Configuration,[]*PeerConfiguration{target.Configuration},[]*PeerConfiguration{nil},"insufficient_comparable_configuration",0},
  {"inventory only",target.Configuration,[]*PeerConfiguration{{Inventory:&profile}},[]*PeerConfiguration{{Inventory:&different}},"descriptive_comparison_available",0},
  {"software only",target.Configuration,[]*PeerConfiguration{{Software:[]SoftwareRegistration{a}}},[]*PeerConfiguration{{Software:[]SoftwareRegistration{b}}},"descriptive_comparison_available",3},
 }{t.Run(tc.name,func(t *testing.T){x:=compareCohorts(tc.target,tc.matching,tc.other,compareConfiguration(tc.target,tc.matching));if x.Status!=tc.want||len(x.Registrations)!=tc.rows||x.Registrations==nil{t.Fatal(x)}})}
}

func TestRegistrationContrastLimit(t *testing.T){
 rows:=[]SoftwareRegistration{};for i:=12;i>=1;i--{rows=append(rows,SoftwareRegistration{fmt.Sprintf("App %02d",i),"Vendor","1"})}
 target:=&PeerConfiguration{Software:rows}
 matching:=[]*PeerConfiguration{{Software:rows[:1]}}
 other:=[]*PeerConfiguration{{Software:rows[11:]}}
 v:=compareCohorts(target,matching,other,compareConfiguration(target,matching))
 if !v.RegistrationTruncated||v.RegistrationTotal!=12||len(v.Registrations)!=10||v.Registrations[0].Name!="App 01"||v.Registrations[0].Other!=1||v.Registrations[9].Name!="App 10"||rows[0].Name!="App 12"{t.Fatal(v)}
}
