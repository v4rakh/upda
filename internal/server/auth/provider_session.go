package auth

import (
	"fmt"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

const (
	sessionKeyAuthenticated     = "isAuthenticated"
	sessionKeyPreferredUsername = "preferredUsername"
	routeLogin                  = "/login"
	routeLogout                 = "/logout"
	routeProfile                = "/profile"
)

type SessionProvider struct {
	config         *ProviderConfig
	cookieName     string
	cookiePath     string
	sessionOptions sessions.Options
	validator      Validator
	store          cookie.Store
}

func NewSessionProvider(cookieName string, cookiePath string, sessionOptions sessions.Options, validator Validator, store sessions.Store) Provider {
	return &SessionProvider{config: &ProviderConfig{
		HasLoginRoute:   true,
		HasLogoutRoute:  true,
		HasProfileRoute: true,
		LoginPath:       routeLogin,
		LogoutPath:      routeLogout,
		ProfilePath:     routeProfile,
		LoginMethod:     http.MethodPost,
		LogoutMethod:    http.MethodPost,
		ProfileMethod:   http.MethodGet,
	}, cookieName: cookieName, cookiePath: cookiePath, sessionOptions: sessionOptions, store: store, validator: validator}
}

func (p *SessionProvider) Config() *ProviderConfig {
	return p.config
}

func (p *SessionProvider) PublicMiddleware() []gin.HandlerFunc {
	return []gin.HandlerFunc{p.sessionMiddleware()}
}

func (p *SessionProvider) ProtectedMiddleware() []gin.HandlerFunc {
	return []gin.HandlerFunc{p.sessionMiddleware()}
}

func (p *SessionProvider) IsAuthenticated(c *gin.Context, passThroughFunc ...ProviderPassThroughFunc) bool {
	for _, passFn := range passThroughFunc {
		if passFn(c) {
			return true
		}
	}

	session := sessions.Default(c)
	sessionIsAuthenticated := session.Get(sessionKeyAuthenticated)
	sessionPreferredUsername := session.Get(sessionKeyPreferredUsername)

	if sessionIsAuthenticated == nil || sessionPreferredUsername == nil {
		return false
	}

	// Credentials can be removed from the configuration while a session is still live, so the identity the
	// session carries is re-checked on every request rather than trusted until the cookie expires.
	username, ok := sessionPreferredUsername.(string)
	if !ok || !p.validator.IsPermitted(username) {
		return false
	}

	return true
}

func (p *SessionProvider) Login(c *gin.Context) (int, error) {
	// bind into a value: a pointer target makes a body of "null" bind successfully and panic in the validator
	var req UserCredentials

	if err := c.ShouldBindJSON(&req); err != nil {
		return http.StatusBadRequest, errCredentialsBind
	}
	if ok := p.validator.Validate(&req); !ok {
		return http.StatusForbidden, errForbidden
	}

	session := sessions.Default(c)

	// Rotate the session rather than authenticating the one the request arrived with. The store resolves
	// the stored session by the request cookie, so dropping it first makes the save below mint a fresh
	// identifier. Without this, a session planted before login becomes an authenticated one.
	if _, err := c.Request.Cookie(p.cookieName); err == nil {
		deleteOptions := p.sessionOptions
		deleteOptions.MaxAge = -1

		session.Clear()
		session.Options(deleteOptions)

		if err := session.Save(); err != nil {
			return http.StatusInternalServerError, fmt.Errorf("could not discard previous session: %w", err)
		}

		session.Options(p.sessionOptions)
	}
	session.Set(sessionKeyAuthenticated, true)
	session.Set(sessionKeyPreferredUsername, req.Username)

	if err := session.Save(); err != nil {
		return http.StatusInternalServerError, fmt.Errorf("could not create session for '%s': %w", session, err)
	}

	return http.StatusNoContent, nil
}

func (p *SessionProvider) Logout(c *gin.Context) (int, error) {
	// The delete keeps every attribute of the cookie it replaces, only expiring it. A browser refuses a
	// Set-Cookie for a name carrying the __Host- prefix unless it is Secure, so bare options here would
	// leave the cookie in place instead of removing it.
	deleteOptions := p.sessionOptions
	deleteOptions.MaxAge = -1

	session := sessions.Default(c)
	// marks the session as "written"
	session.Set(sessionKeyAuthenticated, false)
	session.Set(sessionKeyPreferredUsername, nil)
	session.Options(deleteOptions)

	if err := session.Save(); err != nil {
		return http.StatusInternalServerError, fmt.Errorf("could not logout session %w", err)
	}
	session.Clear()

	return http.StatusNoContent, nil
}

func (p *SessionProvider) Profile(c *gin.Context) (*Profile, int, error) {
	session := sessions.Default(c)
	sessionPreferredUsername := session.Get(sessionKeyPreferredUsername)

	if sessionPreferredUsername == nil {
		return nil, http.StatusInternalServerError, errProfileEmpty
	}

	return &Profile{PreferredUsername: sessionPreferredUsername.(string)}, http.StatusOK, nil
}

func (p *SessionProvider) RouteContext(c *gin.Context) (*Profile, error) {
	session := sessions.Default(c)
	sessionPreferredUsername := session.Get(sessionKeyPreferredUsername)

	if sessionPreferredUsername == nil {
		return nil, errProfileEmpty
	}

	return &Profile{PreferredUsername: sessionPreferredUsername.(string)}, nil
}

func (p *SessionProvider) sessionMiddleware() gin.HandlerFunc {
	return sessions.Sessions(p.cookieName, p.store)
}
