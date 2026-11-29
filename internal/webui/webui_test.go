package webui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestHandler(t *testing.T) {
	root := fstest.MapFS{
		"index.html":           {Data: []byte("<html>spa</html>")},
		"_nuxt/app.js":         {Data: []byte("console.log(1)")},
		"manifest.webmanifest": {Data: []byte("{}")},
	}
	h := Handler(root)

	cases := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{"root serves index", http.MethodGet, "/", http.StatusOK, "spa"},
		{"asset", http.MethodGet, "/_nuxt/app.js", http.StatusOK, "console.log(1)"},
		{"client route falls back to index", http.MethodGet, "/loads/42", http.StatusOK, "spa"},
		{"missing asset is 404", http.MethodGet, "/_nuxt/missing.js", http.StatusNotFound, ""},
		{"post rejected", http.MethodPost, "/", http.StatusMethodNotAllowed, ""},
		{"manifest", http.MethodGet, "/manifest.webmanifest", http.StatusOK, "{}"},
		{"head on client route", http.MethodHead, "/basket", http.StatusOK, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.path == "/manifest.webmanifest" && rec.Header().Get("Content-Type") != "application/manifest+json" {
				t.Fatalf("manifest content-type = %q", rec.Header().Get("Content-Type"))
			}
			if strings.HasPrefix(tc.path, "/_nuxt/") && rec.Code == http.StatusOK && !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
				t.Fatalf("hashed assets must be immutable: %q", rec.Header().Get("Cache-Control"))
			}
			if tc.wantBody != "" && !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Fatalf("body = %q, want contains %q", rec.Body.String(), tc.wantBody)
			}
		})
	}
}

func TestHandlerWithoutBuild(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler(fstest.MapFS{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}
