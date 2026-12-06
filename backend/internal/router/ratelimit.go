package router

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type window struct {
	count int
	until time.Time
}
type limiter struct {
	mu       sync.Mutex
	entries  map[string]window
	max      int
	period   time.Duration
	capacity int
}

func newLimiter(max int, period time.Duration, capacity int) *limiter {
	return &limiter{entries: make(map[string]window), max: max, period: period, capacity: capacity}
}
func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	w, ok := l.entries[key]
	if !ok || !now.Before(w.until) {
		if !ok && len(l.entries) >= l.capacity {
			for k, v := range l.entries {
				if !now.Before(v.until) {
					delete(l.entries, k)
				}
			}
			if len(l.entries) >= l.capacity {
				return false
			}
		}
		w = window{until: now.Add(l.period)}
	}
	if w.count >= l.max {
		return false
	}
	w.count++
	l.entries[key] = w
	return true
}

// Limits are process-local and applied before session/CSRF processing.
func abuseProtection() gin.HandlerFunc {
	auth := newLimiter(20, time.Minute, 10000)
	scan := newLimiter(10, time.Minute, 10000)
	reports := newLimiter(30, time.Minute, 10000)
	globalScan := newLimiter(2, time.Minute, 1)
	return func(c *gin.Context) {
		path, method := c.FullPath(), c.Request.Method
		var l *limiter
		switch {
		case method == http.MethodPost && (path == "/api/auth/login" || path == "/api/auth/register"):
			l = auth
		case method == http.MethodPost && (path == "/api/scans" || path == "/api/scans/:id/refresh"):
			l = scan
		case method != http.MethodGet && (path == "/api/reports" || path == "/api/me/reports/:id" || path == "/api/admin/reports" || path == "/api/admin/reports/:id" || path == "/api/admin/reports/:id/approve" || path == "/api/admin/reports/:id/reject"):
			l = reports
		}
		if l != nil && (!l.allow(c.ClientIP()) || (l == scan && !globalScan.allow("global"))) {
			c.Header("Retry-After", strconv.Itoa(60))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": gin.H{"message": "Terlalu banyak permintaan."}})
			return
		}
		c.Next()
	}
}
