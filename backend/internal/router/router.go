package router

import (
	"database/sql"
	"net/http"

	"cyberguard/internal/auth"
	"cyberguard/internal/community"
	"cyberguard/internal/config"
	"cyberguard/internal/scans"
	"github.com/gin-gonic/gin"
)

func New(db *sql.DB, cfg *config.Config) *gin.Engine {
	r := gin.New()
	// Do not trust forwarded headers unless a deployment explicitly configures proxies.
	_ = r.SetTrustedProxies(nil)
	r.Use(gin.Recovery(), abuseProtection())
	s := auth.New(db, cfg.CookieSecure)
	r.Use(s.Middleware(), auth.CSRF(cfg.CookieSecure))
	r.GET("/health", func(c *gin.Context) {
		if err := db.PingContext(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db tidak tersedia"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	api := r.Group("/api")
	auth.RegisterRoutes(api, s)
	community.RegisterRoutes(api, db, s.RequireUser, s.RequireAdmin)
	scans.RegisterRoutes(api, db, scans.NewVirusTotalClient(cfg.VirusTotalAPIKey, nil))
	return r
}
