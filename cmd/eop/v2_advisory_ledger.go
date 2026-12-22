package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "io"
 "os"
 "strconv"
 "time"
)

type storedAdvisoryBundle struct {
 Revision int
 PublishedAt time.Time
 SHA string
 Raw []byte
}
type v2BundleReader interface {
 QueryRowContext(context.Context,string,...any)*sql.Row
}
func loadV2Bundle(ctx context.Context,q v2BundleReader,tenant,source string)(storedAdvisoryBundle,error){
 var v storedAdvisoryBundle
 e:=q.QueryRowContext(ctx,"SELECT revision,published_at,bundle_sha256,bundle FROM nexvanta.read_advisory_bundle($1::uuid,$2)",tenant,source).Scan(&v.Revision,&v.PublishedAt,&v.SHA,&v.Raw)
 if e==sql.ErrNoRows{return v,nil}
 if e!=nil || v.Revision<1 || v.Revision>32 || v.PublishedAt.IsZero() || len(v.Raw)>v2BundleMax || digest(v.Raw)!=v.SHA{return storedAdvisoryBundle{},errors.New("stored advisory bundle unavailable")}
 return v,nil
}
func advisoryPublisherAllowed(ctx context.Context,db *sql.DB)error{
 var ok bool
 e:=db.QueryRowContext(ctx,`SELECT current_user=session_user AND NOT(r.rolsuper OR r.rolcreaterole OR r.rolcreatedb OR r.rolreplication OR r.rolbypassrls)
 AND pg_has_role(session_user,'nexvanta_advisory_publisher','MEMBER')
 AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_roles g WHERE g.rolname IN ('nexvanta_executor','nexvanta_ingest','nexvanta_worker','nexvanta_diagnostics','nexvanta_evaluator','nexvanta_notifier','nexvanta_manager','nexvanta_technician','nexvanta_viewer') AND pg_has_role(session_user,g.oid,'MEMBER'))
 FROM pg_catalog.pg_roles r WHERE r.rolname=session_user`).Scan(&ok)
 if e!=nil || !ok{return errors.New("dedicated advisory publisher login required")}
 var version int
 if e=db.QueryRowContext(ctx,"SELECT max(version) FROM nexvanta.schema_version").Scan(&version);e!=nil || version!=19{return errors.New("expected schema version 19")}
 return nil
}
func validateV2Publication(next V2AdvisoryBundle,prior storedAdvisoryBundle,now time.Time)error{
 c,m:=next.Catalog,next.Mapping
 s:=State{AdvisoryCatalogs:map[string]AdvisoryCatalog{c.Source:c},AdvisoryMappings:map[string]AdvisoryMappingSet{c.Source:m},AdvisoryRisk:map[string]AdvisoryRiskSet{}}
 if next.Risk!=nil{s.AdvisoryRisk[c.Source]=*next.Risk}
 if advisoryMappingState(s,c.Source,now)!="ready" || (next.Risk!=nil && advisoryRiskState(s,c.Source,now)!="ready"){return errors.New("catalog or review not ready")}
 if prior.Revision==0{
  if c.Revision!=1 || m.Revision!=1 || (next.Risk!=nil && next.Risk.Revision!=1){return errors.New("initial component revisions must be one")}
  return nil
 }
 old,e:=decodeV2AdvisoryBundle(prior.Raw);if e!=nil{return e}
 if old.Catalog.Source!=c.Source || c.Revision!=old.Catalog.Revision+1 || m.Revision!=old.Mapping.Revision+1 ||
 !c.AsOf.After(old.Catalog.AsOf) || c.ImportedAt.Before(old.Catalog.ImportedAt) || m.ReviewedAt.Before(old.Mapping.ReviewedAt){return errors.New("nonmonotonic review revision")}
 if old.Risk!=nil {
  if next.Risk==nil || next.Risk.Revision!=old.Risk.Revision+1 || next.Risk.ReviewedAt.Before(old.Risk.ReviewedAt){return errors.New("risk review revision must advance; use empty records to withdraw")}
 }else if next.Risk!=nil && next.Risk.Revision!=1{return errors.New("initial risk revision must be one")}
 // Preserve existing known-record modification-time checks against immediate prior.
 oldState:=State{AdvisoryCatalogs:map[string]AdvisoryCatalog{c.Source:old.Catalog}}
 if _,status:=applyAdvisoryImport(oldState,AdvisoryImport{ExpectedRevision:old.Catalog.Revision,Source:c.Source,AsOf:c.AsOf,Advisories:c.Advisories},c.ImportedAt);status!=200{return errors.New("advisory record regression")}
 return nil
}
func publishV2Bundle(ctx context.Context,db *sql.DB,tenant string,expected int,raw []byte)(bool,error){
 if !uuidRE.MatchString(tenant) || expected<0 || expected>=32{return false,errors.New("invalid publication scope")}
 b,e:=decodeV2AdvisoryBundle(raw);if e!=nil{return false,e}
 if e=advisoryPublisherAllowed(ctx,db);e!=nil{return false,e}
 prior,e:=loadV2Bundle(ctx,db,tenant,b.Catalog.Source);if e!=nil{return false,e}
 if prior.Revision!=expected{return false,nil}
 var now time.Time
 if e=db.QueryRowContext(ctx,"SELECT statement_timestamp()").Scan(&now);e!=nil{return false,errors.New("publication clock unavailable")}
 if e=validateV2Publication(b,prior,now);e!=nil{return false,e}
 var ok bool
 if e=db.QueryRowContext(ctx,"SELECT nexvanta.publish_advisory_bundle($1::uuid,$2,$3,$4,$5::bytea)",tenant,b.Catalog.Source,expected,prior.SHA,raw).Scan(&ok);e!=nil{return false,errors.New("advisory publication unavailable")}
 return ok,nil
}
type V2StoredAdvisoryReview struct {
 Revision int `json:"bundle_revision"`
 PublishedAt time.Time `json:"published_at"`
 Review V2AdvisoryReview `json:"review"`
}
func readStoredV2Advisories(ctx context.Context,db *sql.DB,tenant,device,class string)(V2StoredAdvisoryReview,error){
 var out V2StoredAdvisoryReview
 if !uuidRE.MatchString(tenant)||!uuidRE.MatchString(device)||(class!="native"&&class!="synthetic"){return out,errors.New("invalid advisory scope")}
 if e:=diagnosticDBAllowed(ctx,db);e!=nil{return out,e}
 tx,e:=db.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelRepeatableRead,ReadOnly:true});if e!=nil{return out,errors.New("review snapshot unavailable")};defer tx.Rollback()
 source:=advisoryCurated;if class=="synthetic"{source=sourceFixture}
 v,e:=loadV2Bundle(ctx,tx,tenant,source);if e!=nil{return out,e}
 if v.Revision==0{return out,errors.New("no published advisory bundle")}
 b,e:=decodeV2AdvisoryBundle(v.Raw);if e!=nil{return out,e}
 r,e:=reviewV2AdvisoryEvidence(ctx,tx,tenant,device,class,v.Raw,b);if e!=nil{return out,e}
 if e=tx.Commit();e!=nil{return out,errors.New("review snapshot unavailable")}
 return V2StoredAdvisoryReview{Revision:v.Revision,PublishedAt:v.PublishedAt,Review:r},nil
}
func publishV2AdvisoryLab(tenant,expectedText,path string)error{
 expected,e:=strconv.Atoi(expectedText);if e!=nil{return errors.New("invalid expected revision")}
 f,e:=os.Open(path);if e!=nil{return errors.New("advisory bundle unavailable")};defer f.Close()
 raw,e:=io.ReadAll(io.LimitReader(f,v2BundleMax+1));if e!=nil{return errors.New("advisory bundle read failed")}
 db,e:=openV2DiagnosticDB();if e!=nil{return e};defer db.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 ok,e:=publishV2Bundle(ctx,db,tenant,expected,raw);if e!=nil{return e};if !ok{return errors.New("publication revision conflict")}
 return json.NewEncoder(os.Stdout).Encode(map[string]any{"revision":expected+1,"bundle_sha256":digest(raw)})
}
func storedV2AdvisoryLab(tenant,device,class string)error{
 db,e:=openV2DiagnosticDB();if e!=nil{return e};defer db.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 r,e:=readStoredV2Advisories(ctx,db,tenant,device,class);if e!=nil{return e}
 return json.NewEncoder(os.Stdout).Encode(r)
}
