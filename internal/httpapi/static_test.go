package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestStaticFiles(t *testing.T) {
	handler := staticFiles(fstest.MapFS{
		"index.html":       {Data: []byte("home")},
		"assets/app-1a.js": {Data: []byte("script")},
	})
	tests := []struct{ path, body, cache string }{
		{"/", "home", "no-cache"},
		{"/accounts", "home", "no-cache"},
		{"/assets", "home", "no-cache"},
		{"/assets/app-1a.js", "script", "public, max-age=31536000, immutable"},
	}
	for _, tt := range tests {
		r := httptest.NewRequest("GET", "/", nil)
		r.URL.Path = tt.path
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 200 || w.Body.String() != tt.body || w.Header().Get("Cache-Control") != tt.cache {
			t.Errorf("%s = %d %q %q", tt.path, w.Code, w.Body, w.Header().Get("Cache-Control"))
		}
		if !strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'self'") {
			t.Errorf("%s has no content security policy", tt.path)
		}
	}

	r := httptest.NewRequest("GET", "/", nil)
	r.URL.Path = "/../secret"
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 400 {
		t.Errorf("path outside the app = %d", w.Code)
	}
}
