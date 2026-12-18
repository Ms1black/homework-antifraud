-- psql. Измените 113 на ID выбранного профиля из Grafana.
\set account 113
SELECT id, status, trust_score, blocked_at FROM v_accounts WHERE id=:account;
SELECT id, created_at, event_type, score_before, score_delta, score_after,
       metadata->'rules' AS rules
FROM events WHERE account_id=:account ORDER BY id DESC LIMIT 25;
SELECT id, started_at, ended_at, expires_at, messages_used
FROM sessions WHERE account_id=:account ORDER BY id DESC;
SELECT count(*) AS active FROM active_sessions WHERE account_id=:account;
SELECT created_at, action_type, analyst, reason, event_id
FROM actions WHERE account_id=:account ORDER BY id DESC;
SELECT id, analyst, opened_at, closed_at, outcome
FROM reviews WHERE account_id=:account ORDER BY id DESC;
-- При согласованной истории обе следующие выборки пусты.
WITH h AS (
  SELECT id, score_before, lag(score_after) OVER (ORDER BY id) AS prev
  FROM events WHERE account_id=:account
) SELECT * FROM h WHERE prev IS NOT NULL AND prev<>score_before;
SELECT id, trust_score FROM accounts a WHERE id=:account AND trust_score IS DISTINCT FROM
 (SELECT score_after FROM events WHERE account_id=a.id ORDER BY id DESC LIMIT 1);
