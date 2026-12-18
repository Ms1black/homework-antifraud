package main

import (
	"github.com/gin-gonic/gin"
	"regexp"
	"strings"
)

var countryCode = regexp.MustCompile("^[A-Z]{2}$")

func countryPolicy(c *gin.Context) {
	var in struct{ Country, Policy, Reason string }
	if c.ShouldBindJSON(&in) != nil {
		fail(c, invalid)
		return
	}
	in.Country = strings.ToUpper(strings.TrimSpace(in.Country))
	in.Reason = strings.TrimSpace(in.Reason)
	if !countryCode.MatchString(in.Country) || in.Country == "XX" || in.Country == "ZZ" || in.Reason == "" || len([]rune(in.Reason)) > 250 || (in.Policy != "allow" && in.Policy != "deny" && in.Policy != "review") {
		fail(c, invalid)
		return
	}
	_, err := db.Exec(c.Request.Context(), `INSERT INTO country_policy(country,policy,reason)
 VALUES($1,$2,$3) ON CONFLICT(country) DO UPDATE SET policy=excluded.policy,reason=excluded.reason,updated_at=now()`, in.Country, in.Policy, in.Reason)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, gin.H{"country": in.Country, "policy": in.Policy})
}
