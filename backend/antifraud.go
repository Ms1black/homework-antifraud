package main

import (
	"context"
	"github.com/jackc/pgx/v5"
	"strings"
)

var rules = map[string]int{
	"email_verified": 10, "normal_activity": 5, "payment_success": 10,
	"country_changed": -10, "failed_logins": -15, "suspicious_activity": -20, "spam": -25,
}

func calculate(score, delta int) int { return max(0, min(100, score+delta)) }
func record(ctx context.Context, tx pgx.Tx, id int64, kind string, before, after int) (int64, error) {
	var eid int64
	err := tx.QueryRow(ctx, "INSERT INTO events(account_id,event_type,score_before,score_after) VALUES($1,$2,$3,$4) RETURNING id", id, kind, before, after).Scan(&eid)
	return eid, err
}
func event(ctx context.Context, tx pgx.Tx, id int64, score int, blocked bool, kind string) error {
	delta, ok := rules[kind]
	if !ok {
		return invalid
	}
	next := calculate(score, delta)
	eid, err := record(ctx, tx, id, kind, score, next)
	if err != nil {
		return err
	}
	if kind == "payment_success" {
		_, err = tx.Exec(ctx, "INSERT INTO payments(account_id,paid_at,previous_plan,new_plan) SELECT id,clock_timestamp(),current_plan,current_plan FROM accounts WHERE id=$1", id)
		if err != nil {
			return err
		}
	}
	_, err = tx.Exec(ctx, `UPDATE accounts SET trust_score=$2,monitoring=$2::integer<$3,
 blocked_at=CASE WHEN $2::integer<$4 THEN coalesce(blocked_at,clock_timestamp()) ELSE blocked_at END WHERE id=$1`, id, next, normalAt, blockAt)
	if err != nil {
		return err
	}
	if next < blockAt && !blocked {
		_, err = tx.Exec(ctx, "INSERT INTO actions(account_id,event_id,action_type,reason) VALUES($1,$2,'auto_block','Низкий рейтинг доверия')", id, eid)
	}
	return err
}
func decide(ctx context.Context, tx pgx.Tx, id int64, score int, blocked, block bool, d Decision) error {
	if blocked == block {
		return conflict
	}
	if strings.TrimSpace(d.Reason) == "" {
		return invalid
	}
	var exists bool
	err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM analysts WHERE username::text=$1)", d.Analyst).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return invalid
	}
	kind := "manual_block"
	var eid *int64
	if !block {
		kind = "manual_unblock"
		e, err := record(ctx, tx, id, kind, score, 50)
		if err != nil {
			return err
		}
		eid = &e
		score = 50
	}
	_, err = tx.Exec(ctx, `UPDATE accounts SET blocked_at=CASE WHEN $2 THEN clock_timestamp() END,
 trust_score=$3, monitoring=$3::integer<$4 WHERE id=$1`, id, block, score, normalAt)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "INSERT INTO actions(account_id,event_id,analyst,action_type,reason) VALUES($1,$2,$3,$4,$5)", id, eid, d.Analyst, kind, d.Reason)
	return err
}
