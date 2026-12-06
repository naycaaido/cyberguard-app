package community

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
)

// Set COMMUNITY_TEST_DSN to a privileged MySQL DSN without a database name.
// The test creates and drops an isolated database.
func TestMariaDBFrontendFlow(t *testing.T) {
	dsn := os.Getenv("COMMUNITY_TEST_DSN")
	if dsn == "" {
		t.Skip("COMMUNITY_TEST_DSN not set")
	}
	root, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	name := fmt.Sprintf("community_test_%d", time.Now().UnixNano())
	if _, err = root.Exec("CREATE DATABASE `" + name + "`"); err != nil {
		t.Fatal(err)
	}
	defer root.Exec("DROP DATABASE `" + name + "`")
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.DBName = name
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	schema, err := os.ReadFile("../../migrations/001_initial_database.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range strings.Split(string(schema), ";") {
		if strings.TrimSpace(q) != "" {
			if _, err = db.Exec(q); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err = db.Exec("INSERT INTO users (id,username,password,role) VALUES (1,'alice','x','user'),(2,'bob','x','user'),(3,'admin','x','admin');"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("INSERT INTO threat_categories (id,name) VALUES (1,'Phishing')"); err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	app := gin.New()
	auth := func(c *gin.Context) {
		switch c.GetHeader("X-Test-User") {
		case "alice":
			c.Set("userID", int64(1))
			c.Set("role", "user")
		case "bob":
			c.Set("userID", int64(2))
			c.Set("role", "user")
		case "admin":
			c.Set("userID", int64(3))
			c.Set("role", "admin")
		}
		c.Next()
	}
	RegisterRoutes(app.Group("/api"), db, auth, auth)
	call := func(method, path, user, body string, status int) map[string]interface{} {
		t.Helper()
		req := httptest.NewRequest(method, "/api"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-User", user)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s %s: status %d want %d: %s", method, path, rec.Code, status, rec.Body.String())
		}
		var out map[string]interface{}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	payload := `{"reported_url":"https://Example.com/path","title":"A valid report title","description":"This is a sufficiently long description.","category_id":1,"status":"approved"}`
	created := call("POST", "/reports", "alice", payload, 200)["data"].(map[string]interface{})
	id := int(created["id"].(float64))
	path := fmt.Sprintf("%d", id)
	if created["status"] != "pending" || created["domain"] != "example.com" {
		t.Fatalf("unexpected report %#v", created)
	}
	call("GET", "/reports/"+path, "", "", 404)
	call("GET", "/me/reports/"+path, "bob", "", 404)
	call("GET", "/admin/stats", "alice", "", 403)
	approved := call("POST", "/admin/reports/"+path+"/approve", "admin", "", 200)["data"].(map[string]interface{})
	if approved["status"] != "approved" || approved["published_at"] == nil {
		t.Fatalf("approval %#v", approved)
	}
	list := call("GET", "/websites/example.com/reports?page=1", "", "", 200)
	if len(list["data"].([]interface{})) != 1 {
		t.Fatalf("list %#v", list)
	}
	edited := call("PATCH", "/admin/reports/"+path, "admin", payload, 200)["data"].(map[string]interface{})
	if edited["status"] != "approved" || edited["published_at"] == nil {
		t.Fatalf("admin edit must preserve publication: %#v", edited)
	}
	call("DELETE", "/admin/categories/1", "admin", "", 409)
	call("PATCH", "/me/reports/"+path, "alice", payload, 200)
	call("GET", "/reports/"+path, "", "", 404)
	call("POST", "/admin/reports/"+path+"/reject", "admin", "", 200)
	call("GET", "/admin/reports?status=rejected&page=1", "admin", "", 200)
	call("GET", "/admin/stats", "admin", "", 200)
	call("DELETE", "/me/reports/"+path, "bob", "", 404)
	call("DELETE", "/me/reports/"+path, "alice", "", 200)
	call("DELETE", "/admin/categories/1", "admin", "", 200)
	category := call("POST", "/admin/categories", "admin", `{"name":"Malware","description":"malicious software"}`, 200)["data"].(map[string]interface{})
	catID := fmt.Sprintf("%.0f", category["id"].(float64))
	call("POST", "/admin/categories", "admin", `{"name":"Malware"}`, 422)
	call("PATCH", "/admin/categories/"+catID, "admin", `{"name":"Scams"}`, 200)
	adminPayload := strings.Replace(payload, `"category_id":1`, `"category_id":`+catID, 1)
	adminReport := call("POST", "/admin/reports", "admin", adminPayload, 200)["data"].(map[string]interface{})
	if adminReport["status"] != "approved" {
		t.Fatalf("admin creation: %#v", adminReport)
	}
	adminID := fmt.Sprintf("%.0f", adminReport["id"].(float64))
	call("GET", "/reports/"+adminID, "", "", 200)
	call("DELETE", "/admin/reports/"+adminID, "admin", "", 200)
	call("DELETE", "/admin/categories/"+catID, "admin", "", 200)
}
