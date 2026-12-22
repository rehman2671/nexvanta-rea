\set ON_ERROR_STOP on
-- Run only in restored synthetic CI cluster after explicit role reconciliation.
DO $$
BEGIN
    IF (SELECT max(version) FROM nexvanta.schema_version)<>19 THEN RAISE EXCEPTION 'schema version mismatch'; END IF;
    IF EXISTS(SELECT 1 FROM nexvanta.telemetry_inbox i LEFT JOIN nexvanta.telemetry_job j USING(tenant_id,receipt_id) WHERE j.receipt_id IS NULL) THEN RAISE EXCEPTION 'lost job'; END IF;
    IF EXISTS(SELECT 1 FROM nexvanta.telemetry_job WHERE status IN ('pending','leased')) THEN RAISE EXCEPTION 'unexpected outstanding fixture job'; END IF;
    IF (SELECT count(*) FROM nexvanta.telemetry_inbox WHERE tenant_id='00000000-0000-0000-0000-000000000701')<>256 THEN RAISE EXCEPTION 'load receipts missing'; END IF;
    IF (SELECT count(*) FROM nexvanta.telemetry_projection WHERE tenant_id='00000000-0000-0000-0000-000000000701')<>32 THEN RAISE EXCEPTION 'projections missing'; END IF;
END $$;
SELECT encode(c.fingerprint,'hex') AS fp,i.stream AS stream,i.submission_id AS sid,i.collected_at AS collected,encode(i.payload,'hex') AS payload,i.receipt_id AS rid
FROM nexvanta.telemetry_inbox i JOIN nexvanta.endpoint_certificate c USING(tenant_id,device_id)
WHERE i.tenant_id='00000000-0000-0000-0000-000000000701' AND c.enabled
ORDER BY i.receipt_id LIMIT 1 \gset
SET SESSION AUTHORIZATION nx_test_ingest;
SELECT (duplicate AND receipt_id=:'rid'::uuid) AS replay_ok
FROM nexvanta.accept_authenticated_telemetry(decode(:'fp','hex'),:'stream',:'sid'::uuid,:'collected'::timestamptz,decode(:'payload','hex')) \gset
\if :replay_ok
\else
  \echo Restored receipt replay failed
  SELECT 1/0;
\endif
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_worker;
DO $$
BEGIN
    IF EXISTS(SELECT 1 FROM nexvanta.claim_telemetry()) THEN RAISE EXCEPTION 'duplicate replay enqueued job'; END IF;
    IF (SELECT pending+leased FROM nexvanta.worker_stats())<>0 THEN RAISE EXCEPTION 'outstanding queue'; END IF;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_manager;
DO $$
BEGIN
    IF nexvanta.session_tenant() IS NOT NULL OR EXISTS(SELECT 1 FROM nexvanta.endpoint) THEN RAISE EXCEPTION 'revoked manager regained access'; END IF;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_technician;
DO $$
BEGIN
    IF (SELECT count(*) FROM nexvanta.endpoint)<>2 OR EXISTS(SELECT 1 FROM nexvanta.telemetry_projection) THEN RAISE EXCEPTION 'tenant isolation failed after restore'; END IF;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_viewer;
DO $$
BEGIN
    IF (SELECT count(*) FROM nexvanta.endpoint)<>1 OR (SELECT count(*) FROM nexvanta.telemetry_projection)<>1 THEN RAISE EXCEPTION 'viewer binding lost'; END IF;
    BEGIN
        PERFORM payload FROM nexvanta.telemetry_inbox;
        RAISE EXCEPTION 'raw payload read allowed';
    EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
RESET SESSION AUTHORIZATION;

-- Restored diagnostic function grants, source scope and raw-read restriction.
SET SESSION AUTHORIZATION nx_test_diagnostics;
DO $$
BEGIN
 IF (SELECT count(*) FROM nexvanta.diagnostic_evidence('00000000-0000-0000-0000-000000000701','00000000-0000-0000-0000-000000000720','synthetic') WHERE stream='performance' AND payload IS NOT NULL)<>1 THEN
  RAISE EXCEPTION 'restored diagnostic evidence missing';
 END IF;
 BEGIN
  PERFORM payload FROM nexvanta.telemetry_inbox;
  RAISE EXCEPTION 'restored diagnostic raw table access allowed';
 EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_viewer;
DO $$
BEGIN
 BEGIN
  PERFORM nexvanta.diagnostic_evidence(NULL,NULL,'native');
  RAISE EXCEPTION 'tenant viewer diagnostic function access allowed';
 EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
RESET SESSION AUTHORIZATION;

SET SESSION AUTHORIZATION nx_test_diagnostics;
DO $$
BEGIN
 IF NOT EXISTS(SELECT 1 FROM nexvanta.diagnostic_performance_history(
 '00000000-0000-0000-0000-000000000701','00000000-0000-0000-0000-000000000720','synthetic_fixture',statement_timestamp()) WHERE kind='recent' AND receipt_id IS NOT NULL) THEN
  RAISE EXCEPTION 'restored history missing';
 END IF;
 BEGIN
  PERFORM cpu FROM nexvanta.performance_sample;
  RAISE EXCEPTION 'direct history access allowed';
 EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
RESET SESSION AUTHORIZATION;

SET SESSION AUTHORIZATION nx_test_diagnostics;
DO $$
BEGIN
 IF NOT EXISTS(SELECT 1 FROM nexvanta.diagnostic_evidence(
 '00000000-0000-0000-0000-000000000701','00000000-0000-0000-0000-000000000720','synthetic') WHERE stream='performance') THEN
  RAISE EXCEPTION 'restored diagnostic evidence missing';
 END IF;
 IF EXISTS(SELECT 1 FROM nexvanta.diagnostic_change_history(NULL,NULL,'drivers','synthetic_fixture',NULL)) THEN
  RAISE EXCEPTION 'unbound history unexpectedly returned data';
 END IF;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_viewer;
DO $$
BEGIN
 BEGIN
  PERFORM nexvanta.diagnostic_change_history(NULL,NULL,'drivers','synthetic_fixture',NULL);
  RAISE EXCEPTION 'tenant viewer change history access allowed';
 EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
RESET SESSION AUTHORIZATION;

DO $$
BEGIN
 IF (SELECT count(*) FROM nexvanta.warning_incident)<>4 OR (SELECT count(*) FROM nexvanta.warning_outbox)<>4 OR (SELECT count(*) FROM nexvanta.diagnostic_report)<>1 THEN
  RAISE EXCEPTION 'restored diagnostic state mismatch';
 END IF;
END $$;
SET SESSION AUTHORIZATION nx_test_diagnostics;
DO $$ BEGIN
 BEGIN
  PERFORM nexvanta.claim_diagnostic();
  RAISE EXCEPTION 'read-only role gained evaluator access';
 EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_evaluator;
DO $$ BEGIN
 IF NOT pg_has_role(session_user,'nexvanta_diagnostics','MEMBER') OR NOT has_function_privilege(session_user,'nexvanta.claim_diagnostic()','EXECUTE') THEN RAISE EXCEPTION 'restored evaluator grants missing'; END IF;
END $$;
RESET SESSION AUTHORIZATION;

DO $$
BEGIN
 IF (SELECT count(*) FROM nexvanta.warning_workflow_audit)<>4 OR
 (SELECT count(*) FROM nexvanta.warning_incident WHERE stage='awaiting_reassessment' AND revision=4)<>1 THEN
  RAISE EXCEPTION 'restored warning workflow mismatch';
 END IF;
END $$;
SET SESSION AUTHORIZATION nx_test_manager;
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM nexvanta.review_diagnostic_queue(NULL,NULL)) OR EXISTS(SELECT 1 FROM nexvanta.warning_workflow_audit) THEN RAISE EXCEPTION 'revoked manager gained access'; END IF;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_viewer;
DO $$ BEGIN
 BEGIN
  PERFORM nexvanta.review_diagnostic_queue(NULL,NULL);
  RAISE EXCEPTION 'viewer gained incident queue access';
 EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_evaluator;
DO $$ BEGIN
 IF NOT has_function_privilege(session_user,'nexvanta.refresh_diagnostics()','EXECUTE') THEN RAISE EXCEPTION 'refresh grant missing'; END IF;
END $$;
RESET SESSION AUTHORIZATION;

DO $$ BEGIN
 IF (SELECT count(*) FROM nexvanta.warning_delivery WHERE status='delivered')<>3 OR
 (SELECT count(*) FROM nexvanta.warning_delivery WHERE status='exhausted')<>1 OR
 (SELECT count(*) FROM nexvanta.warning_delivery WHERE status='suppressed')<>2 OR
 (SELECT count(*) FROM nexvanta.warning_delivery_attempt)<>7 THEN RAISE EXCEPTION 'restored delivery ledger mismatch'; END IF;
END $$;
SET SESSION AUTHORIZATION nx_test_notifier;
DO $$ BEGIN
 IF NOT has_function_privilege(session_user,'nexvanta.claim_warning_delivery()','EXECUTE') THEN RAISE EXCEPTION 'restored notifier grant missing'; END IF;
 BEGIN
  PERFORM delivery_id FROM nexvanta.warning_delivery;
  RAISE EXCEPTION 'notifier direct delivery read allowed';
 EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_manager;
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM nexvanta.review_warning_deliveries('00000000-0000-0000-0000-000000000083')) THEN RAISE EXCEPTION 'revoked manager delivery access'; END IF;
END $$;
RESET SESSION AUTHORIZATION;

DO $$ BEGIN
 IF (SELECT count(*) FROM nexvanta.advisory_bundle_revision)<>7 OR (SELECT max(revision) FROM nexvanta.advisory_bundle_revision)<>3 THEN RAISE EXCEPTION 'restored advisory ledger mismatch'; END IF;
END $$;
SET SESSION AUTHORIZATION nx_test_advisory_publisher;
DO $$ BEGIN
 IF NOT has_function_privilege(session_user,'nexvanta.publish_advisory_bundle(uuid,text,int,text,bytea)','EXECUTE') THEN RAISE EXCEPTION 'publisher grant missing'; END IF;
 BEGIN
  PERFORM bundle FROM nexvanta.advisory_bundle_revision;
  RAISE EXCEPTION 'publisher direct bundle read allowed';
 EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_diagnostics;
DO $$ BEGIN
 IF has_function_privilege(session_user,'nexvanta.publish_advisory_bundle(uuid,text,int,text,bytea)','EXECUTE') THEN RAISE EXCEPTION 'diagnostics gained publication grant'; END IF;
END $$;
RESET SESSION AUTHORIZATION;

SET SESSION AUTHORIZATION nx_test_diagnostics;
DO $$ BEGIN
 IF (SELECT count(*) FROM nexvanta.advisory_cohort_evidence(NULL,'synthetic') WHERE kind='empty_or_unknown' AND payload IS NULL)<>1 THEN RAISE EXCEPTION 'restored cohort boundary mismatch'; END IF;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_advisory_publisher;
DO $$ BEGIN
 IF has_function_privilege(session_user,'nexvanta.advisory_cohort_evidence(uuid,text)','EXECUTE') THEN RAISE EXCEPTION 'publisher gained cohort access'; END IF;
END $$;
RESET SESSION AUTHORIZATION;

DO $$ BEGIN
 IF (SELECT count(*) FROM nexvanta.security_incident)<>2 OR
 (SELECT count(*) FROM nexvanta.security_report WHERE report->>'status'='device_disabled')<>1 OR
 (SELECT count(*) FROM nexvanta.security_catalog_head)<>4 THEN RAISE EXCEPTION 'restored security assessment mismatch'; END IF;
END $$;
SET SESSION AUTHORIZATION nx_test_diagnostics;
DO $$ BEGIN
 IF has_function_privilege(session_user,'nexvanta.claim_security_review()','EXECUTE') THEN RAISE EXCEPTION 'diagnostics gained security claim grant'; END IF;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_evaluator;
DO $$ BEGIN
 IF NOT has_function_privilege(session_user,'nexvanta.claim_security_review()','EXECUTE') THEN RAISE EXCEPTION 'security claim grant missing'; END IF;
 BEGIN
  PERFORM cve FROM nexvanta.security_incident;
  RAISE EXCEPTION 'evaluator direct incident access allowed';
 EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
RESET SESSION AUTHORIZATION;

DO $$ BEGIN
 IF (SELECT count(*) FROM nexvanta.security_maintenance_audit)<>5 OR
 (SELECT count(*) FROM nexvanta.security_maintenance_audit WHERE action='record_action' AND baseline_receipt IS NOT NULL AND baseline_catalog_revision=2)<>1 OR
 (SELECT count(*) FROM nexvanta.security_incident WHERE stage='awaiting_reassessment' AND revision=4)<>1 THEN RAISE EXCEPTION 'restored security maintenance mismatch'; END IF;
END $$;
SET SESSION AUTHORIZATION nx_test_manager;
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM nexvanta.review_security_queue(NULL,NULL)) OR EXISTS(SELECT 1 FROM nexvanta.security_maintenance_audit) THEN RAISE EXCEPTION 'revoked manager security access'; END IF;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_viewer;
DO $$ BEGIN
 BEGIN
  PERFORM nexvanta.review_security_queue(NULL,NULL);
  RAISE EXCEPTION 'viewer security access';
 EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_evaluator;
DO $$ BEGIN
 IF NOT has_function_privilege(session_user,'nexvanta.refresh_security_reviews()','EXECUTE') THEN RAISE EXCEPTION 'security refresh grant missing'; END IF;
END $$;
RESET SESSION AUTHORIZATION;

DO $$ BEGIN
 IF (SELECT count(*) FROM nexvanta.warning_workflow_audit WHERE action='record_action' AND baseline_receipt IS NOT NULL AND baseline_generation IS NOT NULL)<>1
 OR (SELECT count(*) FROM nexvanta.warning_incident WHERE stage='awaiting_reassessment' AND action_receipt IS NOT NULL)<>1 THEN RAISE EXCEPTION 'restored reliability maintenance baseline mismatch'; END IF;
END $$;
SET SESSION AUTHORIZATION nx_test_diagnostics;
DO $$ BEGIN
 IF NOT has_function_privilege(session_user,'nexvanta.warning_action_baselines(uuid,uuid,text)','EXECUTE') OR EXISTS(SELECT 1 FROM nexvanta.warning_action_baselines(NULL,NULL,'synthetic')) THEN RAISE EXCEPTION 'maintenance baseline reader mismatch'; END IF;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_manager;
DO $$ BEGIN
 IF has_function_privilege(session_user,'nexvanta.warning_action_baselines(uuid,uuid,text)','EXECUTE') THEN RAISE EXCEPTION 'manager gained internal baseline reader'; END IF;
END $$;
RESET SESSION AUTHORIZATION;

DO $$ BEGIN
 IF (SELECT count(*) FROM nexvanta.security_outbox)<>2 OR
 (SELECT count(*) FROM nexvanta.security_delivery WHERE status='delivered')<>2 OR
 (SELECT count(*) FROM nexvanta.security_delivery WHERE status='suppressed')<>2 OR
 (SELECT count(*) FROM nexvanta.security_delivery_attempt)<>3 THEN RAISE EXCEPTION 'restored security delivery mismatch'; END IF;
END $$;
SET SESSION AUTHORIZATION nx_test_notifier;
DO $$ BEGIN
 IF NOT has_function_privilege(session_user,'nexvanta.claim_security_delivery()','EXECUTE') THEN RAISE EXCEPTION 'security delivery grant missing'; END IF;
 BEGIN
  PERFORM delivery_id FROM nexvanta.security_delivery;
  RAISE EXCEPTION 'notifier direct security delivery access';
 EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_evaluator;
DO $$ BEGIN
 IF has_function_privilege(session_user,'nexvanta.claim_security_delivery()','EXECUTE') THEN RAISE EXCEPTION 'evaluator gained notification grant'; END IF;
END $$;
RESET SESSION AUTHORIZATION;

DO $$ BEGIN
 IF (SELECT count(*) FROM nexvanta.security_action_observation)<>2 OR
 (SELECT count(*) FROM nexvanta.security_action_observation WHERE outcome='potential_match_persists')<>1 OR
 (SELECT count(*) FROM nexvanta.security_action_observation WHERE outcome='no_current_match_unverified' AND catalog_revision=2)<>1 OR
 EXISTS(SELECT 1 FROM nexvanta.warning_action_observation) THEN RAISE EXCEPTION 'restored historical observation mismatch'; END IF;
END $$;
SET SESSION AUTHORIZATION nx_test_manager;
DO $$ BEGIN
 IF NOT has_function_privilege(session_user,'nexvanta.review_incident_knowledge(uuid,text,text,text)','EXECUTE') OR
 EXISTS(SELECT 1 FROM nexvanta.review_incident_knowledge('00000000-0000-0000-0000-000000000083','reliability','synthetic','EW-RESTART')) THEN RAISE EXCEPTION 'revoked manager historical access'; END IF;
 BEGIN
  PERFORM outcome FROM nexvanta.security_action_observation;
  RAISE EXCEPTION 'manager direct observation access';
 EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_viewer;
DO $$ BEGIN
 IF has_function_privilege(session_user,'nexvanta.review_incident_knowledge(uuid,text,text,text)','EXECUTE') THEN RAISE EXCEPTION 'viewer historical access'; END IF;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_evaluator;
DO $$ BEGIN
 IF has_function_privilege(session_user,'nexvanta.review_incident_knowledge(uuid,text,text,text)','EXECUTE') THEN RAISE EXCEPTION 'evaluator gained manager history grant'; END IF;
END $$;
RESET SESSION AUTHORIZATION;

SET SESSION AUTHORIZATION nx_test_manager;
DO $$ BEGIN
 IF NOT has_function_privilege(session_user,'nexvanta.review_peer_issues(uuid,text,text,text)','EXECUTE') OR
 EXISTS(SELECT 1 FROM nexvanta.review_peer_issues('00000000-0000-0000-0000-000000000083','reliability','synthetic','EW-RESTART')) THEN RAISE EXCEPTION 'revoked manager peer access'; END IF;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_viewer;
DO $$ BEGIN
 IF has_function_privilege(session_user,'nexvanta.review_peer_issues(uuid,text,text,text)','EXECUTE') THEN RAISE EXCEPTION 'viewer peer access'; END IF;
END $$;
RESET SESSION AUTHORIZATION;
SET SESSION AUTHORIZATION nx_test_evaluator;
DO $$ BEGIN
 IF has_function_privilege(session_user,'nexvanta.review_peer_issues(uuid,text,text,text)','EXECUTE') THEN RAISE EXCEPTION 'evaluator gained tenant peer grant'; END IF;
END $$;
RESET SESSION AUTHORIZATION;
