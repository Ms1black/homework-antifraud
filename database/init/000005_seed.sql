DO $$
DECLARE
 a int; e bigint; t timestamptz; s int; n int; k text; d int;
BEGIN
 FOR i IN 1..100 LOOP
  t := now()-interval '30 days'+i*interval '6 hours';
  INSERT INTO accounts(registered_at,owner_country,email_domain,registration_client)
  VALUES(t,(ARRAY['DE','FI','FR','IT','ES','BR','JP','CN','IN','RU'])[1+i%10],
   'user'||i||'.example.org','web') RETURNING id INTO a;
  s := 50;
  INSERT INTO events(account_id,event_type,score_before,score_after,created_at)
  VALUES(a,'registration',s,s,t);
  FOR j IN 1..9 LOOP
   t := t + interval '10 hours';
   k := CASE WHEN j=1 THEN 'email_verified'
     WHEN j=2 THEN 'payment_success'
     WHEN j<=6 THEN 'normal_activity'
     WHEN i%5=0 THEN 'spam'
     WHEN i%5=1 THEN 'suspicious_activity'
     WHEN i%5=2 THEN 'failed_logins'
     WHEN i%5=3 THEN 'country_changed'
     ELSE 'normal_activity' END;
   d := CASE k WHEN 'email_verified' THEN 10 WHEN 'payment_success' THEN 10
    WHEN 'normal_activity' THEN 5 WHEN 'country_changed' THEN -10
    WHEN 'failed_logins' THEN -15 WHEN 'suspicious_activity' THEN -20 ELSE -25 END;
   IF j=2 THEN
    INSERT INTO payments(account_id,paid_at,previous_plan,new_plan) VALUES(a,t,'free','pro');
   END IF;
   n := greatest(0,least(100,s+d));
   INSERT INTO events(account_id,event_type,score_before,score_after,created_at)
   VALUES(a,k,s,n,t) RETURNING id INTO e;
   s := n;
  END LOOP;
  UPDATE accounts SET trust_score=s,current_plan='pro',monitoring=s<40,
    blocked_at=CASE WHEN s<20 OR i%20=1 THEN t END WHERE id=a;
  IF s<20 THEN
   INSERT INTO actions(account_id,event_id,action_type,reason,created_at)
   VALUES(a,e,'auto_block','Рейтинг ниже 20',t);
  ELSIF i%20=1 THEN
   INSERT INTO actions(account_id,analyst,action_type,reason,created_at)
   VALUES(a,'reviewer','manual_block','Повторная подозрительная активность',t);
  END IF;
  IF i%5=1 THEN
   INSERT INTO reviews(account_id,analyst,opened_at) VALUES(a,'reviewer',t);
  END IF;
 END LOOP;
END $$;
