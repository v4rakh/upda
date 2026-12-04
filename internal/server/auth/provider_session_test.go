package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

// newLoginEngine registers Login the way applyAuthProvider does, deliberately without a recovery
// middleware so a panic in the bind fails the test instead of being turned into a status.
func newLoginEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)

	p := NewSessionProvider("upda", "/",
		NewStaticUserPasswordValidator(map[string]string{"alice": "secret"}),
		cookie.NewStore([]byte("test-secret")))

	r := gin.New()
	for _, m := range p.PublicMiddleware() {
		r.Use(m)
	}
	r.POST("/login", func(c *gin.Context) {
		status, err := p.Login(c)
		if err != nil {
			c.AbortWithStatus(status)
			return
		}
		c.Status(status)
	})

	return r
}

// TestLoginBodyShapes pins the status for every body shape. A body of exactly "null" used to bind
// successfully into a nil pointer and panic, which the recovery middleware turned into a 500.
func TestLoginBodyShapes(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		// "null" decodes into the zero value rather than failing, so it lands on the same status as "{}"
		{"null", "null", http.StatusForbidden},
		{"empty", "", http.StatusBadRequest},
		{"array", "[]", http.StatusBadRequest},
		{"string", `"alice"`, http.StatusBadRequest},
		{"number", "123", http.StatusBadRequest},
		{"boolean", "true", http.StatusBadRequest},
		{"empty object", "{}", http.StatusForbidden},
		{"unknown user", `{"username":"bob","password":"secret"}`, http.StatusForbidden},
		{"wrong password", `{"username":"alice","password":"wrong"}`, http.StatusForbidden},
		{"valid credentials", `{"username":"alice","password":"secret"}`, http.StatusNoContent},
	}

	r := newLoginEngine()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			if w.Code != tt.want {
				t.Errorf("status = %d, want %d", w.Code, tt.want)
			}
		})
	}
}

// TestLoginSetsSessionCookie makes sure the value-typed bind target still produces a session.
func TestLoginSetsSessionCookie(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"username":"alice","password":"secret"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	newLoginEngine().ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusNoContent)
	}
	if len(w.Result().Cookies()) != 1 {
		t.Errorf("cookies = %d, want 1", len(w.Result().Cookies()))
	}
}
