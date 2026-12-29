package restartknowledge

import (
 "encoding/json"
 "fmt"
 "strings"
 "testing"
)

func TestPeerConfiguration(t *testing.T){
 profile:=ResourceProfile{8,16000,100000}
 different:=ResourceProfile{8,32000,100000}
 a:=SoftwareRegistration{"Editor","Vendor","1.2"};b:=SoftwareRegistration{"Editor","Vendor","2.0"};private:=SoftwareRegistration{"Peer private label","Other","1"}
 target:=PeerSignatureInput{Device:"t",Source:"native",Codes:[]uint32{159,292},Configuration:&PeerConfiguration{&profile,[]SoftwareRegistration{a,b},true}}
 peers:=[]PeerSignatureInput{
  {Device:"p1",Source:"native",Codes:[]uint32{159,159},Configuration:&PeerConfiguration{&profile,[]SoftwareRegistration{a,a,private},true}},
  {Device:"p2",Source:"native",Codes:[]uint32{159,292},Configuration:&PeerConfiguration{&different,[]SoftwareRegistration{a,b},false}},
  {Device:"p3",Source:"native",Codes:[]uint32{159}},
  {Device:"p4",Source:"synthetic",Codes:[]uint32{159},Configuration:target.Configuration},
  {Device:"p5",Source:"native",Codes:[]uint32{26},Configuration:target.Configuration},
 }
 r:=ComparePeerSignatures(target,peers,0)
 if r.Status!="matching_numeric_codes_observed"||len(r.Groups)!=2{t.Fatal(r)}
 c:=r.Groups[0].Configuration
 if r.Groups[0].Peers!=3||c.InventoryCompared!=2||c.SameCPUs!=2||c.SameRAM!=1||c.SameVolume!=2||c.SameProfile!=1||c.SoftwareCompared!=2||c.PeersSharingSoftware!=2||c.DriverEligiblePeers!=1||c.SharedTotal!=2||len(c.Shared)!=2||c.Shared[0].SoftwareRegistration!=a||c.Shared[0].Peers!=2||c.Shared[1].Peers!=1{t.Fatal(c)}
 if r.Groups[1].Configuration.InventoryCompared!=1||r.Groups[1].Configuration.SameProfile!=0{t.Fatal(r.Groups[1])}
 raw,e:=json.Marshal(r);if e!=nil||strings.Contains(string(raw),"Peer private label"){t.Fatal(string(raw),e)}
 for _,tc:=range []struct{name string;target,peer *PeerConfiguration;inventory,software,driver int}{
  {"target missing",nil,target.Configuration,0,0,1},
  {"peer missing",target.Configuration,nil,0,0,0},
  {"invalid profile",target.Configuration,&PeerConfiguration{Inventory:&ResourceProfile{0,1,1}},0,0,0},
  {"invalid registration",target.Configuration,&PeerConfiguration{Software:[]SoftwareRegistration{a,{Name:"bad\nvalue",Publisher:"Vendor",Version:"1"}}},0,0,0},
  {"different version",&PeerConfiguration{Software:[]SoftwareRegistration{a}},&PeerConfiguration{Software:[]SoftwareRegistration{b}},0,1,0},
  {"oversized software",target.Configuration,&PeerConfiguration{Software:make([]SoftwareRegistration,101)},0,0,0},
 }{t.Run(tc.name,func(t *testing.T){v:=compareConfiguration(tc.target,[]*PeerConfiguration{tc.peer});if v.InventoryCompared!=tc.inventory||v.SoftwareCompared!=tc.software||v.DriverEligiblePeers!=tc.driver||v.SharedTotal!=0||v.Shared==nil{t.Fatal(v)}})}
}

func TestSharedRegistrationLimit(t *testing.T){
 rows:=[]SoftwareRegistration{}
 for i:=12;i>=1;i--{rows=append(rows,SoftwareRegistration{fmt.Sprintf("App %02d",i),"Vendor","1"})}
 p:=&PeerConfiguration{Software:rows}
 v:=compareConfiguration(p,[]*PeerConfiguration{p})
 if v.SharedTotal!=12||!v.SharedTruncated||len(v.Shared)!=10||v.Shared[0].Name!="App 01"||rows[0].Name!="App 12"{t.Fatal(v)}
}
