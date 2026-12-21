package main

import (
 "time"
 "eop.local/s1lab/internal/hardwarecorrelation"
)

func hardwareSensorClass(source,native string)string{
 switch source{case native:return "native";case sourceFixture:return "synthetic"}
 return ""
}
// Consume only eligible, already validated report evidence. Snapshot ordinals
// identify rows within one report, not components across observations.
func makeHardwareCorrelation(u UnifiedDiagnosticReport,now time.Time)*hardwarecorrelation.Report{
 if u.Status=="device_disabled"{return nil}
 signals:=[]hardwarecorrelation.Signal{}
 add:=func(source,kind string,at time.Time,ref,boot uint64,detail string){
  signals=append(signals,hardwarecorrelation.Signal{Source:source,Kind:kind,At:at,Ref:ref,Boot:boot,Detail:detail})
 }
 if s:=u.StorageHealth;s!=nil&&s.Status=="observations_available"&&!s.Truncated{
  source:=hardwareSensorClass(s.Source,storageHealthSource)
  for _,d:=range s.Disks{
   // Temperature/wear alone is not storage I/O evidence.
   if d.Ordinal>0&&(d.Reading.Health=="warning"||d.Reading.Health=="unhealthy"||(d.Reading.ReadErrors!=nil&&*d.Reading.ReadErrors>0)||(d.Reading.WriteErrors!=nil&&*d.Reading.WriteErrors>0)){
    add(source,"storage_provider",s.CollectedAt,uint64(d.Ordinal),0,d.Status)
   }
  }
 }
 if t:=u.ThermalHealth;t!=nil&&t.Status=="observations_available"&&!t.Truncated{
  source:=hardwareSensorClass(t.Source,thermalSource)
  for _,z:=range t.Zones{
   if z.Ordinal<=0{continue}
   switch z.Status{
   case "near_passive_trip","passive_trip_at_or_above","near_critical_trip","critical_trip_at_or_above":
    add(source,"thermal_zone",t.CollectedAt,uint64(z.Ordinal),0,z.Status)
   }
  }
 }
 if h:=u.HardwareDriver;h!=nil{
  for _,s:=range h.Sources{
   for _,p:=range s.ResourcePressure{
    if p.Metric=="cpu"&&p.Samples>=hardwarePressureMinSamples&&p.To.Sub(p.From)>=hardwarePressureMinSpan{
     // Ref 1 is the sole retained CPU run in this source section.
     add(s.SourceClass,"cpu_pressure",p.To,1,0,"qualifying CPU sample run; end time")
    }
   }
  }
 }
 if h:=u.HardwareEvents;h!=nil&&h.Status=="review_markers_available"{
  // Store only already unique boot associations; do not recompute or
  // guess links. Deduplicate boot evidence by its exact anchor ID.
  bootByID:=map[uint64]RestartBootDossier{}
  if b:=u.RestartInvestigation;b!=nil&&b.SourceClass==h.SourceClass&&len(b.UnassignedRecords)==0{
   for _,x:=range b.Boots{
    if len(x.BootRecords)==1&&(x.Classification=="bugcheck_associated"||x.Classification=="unclean_associated"){bootByID[x.BootRecords[0]]=x}
   }
  }
  used:=map[uint64]bool{}
  for _,g:=range h.Groups{
   for _,e:=range g.Records{
    switch g.Code{
    case "storage_device_error_review","storage_io_review":
     add(h.SourceClass,"storage_event",e.At,e.RecordID,0,g.Code)
    case "whea_18_review","whea_corrected_marker_review":
     // A single corrected marker does not enter the combined review.
     if g.Code!="whea_18_review"&&g.Priority!="repeated_marker_review"{continue}
     for _,link:=range h.BootContext{
      if link.EventRecord!=e.RecordID||len(link.BootRecords)!=1{continue}
      id:=link.BootRecords[0];b,ok:=bootByID[id]
      if !ok||!b.At.Equal(link.BootAt){continue}
      add(h.SourceClass,"whea_event",e.At,e.RecordID,id,g.Code)
      if !used[id]{used[id]=true;add(h.SourceClass,"unexpected_boot",b.At,id,id,b.Classification)}
     }
    }
   }
  }
 }
 r:=hardwarecorrelation.Evaluate(now,signals)
 return &r
}
