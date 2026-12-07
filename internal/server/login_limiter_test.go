package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"git.myservermanager.com/varakh/upda/internal/server/auth"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func newLoginTestEngine(limits *auth.LoginLimits) *gin.Engine {
	gin.SetMode(gin.TestMode)

	r := New().newEngine(nil, middlewareErrorTransformer())
	public := r.Group("/api/v1")
	protected := r.Group("/api/v1")

	var loginMiddleware []gin.HandlerFunc
	if limits != nil {
		loginMiddleware = append(loginMiddleware, middlewareLoginLimiter(auth.NewLoginLimiter(*limits)))
	}

	New().applyAuthProvider(auth.NewSessionProvider("upda", "/", testSessionOptions,
		auth.NewStaticUserPasswordValidator(map[string]string{"alice": "secret"}),
		cookie.NewStore([]byte("test-secret"))), public, protected, loginMiddleware...)

	return r
}

func postLogin(r *gin.Engine, remote string, password string, forwardedFor string) int {
	body := `{"username":"alice","password":"` + password + `"}`

	req := httptest.NewRequest(http.MethodPost, "/api/v1/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = remote
	if forwardedFor != "" {
		req.Header.Set("X-Forwarded-For", forwardedFor)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	return w.Code
}

func TestLoginIsLimitedAfterFailures(t *testing.T) {
	r := newLoginTestEngine(&auth.LoginLimits{MaxFailures: 2, Window: time.Minute, MaxClients: 10})

	require.Equal(t, http.StatusForbidden, postLogin(r, "192.0.2.1:1000", "wrong", ""))
	require.Equal(t, http.StatusForbidden, postLogin(r, "192.0.2.1:1001", "wrong", ""))
	require.Equal(t, http.StatusTooManyRequests, postLogin(r, "192.0.2.1:1002", "wrong", ""),
		"the client spent its failures, so the credential is not even looked at")

	// the right credential does not get the blocked client back in either
	require.Equal(t, http.StatusTooManyRequests, postLogin(r, "192.0.2.1:1002", "secret", ""))

	// SERVER_TRUSTED_PROXIES is empty here, so a forwarding header buys no fresh budget
	require.Equal(t, http.StatusTooManyRequests, postLogin(r, "192.0.2.1:1002", "wrong", "198.51.100.1"))

	require.Equal(t, http.StatusNoContent, postLogin(r, "192.0.2.2:1000", "secret", ""), "another client is unaffected")
}

// a shared address behind a proxy must not run into the limit by working normally
func TestLoginSuccessDoesNotSpendTheBudget(t *testing.T) {
	r := newLoginTestEngine(&auth.LoginLimits{MaxFailures: 2, Window: time.Minute, MaxClients: 10})

	for range 20 {
		require.Equal(t, http.StatusNoContent, postLogin(r, "192.0.2.1:1000", "secret", ""))
	}

	require.Equal(t, http.StatusForbidden, postLogin(r, "192.0.2.1:1000", "wrong", ""))
	require.Equal(t, http.StatusForbidden, postLogin(r, "192.0.2.1:1000", "wrong", ""))
	require.Equal(t, http.StatusTooManyRequests, postLogin(r, "192.0.2.1:1000", "wrong", ""))
}

// AUTH_LOGIN_LIMIT_ENABLED=false adds no middleware at all
func TestLoginWithoutLimiterIsUnlimited(t *testing.T) {
	r := newLoginTestEngine(nil)

	for range 10 {
		require.Equal(t, http.StatusForbidden, postLogin(r, "192.0.2.1:1000", "wrong", ""))
	}
}

// the content-type gate answers before the credential is read, so that is not a guess
func TestLoginLimiterIgnoresABadRequest(t *testing.T) {
	r := newLoginTestEngine(&auth.LoginLimits{MaxFailures: 1, Window: time.Minute, MaxClients: 10})

	for range 5 {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/login", strings.NewReader("not json"))
		req.Header.Set("Content-Type", "text/plain")
		req.RemoteAddr = "192.0.2.1:1000"
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
	}

	require.Equal(t, http.StatusForbidden, postLogin(r, "192.0.2.1:1000", "wrong", ""))
}
