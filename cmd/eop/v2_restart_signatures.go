package main

import (
 "context"
 "database/sql"
 "errors"
 "time"

 "eop.local/s1lab/internal/restartknowledge"
)

// V2RestartSignatureReview reconstructs a baseline from a retained receipt,
// rather than inventing historical stop codes from a newer projection.
type V2RestartSignatureReview struct {
 Revision int `json:"action_revision"`
 Status string `json:"status"`
 Baseline []RestartBaselineSignature `json:"baseline_signatures"`
 Matches []RestartBaselineSignature `json:"matching_observations"`
 Limitation string `json:"limitation"`
}

func readV2RestartSignatures(ctx context.Context,tx *sql.Tx,tenant,class string,d Device,now time.Time,refs []V2EvidenceReference,maintenance []V2MaintenanceReassessment,r *RestartInvestigationReport)(*V2RestartSignatureReview,error){
 if d.Disabled{return nil,nil}
 var action *V2MaintenanceReassessment
 for i:=range maintenance{if maintenance[i].Rule=="EW-RESTART"{action=&maintenance[i];break}}
 if action==nil{return nil,nil}
 out:=&V2RestartSignatureReview{Revision:action.Revision,Status:"contract_unavailable",Baseline:[]RestartBaselineSignature{},Matches:[]RestartBaselineSignature{},
 Limitation:"Optional schema-19 lab receipt reconstruction for one active audited restart action. Numeric stop-code equality is not a verified recurrence, cause, or repair outcome. No raw historical payload in this report; no historical backfill or tenant-user raw access."}
 var available bool
 if e:=tx.QueryRowContext(ctx,"SELECT to_regprocedure('nexvanta.warning_restart_baseline_evidence(uuid,uuid,text)') IS NOT NULL").Scan(&available);e!=nil{return nil,errors.New("restart baseline capability check failed")}
 if !available{return out,nil}
 out.Status="baseline_unavailable"
 var rev int;var gen int64;var at time.Time;var base V2EvidenceReference;var payload []byte
 e:=tx.QueryRowContext(ctx,`SELECT revision,action_at,action_generation,receipt_id::text,source,collected_at,accepted_at,payload
 FROM nexvanta.warning_restart_baseline_evidence($1::uuid,$2::uuid,$3::text)`,tenant,d.ID,class).Scan(&rev,&at,&gen,&base.ReceiptID,&base.Source,&base.CollectedAt,&base.AcceptedAt,&payload)
 if e==sql.ErrNoRows{return out,nil};if e!=nil{return nil,errors.New("restart baseline evidence unavailable")}
 expected:=restartknowledge.ActionIdentity{Revision:action.Revision,Generation:action.ActionGeneration,At:action.ActionAt,Receipt:action.BaselineReceipt}
 actual:=restartknowledge.ActionIdentity{Revision:rev,Generation:gen,At:at,Receipt:base.ReceiptID}
 if !uuidRE.MatchString(base.ReceiptID)||!restartknowledge.SameActionBaseline(expected,actual,base.CollectedAt,base.AcceptedAt,now){return nil,errors.New("restart baseline scope mismatch")}
 base.Stream="system";base.Coverage="bounded"
 historical:=Device{ID:d.ID}
 if e=applyV2Evidence(&historical,class,base,payload);e!=nil{return nil,e}
 baseline:=captureRestartActionBaseline(historical,MaintenanceTask{Opening:EarlyWarningSignal{Rule:"EW-RESTART",SourceClass:class}},at)
 if baseline==nil{return out,nil}
 out.Baseline=baseline.Signatures
 out.Status="awaiting_eligible_comparison"
 if action.Outcome!="signal_persists"&&action.Outcome!="no_current_signal_unverified" {out.Status=action.Outcome;return out,nil}
 for _,current:=range refs{
  if current.Stream!="system"{continue}
  if current.Source!=evidenceSource("system",class)||current.ReceiptID!=action.CurrentReceipt||d.Reliability==nil||
  !d.Reliability.Snapshot.CollectedAt.Equal(current.CollectedAt)||!d.Reliability.ReceivedAt.Equal(current.AcceptedAt){return nil,errors.New("restart current receipt mismatch")}
  if !restartknowledge.EligibleActionComparison(action.Outcome,base.ReceiptID,current.ReceiptID,at,base.CollectedAt,base.AcceptedAt,current.CollectedAt,current.AcceptedAt,now){out.Status="comparison_unavailable";return out,nil}
  // V2 uses the audited action time, not a fabricated review timestamp.
  out.Status,out.Matches=compareRestartActionBaseline(d,r,baseline,at,now)
  return out,nil
 }
 return out,nil
}
