package auth

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"testing"
)

func TestCSRFRejectsMissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	app := gin.New()
	app.Use(CSRF(false))
	app.POST("/api/test", func(c *gin.Context) { c.Status(204) })
	res := httptest.NewRecorder()
	app.ServeHTTP(res, httptest.NewRequest("POST", "/api/test", nil))
	if res.Code != 403 {
		t.Fatalf("got %d, want 403", res.Code)
	}
}
