-- S8.4.5: bounded peer correlation, no inferred causes or success rates.
BEGIN;
DO $$ BEGIN
 IF (SELECT max(version) FROM nexvanta.schema_version) IS DISTINCT FROM 18 THEN RAISE EXCEPTION 'expected schema 18'; END IF;
END $$;
CREATE FUNCTION nexvanta.review_peer_issues(p_device uuid,p_kind text,p_class text,p_issue text)
RETURNS TABLE(status text,as_of timestamptz,registered_lower_bound int,registered_peers int,disabled_peers int,positive_peers int,recent_without_positive_peers int,unavailable_peers int,historical_incident_peers int,action_recorded_peers int,persistence_observed_peers int,absence_unverified_peers int)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path=pg_catalog,nexvanta,pg_temp AS $$
 WITH scope AS MATERIALIZED (
 SELECT e.tenant_id,e.device_id FROM nexvanta.endpoint e
 WHERE e.tenant_id=nexvanta.session_tenant() AND e.device_id=p_device
 AND nexvanta.session_access() IN ('manager','technician') AND p_class IN ('native','synthetic')
 AND ((p_kind='reliability' AND p_issue IN ('EW-RESTART','EW-APP','EW-CPU','EW-RAM'))
 OR (p_kind='security' AND length(p_issue)<=32 AND p_issue ~ '^CVE-[0-9]{4}-[0-9]{4,}$'))
 ), bounded AS MATERIALIZED (
 SELECT e.tenant_id,e.device_id,e.enabled FROM scope s JOIN nexvanta.endpoint e ON e.tenant_id=s.tenant_id AND e.device_id<>s.device_id
 ORDER BY e.device_id LIMIT 257
 ), tally AS (SELECT count(*)::int AS n FROM bounded), peers AS MATERIALIZED (
 SELECT b.* FROM bounded b CROSS JOIN tally t WHERE t.n<=256
 ), reliability AS (
 SELECT p.device_id,p.enabled,
 CASE WHEN NOT p.enabled THEN 'disabled'
 WHEN w.device_id IS NULL OR nexvanta.diagnostic_review_state(p.enabled,w.generation,w.completed_generation,w.attempts,w.lease_until,r.generation,r.evaluated_at,statement_timestamp())<>'evaluated_recently' THEN 'unavailable'
 WHEN (r.report#>'{early_warnings,current_signals}') @> jsonb_build_array(jsonb_build_object('rule',p_issue,'source_class',p_class)) THEN 'positive'
 WHEN (r.report#>'{early_warnings,coverage}') @> jsonb_build_array(jsonb_build_object('stream',CASE p_issue WHEN 'EW-RESTART' THEN 'system' WHEN 'EW-APP' THEN 'application' ELSE 'performance' END,'status',p_class)) THEN 'recent_without_positive'
 ELSE 'unavailable' END AS current_state,
 EXISTS(SELECT 1 FROM nexvanta.warning_incident i WHERE (i.tenant_id,i.device_id,i.source_class,i.rule)=(p.tenant_id,p.device_id,p_class,p_issue)) AS historical,
 EXISTS(SELECT 1 FROM nexvanta.warning_workflow_audit a WHERE (a.tenant_id,a.device_id,a.source_class,a.rule)=(p.tenant_id,p.device_id,p_class,p_issue) AND a.action='record_action') AS action_recorded,
 EXISTS(SELECT 1 FROM nexvanta.warning_action_observation o WHERE (o.tenant_id,o.device_id,o.source_class,o.rule)=(p.tenant_id,p.device_id,p_class,p_issue) AND o.outcome='signal_persists') AS persisted,
 EXISTS(SELECT 1 FROM nexvanta.warning_action_observation o WHERE (o.tenant_id,o.device_id,o.source_class,o.rule)=(p.tenant_id,p.device_id,p_class,p_issue) AND o.outcome='no_current_signal_unverified') AS absent
 FROM peers p LEFT JOIN nexvanta.diagnostic_work w ON (w.tenant_id,w.device_id,w.source_class)=(p.tenant_id,p.device_id,p_class)
 LEFT JOIN nexvanta.diagnostic_report r ON (r.tenant_id,r.device_id,r.source_class)=(p.tenant_id,p.device_id,p_class)
 WHERE p_kind='reliability'
 ), security AS (
 SELECT p.device_id,p.enabled,
 CASE WHEN NOT p.enabled THEN 'disabled'
 WHEN w.device_id IS NULL OR nexvanta.security_review_state(p.enabled,w.generation,w.completed_generation,h.revision,w.completed_revision,w.attempt_revision,w.attempts,w.lease_until,r.generation,r.catalog_revision,r.evaluated_at,statement_timestamp())<>'evaluated_recently' THEN 'unavailable'
 WHEN r.report->>'status'='potential_matches_observed' AND (r.report->'priorities') @> jsonb_build_array(jsonb_build_object('cve_id',p_issue)) THEN 'positive'
 WHEN r.report->>'status' IN ('potential_matches_observed','no_exact_mapping_match') THEN 'recent_without_positive'
 ELSE 'unavailable' END AS current_state,
 EXISTS(SELECT 1 FROM nexvanta.security_incident i WHERE (i.tenant_id,i.device_id,i.source_class,i.cve)=(p.tenant_id,p.device_id,p_class,p_issue)) AS historical,
 EXISTS(SELECT 1 FROM nexvanta.security_maintenance_audit a WHERE (a.tenant_id,a.device_id,a.source_class,a.cve)=(p.tenant_id,p.device_id,p_class,p_issue) AND a.action='record_action') AS action_recorded,
 EXISTS(SELECT 1 FROM nexvanta.security_action_observation o WHERE (o.tenant_id,o.device_id,o.source_class,o.cve)=(p.tenant_id,p.device_id,p_class,p_issue) AND o.outcome='potential_match_persists') AS persisted,
 EXISTS(SELECT 1 FROM nexvanta.security_action_observation o WHERE (o.tenant_id,o.device_id,o.source_class,o.cve)=(p.tenant_id,p.device_id,p_class,p_issue) AND o.outcome='no_current_match_unverified') AS absent
 FROM peers p LEFT JOIN nexvanta.security_work w ON (w.tenant_id,w.device_id,w.source_class)=(p.tenant_id,p.device_id,p_class)
 LEFT JOIN nexvanta.security_catalog_head h ON h.tenant_id=p.tenant_id AND h.source=CASE p_class WHEN 'native' THEN 'operator_curated' ELSE 'synthetic_fixture' END
 LEFT JOIN nexvanta.security_report r ON (r.tenant_id,r.device_id,r.source_class)=(p.tenant_id,p.device_id,p_class)
 WHERE p_kind='security'
 ), results AS (
 SELECT * FROM reliability UNION ALL SELECT * FROM security
 ), summary AS (
 SELECT count(*)::int AS registered,
 count(*) FILTER(WHERE current_state='disabled')::int AS disabled,
 count(*) FILTER(WHERE current_state='positive')::int AS positive,
 count(*) FILTER(WHERE current_state='recent_without_positive')::int AS without_positive,
 count(*) FILTER(WHERE current_state='unavailable')::int AS unavailable,
 count(*) FILTER(WHERE historical)::int AS historical,
 count(*) FILTER(WHERE action_recorded)::int AS actions,
 count(*) FILTER(WHERE persisted)::int AS persisted,
 count(*) FILTER(WHERE absent)::int AS absent
 FROM results
 )
 SELECT CASE WHEN t.n>256 THEN 'scan_limit_exceeded' ELSE 'bounded_peer_review' END,
 statement_timestamp(),CASE WHEN t.n>256 THEN 257 ELSE t.n END,
 CASE WHEN t.n<=256 THEN a.registered END,CASE WHEN t.n<=256 THEN a.disabled END,CASE WHEN t.n<=256 THEN a.positive END,
 CASE WHEN t.n<=256 THEN a.without_positive END,CASE WHEN t.n<=256 THEN a.unavailable END,
 CASE WHEN t.n<=256 THEN a.historical END,CASE WHEN t.n<=256 THEN a.actions END,
 CASE WHEN t.n<=256 THEN a.persisted END,CASE WHEN t.n<=256 THEN a.absent END
 FROM scope CROSS JOIN tally t CROSS JOIN summary a
$$;
GRANT CREATE ON SCHEMA nexvanta TO nexvanta_executor;
ALTER FUNCTION nexvanta.review_peer_issues(uuid,text,text,text) OWNER TO nexvanta_executor;
REVOKE CREATE ON SCHEMA nexvanta FROM nexvanta_executor;
REVOKE ALL ON FUNCTION nexvanta.review_peer_issues(uuid,text,text,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION nexvanta.review_peer_issues(uuid,text,text,text) TO nexvanta_manager,nexvanta_technician;
INSERT INTO nexvanta.schema_version(version) VALUES(19);
COMMIT;
