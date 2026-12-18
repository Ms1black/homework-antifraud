package main

import (
	"github.com/gin-gonic/gin"
	"strconv"
	"strings"
)

func review(c *gin.Context) {
	var in struct {
		Account int    `json:"account_id"`
		Analyst string `json:"analyst"`
		Outcome string `json:"outcome"`
	}
	id := 0
	var err error
	if c.Param("id") != "" {
		id, err = strconv.Atoi(c.Param("id"))
		if err != nil || id < 1 {
			fail(c, invalid)
			return
		}
	}
	ctx := c.Request.Context()
	var data []byte
	status := 200
	switch c.Request.Method {
	case "GET":
		if id == 0 {
			err = db.QueryRow(ctx, "SELECT coalesce(json_agg(r ORDER BY id DESC),'[]') FROM reviews r").Scan(&data)
		} else {
			err = db.QueryRow(ctx, "SELECT row_to_json(r) FROM reviews r WHERE id=$1", id).Scan(&data)
		}
	case "DELETE":
		err = db.QueryRow(ctx, "DELETE FROM reviews WHERE id=$1 AND closed_at IS NULL RETURNING row_to_json(reviews)", id).Scan(&data)
	default:
		if c.ShouldBindJSON(&in) != nil || len(in.Outcome) > 4000 || len(in.Analyst) > 63 {
			fail(c, invalid)
			return
		}
		if id == 0 {
			if in.Account < 1 || in.Analyst == "" {
				fail(c, invalid)
				return
			}
			status = 201
			err = db.QueryRow(ctx, "INSERT INTO reviews(account_id,analyst,outcome) VALUES($1,$2,$3) RETURNING row_to_json(reviews)", in.Account, in.Analyst, in.Outcome).Scan(&data)
		} else {
			if strings.TrimSpace(in.Outcome) == "" {
				fail(c, invalid)
				return
			}
			err = db.QueryRow(ctx, "UPDATE reviews SET outcome=$2,closed_at=CASE WHEN $3 THEN clock_timestamp() END WHERE id=$1 AND closed_at IS NULL RETURNING row_to_json(reviews)", id, in.Outcome, c.Request.Method == "POST").Scan(&data)
		}
	}
	if err != nil {
		fail(c, err)
		return
	}
	c.Data(status, "application/json", data)
}
