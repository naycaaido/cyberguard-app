package router

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"

	"cyberguard/internal/config"
)

func TestLoginRateLimitIgnoresSpoofedForwardedFor(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, _ := sql.Open("mysql", "root@unix(/nonexistent)/test")
	defer db.Close()
	r := New(db, &config.Config{})
	for i := 0; i < 21; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
		req.RemoteAddr = "192.0.2.1:1234"
		req.Header.Set("X-Forwarded-For", "198.51.100."+string(rune('a'+i)))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if i == 20 && w.Code != http.StatusTooManyRequests {
			t.Fatalf("got %d, want 429", w.Code)
		}
	}
}
