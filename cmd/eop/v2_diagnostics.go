package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "net/url"
 "os"
 "strconv"
 "time"

 "eop.local/s1lab/internal/telemetry"
 _ "github.com/lib/pq"
)

type V2EvidenceReference struct {
 Stream string `json:"stream"`
 Source string `json:"source"`
 Coverage string `json:"coverage"`
 ReceiptID string `json:"receipt_id"`
 CollectedAt time.Time `json:"collected_at"`
 AcceptedAt time.Time `json:"accepted_at"`
}
type V2DiagnosticReport struct {
 TenantID string `json:"tenant_id"`
 SourceClass string `json:"source_class"`
 Changes []V2ChangeReview `json:"configuration_changes"`
 PerformanceHistory V2PerformanceHistory `json:"performance_history"`
 Evidence []V2EvidenceReference `json:"evidence"`
 Diagnostics UnifiedDiagnosticReport `json:"diagnostics"`
 Maintenance []V2MaintenanceReassessment `json:"maintenance_reassessment"`
 RestartSignatures *V2RestartSignatureReview `json:"restart_signature_review,omitempty"`
 EarlyWarnings EarlyWarningReport `json:"early_warnings"`
 Limitation string `json:"limitation"`
}
func diagnosticDBAllowed(ctx context.Context,db *sql.DB) error {
 var allowed bool
 e:=db.QueryRowContext(ctx,`SELECT current_user=session_user AND NOT(r.rolsuper OR r.rolcreaterole OR r.rolcreatedb OR r.rolreplication OR r.rolbypassrls)
 AND pg_has_role(session_user,'nexvanta_diagnostics','MEMBER')
 AND NOT pg_has_role(session_user,'nexvanta_executor','MEMBER')
 AND NOT pg_has_role(session_user,'nexvanta_notifier','MEMBER')
 AND NOT pg_has_role(session_user,'nexvanta_advisory_publisher','MEMBER')
 AND NOT pg_has_role(session_user,'nexvanta_ingest','MEMBER')
 AND NOT pg_has_role(session_user,'nexvanta_worker','MEMBER')
 AND NOT pg_has_role(session_user,'nexvanta_manager','MEMBER')
 AND NOT pg_has_role(session_user,'nexvanta_technician','MEMBER')
 AND NOT pg_has_role(session_user,'nexvanta_viewer','MEMBER')
 FROM pg_catalog.pg_roles r WHERE r.rolname=session_user`).Scan(&allowed)
 if e!=nil || !allowed{return errors.New("dedicated diagnostic service login required")}
 var version int
 if e=db.QueryRowContext(ctx,"SELECT max(version) FROM nexvanta.schema_version").Scan(&version);e!=nil || version!=19{return errors.New("expected schema version 19")}
 return nil
}

func evidenceSource(stream,class string)string{
 if class=="synthetic"{return sourceFixture}
 return map[string]string{"performance":performanceWindows,"system":sourceWindows,"application":sourceApplication,"inventory":inventoryWindows,"drivers":driverWindows,"software":softwareWindows}[stream]
}

// Revalidate bytes and metadata on read. Use original collection and acceptance
// times, never evaluation time as an observation. No source mixing or inference
// of health from absent/truncated observations.
func applyV2Evidence(d *Device,class string,r V2EvidenceReference,b []byte)error{
 if r.Source!=evidenceSource(r.Stream,class) || !uuidRE.MatchString(r.ReceiptID) || r.AcceptedAt.IsZero() || r.CollectedAt.IsZero() || telemetry.ValidateStream(r.Stream,b,r.CollectedAt)!=nil{return errors.New("invalid diagnostic evidence")}
 at,received:=r.CollectedAt,r.AcceptedAt
 coverage:="observed"
 switch r.Stream{
 case "performance":
  var p PerformanceSnapshot
  if json.Unmarshal(b,&p)!=nil || d.Performance!=nil || p.Source!=r.Source{return errors.New("invalid performance projection")}
  p.DeviceID=d.ID;p.CollectedAt=at;d.Performance=&StoredPerformance{Snapshot:p,ReceivedAt:received}
 case "system":
  var p ReliabilitySnapshot
  if json.Unmarshal(b,&p)!=nil || d.Reliability!=nil || p.Source!=r.Source{return errors.New("invalid system projection")}
  p.DeviceID=d.ID;p.CollectedAt=at;d.Reliability=&StoredReliability{Snapshot:p,ReceivedAt:received}
  coverage="bounded";if p.Truncated{coverage="truncated"}
 case "application":
  var p ApplicationSnapshot
  if json.Unmarshal(b,&p)!=nil || d.Application!=nil || p.Source!=r.Source{return errors.New("invalid application projection")}
  p.DeviceID=d.ID;p.CollectedAt=at;d.Application=&StoredApplication{Snapshot:p,ReceivedAt:received}
  coverage="bounded";if p.Truncated{coverage="truncated"}
 case "inventory":
  var p InventorySnapshot
  if json.Unmarshal(b,&p)!=nil || d.Inventory!=nil || p.Source!=r.Source{return errors.New("invalid inventory projection")}
  p.DeviceID=d.ID;p.CollectedAt=at;d.Inventory=&StoredInventory{Snapshot:p,ReceivedAt:received}
 case "drivers":
  var p DriverSnapshot
  if json.Unmarshal(b,&p)!=nil || d.Drivers!=nil || p.Source!=r.Source{return errors.New("invalid driver projection")}
  p.DeviceID=d.ID;p.CollectedAt=at;d.Drivers=&StoredDrivers{Snapshot:p,ReceivedAt:received}
  coverage="incomplete";if p.Complete{coverage="complete"}
 case "software":
  var p SoftwareSnapshot
  if json.Unmarshal(b,&p)!=nil || d.Software!=nil || p.Source!=r.Source{return errors.New("invalid software projection")}
  p.DeviceID=d.ID;p.CollectedAt=at;d.Software=&StoredSoftware{Snapshot:p,ReceivedAt:received}
  coverage="incomplete";if p.Complete{coverage="complete"}
 default:return errors.New("unknown diagnostic stream")
 }
 if coverage!=r.Coverage{return errors.New("projection coverage mismatch")}
 return nil
}

func readV2Diagnostics(ctx context.Context,db *sql.DB,tenant,device,class string)(V2DiagnosticReport,error){
 var out V2DiagnosticReport
 if !uuidRE.MatchString(tenant)||!uuidRE.MatchString(device)||(class!="native"&&class!="synthetic"){return out,errors.New("invalid diagnostic scope")}
 if e:=diagnosticDBAllowed(ctx,db);e!=nil{return out,e}
 tx,e:=db.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelRepeatableRead,ReadOnly:true});if e!=nil{return out,errors.New("diagnostic snapshot unavailable")};defer tx.Rollback()
 rows,e:=tx.QueryContext(ctx,`SELECT enabled,as_of,stream,source,coverage,receipt_id::text,collected_at,accepted_at,payload FROM nexvanta.diagnostic_evidence($1::uuid,$2::uuid,$3::text)`,tenant,device,class)
 if e!=nil{return out,errors.New("diagnostic evidence unavailable")}
 defer rows.Close()
 d:=Device{ID:device}
 refs:=[]V2EvidenceReference{}
 var now time.Time
 n:=0
 for rows.Next(){
  n++
  var enabled bool;var stamp time.Time
  var stream,source,coverage,receipt sql.NullString
  var collected,accepted sql.NullTime
  var payload []byte
  if e=rows.Scan(&enabled,&stamp,&stream,&source,&coverage,&receipt,&collected,&accepted,&payload);e!=nil{return out,errors.New("invalid diagnostic row")}
  if n==1{now=stamp;d.Disabled=!enabled}
  if n>6 || !stamp.Equal(now) || d.Disabled==enabled || stamp.IsZero(){return out,errors.New("inconsistent diagnostic scope")}
  if !stream.Valid{
   if n!=1 || source.Valid || coverage.Valid || receipt.Valid || collected.Valid || accepted.Valid || payload!=nil{return out,errors.New("invalid empty diagnostic row")}
   continue
  }
  if d.Disabled || !source.Valid || !coverage.Valid || !receipt.Valid || !collected.Valid || !accepted.Valid{return out,errors.New("invalid diagnostic projection")}
  r:=V2EvidenceReference{Stream:stream.String,Source:source.String,Coverage:coverage.String,ReceiptID:receipt.String,CollectedAt:collected.Time,AcceptedAt:accepted.Time}
  if e=applyV2Evidence(&d,class,r,payload);e!=nil{return out,e}
  refs=append(refs,r)
 }
 if rows.Err()!=nil{return out,errors.New("diagnostic read failed")}
 if n==0{return out,errors.New("endpoint unavailable")}
 if e=rows.Close();e!=nil{return out,errors.New("diagnostic read failed")}
 history,e:=readV2History(ctx,tx,tenant,&d,now);if e!=nil{return out,e}
 changes,e:=readV2Changes(ctx,tx,tenant,class,&d,now,refs);if e!=nil{return out,e}
 early:=makeEarlyWarningReport(d,now)
 maintenance,e:=readV2Maintenance(ctx,tx,tenant,class,d,now,early,refs);if e!=nil{return out,e}
 restartSignatures,e:=readV2RestartSignatures(ctx,tx,tenant,class,d,now,refs,maintenance,makeUnifiedDiagnostics(d,now).RestartInvestigation);if e!=nil{return out,e}
 if e=tx.Commit();e!=nil{return out,errors.New("diagnostic snapshot unavailable")}
 out=V2DiagnosticReport{TenantID:tenant,SourceClass:class,Changes:changes,PerformanceHistory:history,Evidence:refs,Diagnostics:makeUnifiedDiagnostics(d,now),EarlyWarnings:early,Maintenance:maintenance,RestartSignatures:restartSignatures,Limitation:"Read-only latest validated snapshot per stream and asserted source. Original collection/acceptance times preserved. Bounded same-source performance history supports conditional trend estimates; conflict or uncertain precision suppresses performance review. Adjacent inventory differences are context, not installation time or cause. Maintenance reassessment reuses S6 full observation windows; no incident or notification writes by this reader. Root cause remains unknown; missing or incomplete evidence is not health."}
 return out,nil
}

// Explicit local lab operator command; not a tenant-facing API.
func openV2DiagnosticDB()(*sql.DB,error){
 raw:=os.Getenv("NEXVANTA_LAB_DB_DSN")
 u,e:=url.Parse(raw)
 if e!=nil || u.Scheme!="postgres" || u.Hostname()!="127.0.0.1" || u.User==nil || u.Fragment!="" || u.Path!="/nexvanta_test"{return nil,errors.New("disposable loopback DB required")}
 p,e:=strconv.Atoi(u.Port());if e!=nil || p<1024 || p>65535{return nil,errors.New("invalid lab DB port")}
 q,e:=url.ParseQuery(u.RawQuery);if e!=nil || len(q)!=2 || len(q["sslmode"])!=1 || q.Get("sslmode")!="disable" || len(q["connect_timeout"])!=1 || q.Get("connect_timeout")!="3"{return nil,errors.New("invalid lab DB parameters")}
 db,e:=sql.Open("postgres",raw);if e!=nil{return nil,errors.New("database unavailable")}
 db.SetMaxOpenConns(1)
 return db,nil
}

func diagnosticsV2Lab(tenant,device,class string)error{
 db,e:=openV2DiagnosticDB();if e!=nil{return e};defer db.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 report,e:=readV2Diagnostics(ctx,db,tenant,device,class);if e!=nil{return e}
 return json.NewEncoder(os.Stdout).Encode(report)
}
