package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"log"
	"os"
	"strconv"
	"time"
)

func setting(k string, n int) int {
	if os.Getenv(k) == "" {
		return n
	}
	v, e := strconv.Atoi(os.Getenv(k))
	if e != nil || v < 1 {
		log.Fatal(k)
	}
	return v
}

var blockAt = setting("BLOCK_THRESHOLD", 20)
var normalAt = setting("NORMAL_THRESHOLD", 40)
var limit = setting("MESSAGE_LIMIT", 10)
var repeats = setting("REPEAT_LIMIT", 5)
var sessions = setting("SESSION_LIMIT", 3)
var window = setting("WINDOW_SECONDS", 60)
var idle = setting("IDLE_SECONDS", 1800)

type incoming struct {
	User, Session, Kind, Key, Domain, Fingerprint string
	Expiry                                        int64
	IP, Country                                   string
	VPN                                           *bool
}

func receive(c *gin.Context) {
	if subtle.ConstantTimeCompare([]byte(c.GetHeader("X-AF-Key")), []byte(os.Getenv("INTERNAL_KEY"))) != 1 {
		c.Status(403)
		return
	}
	var in incoming
	if c.ShouldBindJSON(&in) != nil || in.User == "" || len(in.Session) != 64 || len(in.Key) != 64 || in.Expiry <= time.Now().Unix() {
		fail(c, invalid)
		return
	}
	ctx := c.Request.Context()
	var id int64
	var allowed, regional bool
	geo := map[string]any{"geo_mode": os.Getenv("GEO_MODE")}
	if in.IP != "" {
		geo["ip"] = in.IP
	}
	if in.Country != "" {
		geo["country"] = in.Country
	}
	if in.VPN != nil {
		geo["vpn"] = *in.VPN
	}
	meta, _ := json.Marshal(geo)
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if in.Kind != "logout" {
			tag, e := tx.Exec(ctx, "INSERT INTO accounts(openwebui_user_id,email_domain,registration_client,registration_ip,owner_country) VALUES($1,$2,'openwebui',NULLIF($3,'')::inet,NULLIF($4,'')) ON CONFLICT DO NOTHING", in.User, in.Domain, in.IP, in.Country)
			if e != nil {
				return e
			}
			if tag.RowsAffected() == 1 {
				if e = tx.QueryRow(ctx, "SELECT id FROM accounts WHERE openwebui_user_id=$1", in.User).Scan(&id); e != nil {
					return e
				}
				if _, e = tx.Exec(ctx, "INSERT INTO events(account_id,event_type,score_before,score_after,external_event_id,metadata) VALUES($1,'registration',50,50,$2,$3)", id, "signup:"+in.User, meta); e != nil {
					return e
				}
			}
		}
		var s int
		var blocked, duplicate bool
		e := tx.QueryRow(ctx, "SELECT id,trust_score,blocked_at IS NOT NULL FROM accounts WHERE openwebui_user_id=$1 FOR UPDATE", in.User).Scan(&id, &s, &blocked)
		if e != nil {
			return e
		}
		var policy string
		e = tx.QueryRow(ctx, `SELECT coalesce((SELECT policy FROM country_policy WHERE country=$1),'allow')`, in.Country).Scan(&policy)
		if e != nil {
			return e
		}
		regional = policy == "deny" || (in.Country == "" && os.Getenv("GEO_MODE") == "production")
		allowed = !regional && !blocked && s >= blockAt
		e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM events WHERE external_event_id=$1)", in.Key).Scan(&duplicate)
		if e != nil || duplicate {
			return e
		}
		if in.Kind == "logout" {
			var sid int
			e = tx.QueryRow(ctx, "UPDATE sessions SET ended_at=clock_timestamp() WHERE account_id=$1 AND external_session_id=$2 RETURNING id", id, in.Session).Scan(&sid)
			if e != nil {
				return e
			}
			_, e = tx.Exec(ctx, "INSERT INTO events(account_id,session_id,event_type,score_before,score_after,external_event_id,metadata) VALUES($1,$2,'logout',$3,$3,$4,$5)", id, sid, s, in.Key, meta)
			return e
		}
		// Count active authorizations before inserting this session, not browser tabs.
		var active int
		e = tx.QueryRow(ctx, "SELECT count(*) FROM active_sessions WHERE account_id=$1", id).Scan(&active)
		if e != nil {
			return e
		}
		var sid int
		var fresh bool
		e = tx.QueryRow(ctx, `INSERT INTO sessions(account_id,external_session_id,started_at,device_id,client_type,last_seen_at,expires_at,messages_used,ip_address,region,tunnel_enabled)
 VALUES($1,$2,clock_timestamp(),$2,'openwebui',now(),least(to_timestamp($3),now()+$4::int*interval '1 second'),0,nullif($5,'')::inet,nullif($6,''),$7)
 ON CONFLICT(external_session_id) DO UPDATE SET last_seen_at=now(),expires_at=excluded.expires_at
 WHERE sessions.ended_at IS NULL AND sessions.account_id=$1 RETURNING id,(xmax=0)`, id, in.Session, in.Expiry, idle, in.IP, in.Country, in.VPN).Scan(&sid, &fresh)
		if e != nil {
			return e
		}
		apply := func(kind, key string, delta int, flags []string) error {
			next := calculate(s, delta)
			var eid int64
			err := tx.QueryRow(ctx, `INSERT INTO events(account_id,session_id,event_type,external_event_id,score_before,score_after,message_hmac,metadata)
 VALUES($1,$2,$3,$4,$5,$6,nullif($7,''),jsonb_build_object('rules',$8::text[]) || $9::jsonb) RETURNING id`, id, sid, kind, key, s, next, in.Fingerprint, flags, meta).Scan(&eid)
			if err != nil {
				return err
			}
			s = next
			if s < blockAt && !blocked {
				blocked = true
				_, err = tx.Exec(ctx, "INSERT INTO actions(account_id,event_id,action_type,reason) VALUES($1,$2,'auto_block','Низкий рейтинг доверия')", id, eid)
			}
			return err
		}
		if fresh {
			delta := 0
			flags := []string{}
			if active == sessions {
				delta = -10
				flags = append(flags, "parallel_sessions")
			}
			if in.Kind == "login_success" && in.VPN != nil && *in.VPN && !blocked && !regional {
				delta -= 5
				flags = append(flags, "vpn")
			}
			key := "session:" + in.Session
			if in.Kind == "registration" {
				key = in.Key
			}
			if e = apply("session_created", key, delta, flags); e != nil {
				return e
			}
		}
		delta := 0
		flags := []string{}
		switch in.Kind {
		case "registration":
		case "login_success":
			var first bool
			e = tx.QueryRow(ctx, `SELECT NOT EXISTS(SELECT FROM events WHERE account_id=$1 AND event_type='login_success'
 AND (created_at AT TIME ZONE 'Europe/Moscow')::date=(now() AT TIME ZONE 'Europe/Moscow')::date)`, id).Scan(&first)
			if e != nil {
				return e
			}
			if first && !blocked && !regional {
				delta = 5
				flags = append(flags, "first_login")
			}
			if in.Country != "" && !blocked && !regional {
				var changed, rapid, parallel bool
				e = tx.QueryRow(ctx, `WITH prev AS (
 SELECT metadata->>'country' AS country,created_at FROM events
 WHERE account_id=$1 AND event_type IN ('registration','login_success','message_sent')
 AND metadata ? 'country' ORDER BY id DESC LIMIT 1)
 SELECT country<>$2,created_at>now()-interval '5 minutes',
 EXISTS(SELECT FROM active_sessions a JOIN sessions t ON t.id=a.id
 WHERE a.account_id=$1 AND a.id<>$3 AND t.region<>$2 AND t.external_session_id IS NOT NULL)
 FROM prev`, id, in.Country, sid).Scan(&changed, &rapid, &parallel)
				if e != nil && e != pgx.ErrNoRows {
					return e
				}
				if changed {
					delta -= 10
					flags = append(flags, "country_changed")
					if rapid {
						delta -= 15
						flags = append(flags, "rapid_country")
					}
					if parallel {
						delta -= 20
						flags = append(flags, "parallel_countries")
					}
				}
			}
		case "message_sent":
			if len(in.Fingerprint) != 64 {
				return invalid
			}
			if regional {
				flags = append(flags, "region_denied")
			}
			if blocked || regional {
				in.Kind = "message_denied"
				break
			}
			// Only the first crossing of each limit is penalized.
			var count, same int
			e = tx.QueryRow(ctx, `WITH recent AS (
 SELECT created_at,message_hmac,row_number() OVER(ORDER BY id DESC) AS n FROM events
 WHERE account_id=$1 AND event_type='message_sent' AND id>coalesce((SELECT max(id) FROM events WHERE account_id=$1 AND event_type='manual_unblock'),0))
 SELECT count(*) FILTER(WHERE created_at>clock_timestamp()-$2::int*interval '1 second'),
 coalesce(min(n) FILTER(WHERE message_hmac IS DISTINCT FROM $3)-1,count(*)) FROM recent`, id, window, in.Fingerprint).Scan(&count, &same)
			if e != nil {
				return e
			}
			if count == limit {
				delta -= 10
				flags = append(flags, "rate")
			}
			if same == repeats-1 {
				delta -= 15
				flags = append(flags, "repeat")
			}
			if _, e = tx.Exec(ctx, "UPDATE sessions SET messages_used=messages_used+1 WHERE id=$1", sid); e != nil {
				return e
			}
		default:
			return invalid
		}
		if policy == "review" {
			flags = append(flags, "country_review")
		}
		if in.Kind != "registration" {
			if e = apply(in.Kind, in.Key, delta, flags); e != nil {
				return e
			}
		}
		allowed = !blocked && !regional
		_, e = tx.Exec(ctx, `UPDATE accounts SET trust_score=$2,monitoring=$3,blocked_at=CASE WHEN $4 THEN coalesce(blocked_at,clock_timestamp()) END WHERE id=$1`, id, s, s < normalAt, blocked)
		return e
	})
	if err != nil {
		fail(c, err)
		return
	}
	token := ""
	if allowed && in.Kind == "message_sent" {
		b := make([]byte, 32)
		rand.Read(b)
		token = hex.EncodeToString(b)
		tickets.Store(token, id)
		time.AfterFunc(time.Minute, func() { tickets.Delete(token) })
	}
	c.JSON(200, gin.H{"regional": regional, "allowed": allowed, "ticket": token})
}
