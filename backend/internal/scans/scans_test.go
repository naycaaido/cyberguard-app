package scans

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

type fakeClient struct{ calls int }

func (f *fakeClient) Lookup(ctx context.Context, raw string) (Outcome, error) {
	f.calls++
	return Outcome{Status: "pending", AnalysisID: "abc"}, nil
}
func (f *fakeClient) Analysis(ctx context.Context, id string) (Outcome, error) {
	f.calls++
	return Outcome{Status: "completed", Result: &Stats{Malicious: 2}}, nil
}

func TestEndpointsIntegration(t *testing.T) {
	dsn := os.Getenv("SCAN_TEST_DSN")
	if dsn == "" {
		t.Skip("set SCAN_TEST_DSN to isolated MariaDB database")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`CREATE TEMPORARY TABLE dummy_scan_test (id int)`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`DELETE FROM scans`); err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	f := &fakeClient{}
	RegisterRoutes(r.Group("/api"), db, f)
	request := func(method, path, body string) (int, map[string]any) {
		t.Helper()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(w.Body.String())
		}
		return w.Code, out
	}
	status, data := request("POST", "/api/scans", `{"url":"https://WWW.Example.com/a"}`)
	if status != 200 && status != 201 {
		t.Fatalf("%d %+v", status, data)
	}
	scan := data["data"].(map[string]any)
	id := scan["id"].(string)
	if len(id) < 20 || scan["hostname"] != "www.example.com" || scan["status"] != "pending" {
		t.Fatal(scan)
	}
	status, data = request("POST", "/api/scans/"+id+"/refresh", "")
	if status != 200 || data["data"].(map[string]any)["status"] != "completed" {
		t.Fatal(status, data)
	}
	status, data = request("POST", "/api/scans", `{"url":"https://WWW.Example.com/a"}`)
	if status != 200 || data["data"].(map[string]any)["dari_cache"] != true || f.calls != 2 {
		t.Fatal(status, data, f.calls)
	}
	status, data = request("POST", "/api/scans", `{"url":"https://WWW.Example.com/A"}`)
	if status != 201 || f.calls != 3 || data["data"].(map[string]any)["id"] == id {
		t.Fatalf("different URL reused cache: %d %+v calls=%d", status, data, f.calls)
	}
	_, err = db.Exec(`UPDATE scans SET expires_at=? WHERE public_id=?`, time.Now().UTC().Add(-time.Hour), id)
	if err != nil {
		t.Fatal(err)
	}
	status, _ = request("GET", "/api/scans/"+id, "")
	if status != 410 {
		t.Fatalf("expired status: %d", status)
	}
	n, err := CleanupExpired(context.Background(), db)
	if err != nil || n != 1 {
		t.Fatalf("cleanup %d %v", n, err)
	}
}

func TestVTLookupMissingSubmitsAndRefreshes(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		if r.Header.Get("x-apikey") != "test-secret" {
			t.Error("missing api key")
		}
		switch len(paths) {
		case 1:
			w.WriteHeader(404)
		case 2:
			r.ParseForm()
			if r.Form.Get("url") != "https://example.com/" {
				t.Error("bad submitted URL")
			}
			w.Write([]byte(`{"data":{"id":"analysis-1"}}`))
		case 3:
			w.Write([]byte(`{"data":{"attributes":{"status":"completed","date":1700000000,"stats":{"malicious":2,"suspicious":1,"harmless":5,"undetected":3}}}}`))
		}
	}))
	defer srv.Close()
	client := NewVirusTotalClient("test-secret", srv.Client())
	client.baseURL = srv.URL
	outcome, err := client.Lookup(context.Background(), "https://example.com/")
	if err != nil || outcome.Status != "pending" || outcome.AnalysisID != "analysis-1" {
		t.Fatalf("lookup: %+v %v", outcome, err)
	}
	outcome, err = client.Analysis(context.Background(), outcome.AnalysisID)
	if err != nil || outcome.Status != "completed" || outcome.Result.Malicious != 2 {
		t.Fatalf("analysis: %+v %v", outcome, err)
	}
	if len(paths) != 3 || paths[0] != "GET /urls/aHR0cHM6Ly9leGFtcGxlLmNvbS8" || paths[1] != "POST /urls" || paths[2] != "GET /analyses/analysis-1" {
		t.Fatalf("paths %v", paths)
	}
}

func TestValidateURL(t *testing.T) {
	for _, raw := range []string{"https://user:pass@example.com", "https://example.com/?ToKeN=x", "ftp://example.com", "https://example.com/?%61pikey=x", "https://example.com/?code=x"} {
		if _, _, err := validateURL(raw); err == nil {
			t.Errorf("accepted sensitive or invalid URL %q", raw)
		}
	}
	raw, host, err := validateURL("  https://WWW.Example.com/a?ok=1  ")
	if err != nil || raw != "https://WWW.Example.com/a?ok=1" || host != "www.example.com" {
		t.Fatalf("got %q %q %v", raw, host, err)
	}
}
