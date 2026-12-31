package server

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

// request sends one request to a server that holds a small fake web page.
func request(t *testing.T, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	static := fstest.MapFS{
		"index.html":    {Data: []byte("<h1>TechTodo</h1>")},
		"assets/app.js": {Data: []byte("console.log('app')")},
	}
	rec := httptest.NewRecorder()
	New(static).ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestHealthReturnsOK(t *testing.T) {
	rec := request(t, http.MethodGet, "/api/health")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	mediaType, _, err := mime.ParseMediaType(rec.Header().Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", rec.Header().Get("Content-Type"))
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("status field = %q, want \"ok\"", body["status"])
	}
}

func TestUnknownAPIPathIsNotFound(t *testing.T) {
	rec := request(t, http.MethodGet, "/api/missing")

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestServesWebPage(t *testing.T) {
	tests := []struct{ path, want string }{
		{"/", "<h1>TechTodo</h1>"},
		{"/assets/app.js", "console.log('app')"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := request(t, http.MethodGet, tt.path)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if !strings.Contains(rec.Body.String(), tt.want) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), tt.want)
			}
		})
	}
}
