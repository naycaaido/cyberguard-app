package router

import (
	"database/sql"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"net/http/httptest"
	"testing"

	"cyberguard/internal/config"
)

func TestRouterProtectsWrites(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := sql.Open("mysql", "root@unix(/nonexistent)/test")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := New(db, &config.Config{})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("POST", "/api/reports", nil))
	if w.Code != 403 {
		t.Fatalf("got %d", w.Code)
	}
}
