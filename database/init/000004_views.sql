CREATE VIEW v_accounts AS SELECT a.*,
 CASE WHEN blocked_at IS NOT NULL OR trust_score<20 THEN 'Заблокированный'
 WHEN trust_score<40 THEN 'Подозрительный'
 WHEN trust_score<70 THEN 'Обычный' ELSE 'Доверенный' END AS status
 FROM accounts a;
