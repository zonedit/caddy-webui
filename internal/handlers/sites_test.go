//go:build cgo

package handlers

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/caddy-webui/caddy-webui/internal/config"
	"github.com/caddy-webui/caddy-webui/internal/database"
)

func TestSiteLifecycle(t *testing.T) {
	dir := t.TempDir()
	if err := database.Open(filepath.Join(dir, "sites.db")); err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	request := func(h http.HandlerFunc, method, path, body string, want int) {
		t.Helper()
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != want {
			t.Fatalf("%d: %s", w.Code, w.Body)
		}
	}
	request(HandleCreateSite, "POST", "/api/sites", `{"domain":"test.example","enabled":false,"proxy_config":{"routes":[{"path":"/api/*","backends":["localhost:9000"],"headers":{"X-Source":"web ui"}}]}}`, 200)
	sites, total, err := database.SearchSites(1, 20, "TEST", "false")
	if err != nil || total != 1 || len(sites) != 1 || sites[0].CreatedAt.IsZero() {
		t.Fatalf("search: %v %v", sites, err)
	}
	binary, err := exec.LookPath("caddy")
	if err != nil {
		t.Skip("install caddy to exercise validation and rollback")
	}
	reject := true
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		data, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/load" || r.Header.Get("Content-Type") != "text/caddyfile" || !strings.Contains(string(data), `header_up X-Source "web ui"`) {
			t.Errorf("unexpected request %s", data)
		}
		if reject {
			w.WriteHeader(400)
		}
	}))
	defer srv.Close()
	old := config.Cfg
	defer func() { config.Cfg = old }()
	path := filepath.Join(dir, "Caddyfile")
	config.Cfg = &config.AppConfig{Caddy: config.CaddyConfig{AdminAPI: srv.URL, BinaryPath: binary, ConfigPath: path}}
	if err := os.WriteFile(path, []byte("previous"), 0600); err != nil {
		t.Fatal(err)
	}
	request(HandleToggleSite, "PUT", "/api/sites/1/toggle", `{"enabled":true}`, 500)
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "previous" || calls != 1 {
		t.Fatalf("rollback %s %v calls %d", data, err, calls)
	}
	site, err := database.GetSiteByID(1)
	if err != nil || site == nil || site.Enabled {
		t.Fatal("DB rollback failed", err)
	}
	reject = false
	request(HandleToggleSite, "PUT", "/api/sites/1/toggle", `{"enabled":true}`, 200)
	site, err = database.GetSiteByID(1)
	if err != nil || site == nil || !site.Enabled || calls != 2 {
		t.Fatal("commit failed", err)
	}
}

func TestFileManager(t *testing.T) {
	dir := t.TempDir()
	if err := database.Open(filepath.Join(dir, "files.db")); err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	old := wwwRoot
	wwwRoot = filepath.Join(dir, "www")
	defer func() { wwwRoot = old }()
	w := httptest.NewRecorder()
	HandleCreateSite(w, httptest.NewRequest("POST", "/api/sites", strings.NewReader(`{"domain":"test.example","enabled":false}`)))
	if w.Code != 200 {
		t.Fatal(w.Body)
	}
	entries := func(method, name string, code int) string {
		t.Helper()
		w := httptest.NewRecorder()
		HandleEntries(w, httptest.NewRequest(method, "/api/files/entries?domain=test.example&path="+name, nil))
		if w.Code != code {
			t.Fatalf("%s %s: %d %s", method, name, w.Code, w.Body)
		}
		return w.Body.String()
	}
	entries("POST", "assets", 200)
	upload := func(code int) {
		t.Helper()
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		form.WriteField("site_domain", "test.example")
		form.WriteField("path", "/assets/")
		f, err := form.CreateFormFile("file", "demo.txt")
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(f, "hello")
		form.Close()
		req := httptest.NewRequest("POST", "/api/files/upload", &body)
		req.Header.Set("Content-Type", form.FormDataContentType())
		w := httptest.NewRecorder()
		HandleFileUpload(w, req)
		if w.Code != code {
			t.Fatalf("upload: %d %s", w.Code, w.Body)
		}
	}
	upload(200)
	upload(409)
	if !strings.Contains(entries("GET", "assets", 200), "demo.txt") {
		t.Fatal("missing file")
	}
	if entries("GET", "assets/demo.txt", 200) != "hello" {
		t.Fatal("download mismatch")
	}
	entries("DELETE", "assets", 409)
	entries("DELETE", "assets/demo.txt", 200)
	entries("DELETE", "assets", 200)
	entries("DELETE", "/", 400)
}
