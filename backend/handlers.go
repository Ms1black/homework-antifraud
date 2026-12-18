package main

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func write(c *gin.Context) {
	id, ok := accountID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	status := 200
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		var score int
		var blocked, linked bool
		if id != 0 {
			err := tx.QueryRow(ctx, "SELECT trust_score,blocked_at IS NOT NULL,openwebui_user_id IS NOT NULL FROM accounts WHERE id=$1 FOR UPDATE", id).Scan(&score, &blocked, &linked)
			if err != nil {
				return err
			}
		}
		if linked && c.FullPath() != "/accounts/:id/block" && c.FullPath() != "/accounts/:id/unblock" {
			return conflict
		}
		switch c.FullPath() {
		case "/accounts", "/accounts/:id":
			if c.Request.Method == "DELETE" {
				return remove(ctx, tx, id)
			}
			var a Profile
			if c.ShouldBindJSON(&a) != nil {
				return invalid
			}
			if id == 0 {
				status = 201
				err := tx.QueryRow(ctx, "INSERT INTO accounts(owner_country,email_domain,registration_client,current_plan) VALUES($1,$2,$3,$4) RETURNING id", a.Country, a.Domain, a.Client, a.Plan).Scan(&id)
				if err != nil {
					return err
				}
				_, err = record(ctx, tx, id, "registration", 50, 50)
				return err
			}
			_, err := tx.Exec(ctx, "UPDATE accounts SET owner_country=$2,email_domain=$3,registration_client=$4,current_plan=$5 WHERE id=$1", id, a.Country, a.Domain, a.Client, a.Plan)
			return err
		case "/accounts/:id/events":
			status = 201
			var in struct {
				Kind string `json:"event_type"`
			}
			if c.ShouldBindJSON(&in) != nil {
				return invalid
			}
			return event(ctx, tx, id, score, blocked, in.Kind)
		default:
			var d Decision
			if c.ShouldBindJSON(&d) != nil {
				return invalid
			}
			return decide(ctx, tx, id, score, blocked, c.FullPath() == "/accounts/:id/block", d)
		}
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(status, gin.H{"id": id})
}
func remove(ctx context.Context, tx pgx.Tx, id int64) error {
	_, err := tx.Exec(ctx, "DELETE FROM events WHERE account_id=$1 AND event_type='registration'", id)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "DELETE FROM accounts WHERE id=$1", id)
	return err
}
