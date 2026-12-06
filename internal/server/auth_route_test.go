package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.myservermanager.com/varakh/upda/internal/server/auth"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

const testLoginBody = `{"username":"alice","password":"secret"}`

// testSessionOptions carries the attributes a deployed session cookie has, which a cookie named with the
// __Host- prefix requires a browser to accept it
var testSessionOptions = sessions.Options{
	Path:     "/",
	MaxAge:   3600,
	Secure:   true,
	HttpOnly: true,
	SameSite: http.SameSiteStrictMode,
}

// newAuthTestEngine wires a real session provider through applyAuthProvider, the same call Start makes.
func newAuthTestEngine() *gin.Engine {
	return newAuthTestEngineWith(map[string]string{"alice": "secret"})
}

// newAuthTestEngineWith builds the same engine over a given credential set. The store keys are fixed, so a
// cookie minted by one engine is readable by another, which is how a revoked credential can be exercised.
func newAuthTestEngineWith(permitted map[string]string) *gin.Engine {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(middlewareErrorTransformer())

	public := r.Group("/api/v1")
	protected := r.Group("/api/v1")

	// the options mirror a deployed cookie, so that what logout sends can be compared against them
	New().applyAuthProvider(auth.NewSessionProvider("upda", "/", testSessionOptions,
		auth.NewStaticUserPasswordValidator(permitted),
		cookie.NewStore([]byte("test-secret"))), public, protected)

	return r
}

// TestLoginRequiresJsonContentType covers the gate that keeps the login route out of reach of a
// cross-site form, which can only send text/plain, multipart or urlencoded.
func TestLoginRequiresJsonContentType(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		want        int
	}{
		{"json", "application/json", http.StatusNoContent},
		{"json with charset", "application/json; charset=utf-8", http.StatusNoContent},
		{"plain text", "text/plain", http.StatusBadRequest},
		{"form urlencoded", "application/x-www-form-urlencoded", http.StatusBadRequest},
		{"multipart", "multipart/form-data; boundary=x", http.StatusBadRequest},
		{"absent", "", http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/login", strings.NewReader(testLoginBody))
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}
			w := httptest.NewRecorder()

			newAuthTestEngine().ServeHTTP(w, req)

			if w.Code != tt.want {
				t.Errorf("status = %d, want %d", w.Code, tt.want)
			}

			// a rejected request must not mint a session
			cookies := len(w.Result().Cookies())
			if tt.want == http.StatusNoContent && cookies != 1 {
				t.Errorf("cookies = %d, want 1", cookies)
			}
			if tt.want != http.StatusNoContent && cookies != 0 {
				t.Errorf("cookies = %d, want 0", cookies)
			}
		})
	}
}

// TestLogoutIsPostOnly covers logout being a POST. As a GET it was reachable by plain navigation, so a
// cross-site page could log an operator out wherever the session cookie is not SameSite=strict.
func TestLogoutIsPostOnly(t *testing.T) {
	r := newAuthTestEngine()

	login := httptest.NewRequest(http.MethodPost, "/api/v1/login", strings.NewReader(testLoginBody))
	login.Header.Set("Content-Type", "application/json")
	loginRecorder := httptest.NewRecorder()
	r.ServeHTTP(loginRecorder, login)

	if loginRecorder.Code != http.StatusNoContent {
		t.Fatalf("login status = %d, want %d", loginRecorder.Code, http.StatusNoContent)
	}
	cookies := loginRecorder.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("login cookies = %d, want 1", len(cookies))
	}

	t.Run("post logs out", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/logout", nil)
		req.AddCookie(cookies[0])
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		if w.Code != http.StatusNoContent {
			t.Errorf("status = %d, want %d", w.Code, http.StatusNoContent)
		}

		// A browser drops a Set-Cookie for a name carrying the __Host- prefix unless it is Secure with
		// Path=/, so the expired cookie has to keep the attributes of the one it replaces or the session
		// cookie simply stays where it is.
		out := w.Result().Cookies()
		if len(out) != 1 {
			t.Fatalf("logout cookies = %d, want 1", len(out))
		}
		if out[0].MaxAge > 0 {
			t.Errorf("MaxAge = %d, want the cookie to be expired", out[0].MaxAge)
		}
		if !out[0].Secure || !out[0].HttpOnly || out[0].Path != testSessionOptions.Path {
			t.Errorf("logout cookie = %+v, want Secure, HttpOnly and Path %q", out[0], testSessionOptions.Path)
		}
	})

	t.Run("get is not routed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/logout", nil)
		req.AddCookie(cookies[0])
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		if w.Code == http.StatusNoContent {
			t.Error("status = 204, want logout to be unreachable by GET")
		}
	})
}

// TestSessionDoesNotOutliveCredential covers a credential being removed from the configuration while a
// session is live. The session used to stay valid until the cookie expired, up to AUTH_SESSION_COOKIE_MAX_AGE.
func TestSessionDoesNotOutliveCredential(t *testing.T) {
	login := httptest.NewRequest(http.MethodPost, "/api/v1/login", strings.NewReader(testLoginBody))
	login.Header.Set("Content-Type", "application/json")
	loginRecorder := httptest.NewRecorder()
	newAuthTestEngine().ServeHTTP(loginRecorder, login)

	if loginRecorder.Code != http.StatusNoContent {
		t.Fatalf("login status = %d, want %d", loginRecorder.Code, http.StatusNoContent)
	}
	session := loginRecorder.Result().Cookies()[0]

	profile := func(r *gin.Engine) int {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/profile", nil)
		req.AddCookie(session)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}

	t.Run("while the credential is configured", func(t *testing.T) {
		if code := profile(newAuthTestEngine()); code != http.StatusOK {
			t.Errorf("status = %d, want %d", code, http.StatusOK)
		}
	})

	t.Run("after the credential is removed", func(t *testing.T) {
		if code := profile(newAuthTestEngineWith(map[string]string{"bob": "hunter2"})); code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", code, http.StatusUnauthorized)
		}
	})

	t.Run("after every credential is removed", func(t *testing.T) {
		if code := profile(newAuthTestEngineWith(map[string]string{})); code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", code, http.StatusUnauthorized)
		}
	})
}
