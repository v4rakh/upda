package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	ginstatic "github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
)

// /ui/assets is a directory, which used to answer 500 because copying it failed
func TestMiddlewareFSRewrite(t *testing.T) {
	gin.SetMode(gin.TestMode)

	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	r := gin.New()
	r.Use(middlewareFSRewrite("/ui", ginstatic.LocalFile(dir, false)))

	tests := []struct {
		path string
		want int
	}{
		{"/ui/assets/app.js", http.StatusOK},
		{"/ui/assets", http.StatusNotFound},
		{"/ui/missing.js", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.path, nil))

			if w.Code != tt.want {
				t.Errorf("status = %d, want %d", w.Code, tt.want)
			}
		})
	}
}
