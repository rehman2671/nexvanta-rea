-- Optional schema-18 disposable lab contract; not a migration.
-- Read exactly the active, audited restart baseline. No arbitrary receipt
-- input, history scan, tenant-user raw grant, write or schema version change.
BEGIN;
DO $$ BEGIN
 IF (SELECT max(version) FROM nexvanta.schema_version) IS DISTINCT FROM 18 THEN
  RAISE EXCEPTION 'expected schema 18';
 END IF;
END $$;
CREATE FUNCTION nexvanta.warning_restart_baseline_evidence(p_tenant uuid,p_device uuid,p_class text)
RETURNS TABLE(revision int,action_at timestamptz,action_generation bigint,receipt_id uuid,
 source text,collected_at timestamptz,accepted_at timestamptz,payload bytea)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path=pg_catalog,nexvanta,pg_temp AS $$
 SELECT i.revision,i.action_at,i.action_generation,b.receipt_id,
 CASE p_class WHEN 'synthetic' THEN 'synthetic_fixture' ELSE 'windows_system_snapshot' END,
 b.collected_at,b.accepted_at,b.payload
 FROM nexvanta.warning_incident i
 JOIN nexvanta.endpoint e ON (e.tenant_id,e.device_id)=(i.tenant_id,i.device_id)
 JOIN nexvanta.warning_workflow_audit a
 ON (a.tenant_id,a.device_id,a.source_class,a.rule,a.revision)=(i.tenant_id,i.device_id,i.source_class,i.rule,i.revision)
 JOIN nexvanta.telemetry_inbox b ON (b.tenant_id,b.device_id,b.receipt_id)=(i.tenant_id,i.device_id,i.action_receipt)
 JOIN nexvanta.telemetry_job j ON (j.tenant_id,j.receipt_id)=(b.tenant_id,b.receipt_id)
 WHERE i.tenant_id=p_tenant AND i.device_id=p_device AND i.source_class=p_class
 AND p_class IN ('native','synthetic') AND i.rule='EW-RESTART' AND i.stage='awaiting_reassessment'
 AND e.enabled AND a.action='record_action' AND a.baseline_receipt=i.action_receipt
 AND a.baseline_generation=i.action_generation AND a.changed_at=i.action_at
 AND b.stream='system' AND j.status='processed' AND j.outcome='validated_system'
 AND b.collected_at<=b.accepted_at AND b.accepted_at<=i.action_at
 AND (convert_from(b.payload,'UTF8')::jsonb->>'source')=
 CASE p_class WHEN 'synthetic' THEN 'synthetic_fixture' ELSE 'windows_system_snapshot' END
 AND (convert_from(b.payload,'UTF8')::jsonb->'truncated')='false'::jsonb
 LIMIT 1
$$;
GRANT CREATE ON SCHEMA nexvanta TO nexvanta_executor;
ALTER FUNCTION nexvanta.warning_restart_baseline_evidence(uuid,uuid,text) OWNER TO nexvanta_executor;
REVOKE CREATE ON SCHEMA nexvanta FROM nexvanta_executor;
REVOKE ALL ON FUNCTION nexvanta.warning_restart_baseline_evidence(uuid,uuid,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION nexvanta.warning_restart_baseline_evidence(uuid,uuid,text) TO nexvanta_diagnostics;
COMMIT;
