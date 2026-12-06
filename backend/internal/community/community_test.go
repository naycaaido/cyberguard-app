package community

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestValidateReport(t *testing.T) {
	good := reportInput{ReportedURL: "https://Example.com/path", Title: "A valid report title", Description: "This is a sufficiently long description.", CategoryID: 1}
	fields, domain := validateReport(good)
	if len(fields) != 0 || domain != "example.com" {
		t.Fatalf("unexpected validation: %#v %q", fields, domain)
	}
	good.ReportedURL = "https://example.com/?token=secret"
	fields, _ = validateReport(good)
	if fields["reported_url"] == "" {
		t.Fatal("sensitive URL accepted")
	}
}

func TestProtectedRoutesFailClosed(t *testing.T) {
	app := gin.New()
	pass := func(c *gin.Context) { c.Next() }
	RegisterRoutes(app, nil, pass, pass)
	for _, tt := range []struct{ method, path string }{
		{"POST", "/reports"}, {"GET", "/me/reports"}, {"GET", "/admin/reports"}, {"GET", "/admin/stats"}, {"POST", "/admin/categories"},
	} {
		req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		res := rec.Result()
		var err error
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 401 {
			t.Errorf("%s %s: got %d", tt.method, tt.path, res.StatusCode)
		}
	}
}

func TestAdminRequiresRole(t *testing.T) {
	app := gin.New()
	user := func(c *gin.Context) { c.Set("userID", int64(1)); c.Set("role", "user"); c.Next() }
	RegisterRoutes(app, nil, user, user)
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest("GET", "/admin/stats", nil))
	res := rec.Result()
	var err error
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatalf("got %d", res.StatusCode)
	}
}
