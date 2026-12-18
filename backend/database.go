package main

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"log"
	"strconv"
	"strings"
)

var invalid = errors.New("Проверьте поля запроса и имя аналитика")
var conflict = errors.New("Операция недоступна при текущем состоянии или наличии истории")

func fail(c *gin.Context, err error) {
	var p *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows) && strings.HasPrefix(c.FullPath(), "/reviews"):
		c.JSON(404, gin.H{"error": "Проверка не найдена или уже закрыта"})
	case errors.Is(err, pgx.ErrNoRows):
		c.JSON(404, gin.H{"error": "Аккаунт не найден"})
	case err == invalid:
		c.JSON(400, gin.H{"error": invalid.Error()})
	case err == conflict || (errors.As(err, &p) && p.Code == "23503"):
		c.JSON(409, gin.H{"error": conflict.Error()})
	default:
		log.Print(err)
		c.JSON(500, gin.H{"error": "Ошибка базы данных"})
	}
}
func accountID(c *gin.Context) (int64, bool) {
	if c.FullPath() == "/accounts" {
		return 0, true
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 32)
	if err != nil || id < 1 {
		fail(c, invalid)
		return 0, false
	}
	return id, true
}
func read(c *gin.Context) {
	id, ok := accountID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var data []byte
	var err error
	switch c.FullPath() {
	case "/accounts":
		err = db.QueryRow(ctx, "SELECT coalesce(json_agg(a ORDER BY id),'[]') FROM v_accounts a").Scan(&data)
	case "/accounts/:id":
		err = db.QueryRow(ctx, "SELECT row_to_json(a) FROM v_accounts a WHERE id=$1", id).Scan(&data)
	default:
		err = db.QueryRow(ctx, "SELECT coalesce((SELECT json_agg(to_jsonb(e)-'message_hmac' ORDER BY e.id DESC) FROM events e WHERE account_id=a.id),'[]') FROM accounts a WHERE id=$1", id).Scan(&data)
	}
	if err != nil {
		fail(c, err)
		return
	}
	c.Data(200, "application/json", data)
}
