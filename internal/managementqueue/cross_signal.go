package managementqueue

import (
 "context"
 "database/sql"
 "errors"
 "net/url"

 "eop.local/s1lab/internal/restartknowledge"
)

type CrossSignalReview struct {
 Device string
 Source string
 Overview restartknowledge.SignalOverview
}

func crossSignalLink(device,source string)string{
 return DashboardPath+"?"+url.Values{"view":{"cross-signal"},"kind":{"reliability"},"device":{device},"source":{source}}.Encode()
}

func makeCrossSignalReview(p IncidentPage,source string)(CrossSignalReview,error){
 if p.Kind!="reliability"||!devicePattern.MatchString(p.Device)||!validIncidentKey("reliability",IncidentCursor{source,"EW-RESTART"})||p.Next!=nil{return CrossSignalReview{},errors.New("invalid cross-signal scope")}
 inputs:=[]restartknowledge.SignalInput{}
 for _,row:=range p.Rows{
  if row.Source!=source{continue}
  inputs=append(inputs,restartknowledge.SignalInput{Issue:row.Issue,State:row.State,Observation:row.Observation})
 }
 overview:=restartknowledge.ReviewSignals(p.Enabled,inputs)
 if overview.Status=="invalid_input"{return CrossSignalReview{},errors.New("invalid signal evidence")}
 return CrossSignalReview{Device:p.Device,Source:source,Overview:overview},nil
}

// ReadCrossSignalReview reuses the authenticated, read-only incident snapshot.
// It does not access raw telemetry or mix native and synthetic evidence.
func ReadCrossSignalReview(ctx context.Context,db *sql.DB,device,source string)(CrossSignalReview,error){
 if !validIncidentKey("reliability",IncidentCursor{source,"EW-RESTART"}){return CrossSignalReview{},errors.New("invalid source")}
 page,e:=ReadIncidents(ctx,db,device,"reliability",nil);if e!=nil{return CrossSignalReview{},e}
 return makeCrossSignalReview(page,source)
}
