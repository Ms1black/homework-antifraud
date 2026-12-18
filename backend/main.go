package main

import (
	"context"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"sync"
	"time"
)

var db *pgxpool.Pool
var tickets sync.Map

func proxy(host string) *httputil.ReverseProxy {
	u, e := url.Parse(host)
	if e != nil {
		log.Fatal(e)
	}
	p := httputil.NewSingleHostReverseProxy(u)
	p.FlushInterval = -1
	return p
}
func modelRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.POST("/internal/events", receive)
	p := proxy(os.Getenv("MODEL_HOST"))
	r.NoRoute(func(c *gin.Context) {
		req := c.Request
		switch req.Method + " " + req.URL.Path {
		case "GET /api/tags", "GET /api/version", "GET /api/ps", "POST /api/show":
		case "POST /api/chat":
			id, ok := tickets.LoadAndDelete(req.Header.Get("X-AF-Ticket"))
			var allowed bool
			if !ok || db.QueryRow(req.Context(), "SELECT blocked_at IS NULL AND trust_score>=$2 FROM accounts WHERE id=$1", id, blockAt).Scan(&allowed) != nil || !allowed {
				c.JSON(403, gin.H{"error": "Доступ временно ограничен в связи с подозрительной активностью аккаунта"})
				return
			}
			log.Print("Ollama generation accepted")
		default:
			c.Status(403)
			return
		}
		req.Header = http.Header{"Content-Type": []string{"application/json"}}
		p.ServeHTTP(c.Writer, req)
	})
	return r
}
func analyst(c *gin.Context) {
	if origin := c.GetHeader("Origin"); origin != "" && origin != "http://localhost:3001" {
		c.AbortWithStatus(403)
		return
	}
	cookie, e := c.Request.Cookie("analyst_session")
	if e != nil {
		c.AbortWithStatus(401)
		return
	}
	req, _ := http.NewRequest("GET", "http://grafana:3000/api/user", nil)
	req.AddCookie(cookie)
	client := http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := client.Do(req)
	if e != nil {
		c.AbortWithStatus(503)
		return
	}
	defer res.Body.Close()
	var user struct {
		IsGrafanaAdmin bool `json:"isGrafanaAdmin"`
	}
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&user) != nil || !user.IsGrafanaAdmin {
		c.AbortWithStatus(401)
		return
	}
	c.Next()
}
func main() {
	var err error
	db, err = pgxpool.New(context.Background(), "")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	gin.EnableJsonDecoderDisallowUnknownFields()
	r := gin.Default()
	r.GET("/health", func(c *gin.Context) {
		if db.Ping(c.Request.Context()) != nil {
			c.JSON(503, gin.H{"error": "БД недоступна"})
			return
		}
		c.JSON(200, gin.H{"status": "ok"})
	})
	r.Use(analyst)
	r.GET("/accounts", read)
	r.GET("/accounts/:id", read)
	r.GET("/accounts/:id/events", read)
	r.POST("/accounts", write)
	r.PUT("/accounts/:id", write)
	r.DELETE("/accounts/:id", write)
	for _, path := range []string{"events", "block", "unblock"} {
		r.POST("/accounts/:id/"+path, write)
	}
	r.PUT("/countries", countryPolicy)
	r.GET("/reviews", review)
	r.GET("/reviews/:id", review)
	r.POST("/reviews", review)
	r.PUT("/reviews/:id", review)
	r.DELETE("/reviews/:id", review)
	r.POST("/reviews/:id/close", review)
	mux := http.NewServeMux()
	mux.Handle("/manage/", http.StripPrefix("/manage", r))
	mux.Handle("/", proxy("http://grafana:3000"))
	go func() { log.Fatal(http.ListenAndServe(":3001", mux)) }()
	go func() { log.Fatal(modelRouter().Run(":8081")) }()
	log.Fatal(r.Run(":8080"))
}
