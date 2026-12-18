BEGIN;
ALTER TABLE accounts ADD openwebui_user_id text UNIQUE;
ALTER TABLE sessions ADD external_session_id text UNIQUE, ADD last_seen_at timestamptz, ADD expires_at timestamptz;
ALTER TABLE events ADD external_event_id text UNIQUE, ADD session_id int REFERENCES sessions, ADD message_hmac text, ADD metadata jsonb NOT NULL DEFAULT '{}';
CREATE INDEX events_recent ON events(account_id,event_type,id DESC);
CREATE TABLE thresholds(blocked int,normal int,trusted int,CHECK(0<blocked AND blocked<normal AND normal<trusted AND trusted<=100));
INSERT INTO thresholds VALUES(20,40,70);
CREATE OR REPLACE VIEW v_accounts AS SELECT a.id,a.registered_at,a.owner_country,a.email_domain,a.registration_client,a.registration_ip,a.registration_ip_provider,a.registration_ip_listed,a.registration_ip_risk,a.registration_kyc_requested,a.current_plan,a.memory_entry_count,a.trust_score,a.monitoring,a.blocked_at,
CASE WHEN blocked_at IS NOT NULL OR trust_score<t.blocked THEN 'Заблокированный'
WHEN trust_score<t.normal THEN 'Подозрительный' WHEN trust_score<t.trusted THEN 'Обычный' ELSE 'Доверенный' END AS status,a.openwebui_user_id FROM accounts a CROSS JOIN thresholds t;
CREATE VIEW active_sessions AS SELECT account_id,id FROM sessions WHERE ended_at IS NULL AND expires_at>now();
GRANT SELECT ON active_sessions, thresholds TO grafana_reader,antifraud_app;
GRANT INSERT,UPDATE ON sessions TO antifraud_app;
GRANT INSERT,UPDATE,DELETE ON reviews TO antifraud_app;
REVOKE SELECT ON events FROM grafana_reader;
GRANT SELECT(id,account_id,event_type,score_before,score_after,score_delta,created_at,metadata,session_id) ON events TO grafana_reader;
COMMIT;