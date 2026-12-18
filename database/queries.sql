-- 1. Поиск по идентификатору
SELECT * FROM v_accounts WHERE id=11;
-- 2. Страна
SELECT * FROM accounts WHERE owner_country='DE';
-- 3. Рейтинг ниже порога
SELECT id,trust_score FROM accounts WHERE trust_score<40 ORDER BY trust_score;
-- 4. История аккаунта
SELECT a.email_domain,e.* FROM events e JOIN accounts a ON a.id=e.account_id WHERE a.id=11 ORDER BY e.id;
-- 5. События за период
SELECT * FROM events WHERE created_at BETWEEN now()-interval '7 days' AND now() ORDER BY created_at DESC;
-- 6. География
SELECT owner_country,count(*) FROM accounts GROUP BY owner_country ORDER BY 2 DESC;
-- 7. Среднее
SELECT round(avg(trust_score),2) FROM accounts;
-- 8. Самый низкий рейтинг
SELECT id,trust_score FROM accounts ORDER BY trust_score,id LIMIT 10;
-- 9. Число событий больше заданного
SELECT a.id,count(e.id) FROM accounts a LEFT JOIN events e ON e.account_id=a.id GROUP BY a.id HAVING count(e.id)>5;
-- 10. Типы событий
SELECT event_type,count(*) FROM events GROUP BY event_type ORDER BY 2 DESC;
