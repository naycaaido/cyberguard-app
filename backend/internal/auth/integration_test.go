package auth

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func TestSessionLifecycle(t *testing.T) {
	dsn := os.Getenv("AUTH_TEST_DSN")
	if dsn == "" {
		t.Skip("set AUTH_TEST_DSN to an isolated database")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	s := New(db, false)
	r.Use(s.Middleware(), CSRF(false))
	RegisterRoutes(r.Group("/api"), s)
	username := "auth_integration_user"
	db.Exec("DELETE FROM users WHERE username=?", username)
	defer db.Exec("DELETE FROM users WHERE username=?", username)
	var cookie *http.Cookie
	token := ""
	request := func(method, path, body string, withToken bool) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		if withToken {
			req.Header.Set("X-CSRF-Token", token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		for _, c := range w.Result().Cookies() {
			if c.Name == "session_id" {
				cookie = c
			}
		}
		return w
	}
	w := request("GET", "/api/csrf", "", false)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var response struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err = json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	token = response.Data.Token
	if token == "" || cookie == nil || !cookie.HttpOnly {
		t.Fatal("missing csrf token or secure session cookie")
	}
	original := cookie.Value
	w = request("POST", "/api/auth/register", `{"username":"auth_integration_user","password":"password123"}`, false)
	if w.Code != 403 {
		t.Fatal(w.Code, w.Body.String())
	}
	w = request("POST", "/api/auth/register", `{"username":"auth_integration_user","password":"password123"}`, true)
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	w = request("POST", "/api/auth/login", `{"username":"auth_integration_user","password":"wrong"}`, true)
	if w.Code != 401 {
		t.Fatal(w.Code, w.Body.String())
	}
	w = request("POST", "/api/auth/login", `{"username":"auth_integration_user","password":"password123"}`, true)
	if w.Code != 200 || cookie.Value == original {
		t.Fatal(w.Code, w.Body.String(), "session not rotated")
	}
	w = request("GET", "/api/auth/me", "", false)
	if w.Code != 200 || !strings.Contains(w.Body.String(), username) {
		t.Fatal(w.Code, w.Body.String())
	}
	w = request("POST", "/api/auth/logout", "", true)
	if w.Code != 403 {
		t.Fatal("old CSRF accepted", w.Code)
	}
	w = request("GET", "/api/csrf", "", false)
	json.Unmarshal(w.Body.Bytes(), &response)
	token = response.Data.Token
	w = request("POST", "/api/auth/logout", "", true)
	if w.Code != 200 && w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	w = request("GET", "/api/auth/me", "", false)
	if w.Code != 401 {
		t.Fatal(w.Code, w.Body.String())
	}
}
