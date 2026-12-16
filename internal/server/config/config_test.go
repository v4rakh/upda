package config

import (
	"strings"
	"testing"

	"git.myservermanager.com/varakh/upda/internal/validate"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/sethvargo/go-envconfig/v2"
	"github.com/stretchr/testify/require"
)

func TestAuthSessionCredentialsValidation(t *testing.T) {
	tests := []struct {
		name        string
		credentials string
		wantErr     bool
	}{
		{name: "single entry", credentials: "alice|secret"},
		{name: "multiple entries", credentials: "alice|secret;bob|hunter2"},
		{name: "empty", credentials: "", wantErr: true},
		{name: "missing password", credentials: "alice|", wantErr: true},
		{name: "missing username", credentials: "|secret", wantErr: true},
		{name: "missing username and password", credentials: "|", wantErr: true},
		{name: "blank password", credentials: "alice| ", wantErr: true},
		{name: "blank username", credentials: " |secret", wantErr: true},
		{name: "one invalid among valid entries", credentials: "alice|secret;bob|", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("AUTH_SESSION_SECRET", "session-secret")
			t.Setenv("AUTH_SESSION_PROVIDER", "credentials")
			t.Setenv("AUTH_SESSION_CREDENTIALS", tt.credentials)

			var auth Auth
			require.NoError(t, envconfig.Process(t.Context(), &auth))

			err := validate.ValidOrError(auth)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestAuthTypeValidation(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr bool
	}{
		{name: "session", env: map[string]string{"AUTH_SESSION_SECRET": "s", "AUTH_SESSION_USER": "u", "AUTH_SESSION_PASSWORD": "p"}},
		{name: "session without secret", env: map[string]string{"AUTH_SESSION_USER": "u", "AUTH_SESSION_PASSWORD": "p"}, wantErr: true},
		{name: "session without user", env: map[string]string{"AUTH_SESSION_SECRET": "s"}, wantErr: true},
		{name: "oidc needs nothing of session", env: map[string]string{"AUTH_TYPE": "oidc", "AUTH_OIDC_ISSUER_URL": "https://idp.example.com", "AUTH_OIDC_CLIENT_ID": "upda"}},
		{name: "oidc without issuer", env: map[string]string{"AUTH_TYPE": "oidc", "AUTH_OIDC_CLIENT_ID": "upda"}, wantErr: true},
		{name: "oidc with issuer not a url", env: map[string]string{"AUTH_TYPE": "oidc", "AUTH_OIDC_ISSUER_URL": "idp", "AUTH_OIDC_CLIENT_ID": "upda"}, wantErr: true},
		{name: "oidc without client id", env: map[string]string{"AUTH_TYPE": "oidc", "AUTH_OIDC_ISSUER_URL": "https://idp.example.com"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			var auth Auth
			require.NoError(t, envconfig.Process(t.Context(), &auth))

			err := validate.ValidOrError(auth)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestValidateCors(t *testing.T) {
	tests := []struct {
		name    string
		origins []string
		wantErr bool
	}{
		{name: "allow all", origins: []string{"*"}},
		{name: "single origin", origins: []string{"https://app.example.com"}},
		{name: "several origins", origins: []string{"https://app.example.com", "http://localhost:3000"}},
		{name: "allow all mixed with an origin", origins: []string{"*", "https://app.example.com"}, wantErr: true},
		{name: "wildcard subdomain", origins: []string{"https://*.example.com"}, wantErr: true},
		{name: "wildcard suffix", origins: []string{"https://app.example.*"}, wantErr: true},
		{name: "unanchored regex", origins: []string{`/https://app\.example\.com/`}, wantErr: true},
		{name: "anchored regex", origins: []string{`/^https://app\.example\.com$/`}, wantErr: true},
		{name: "regex with flag", origins: []string{`/https://app\.example\.com/i`}, wantErr: true},
		{name: "one invalid among valid entries", origins: []string{"https://app.example.com", "https://*.example.com"}, wantErr: true},
		// gin-contrib/cors panics on both of these, so they have to be caught here
		{name: "no origin at all", origins: []string{}, wantErr: true},
		{name: "origin without a scheme", origins: []string{"app.example.com"}, wantErr: true},
		{name: "origin with a foreign scheme", origins: []string{"ws://app.example.com"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCors(&Cors{AllowOrigins: tt.origins})
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestValidateAuth(t *testing.T) {
	domain := "example.com"
	blank := ""

	tests := []struct {
		name    string
		auth    Auth
		wantErr bool
	}{
		{name: "host prefix with compatible defaults", auth: Auth{SessionCookieName: "__Host-UPDA_SESSION", SessionCookieSecure: true, SessionCookiePath: "/"}},
		{name: "host prefix with a blank domain", auth: Auth{SessionCookieName: "__Host-UPDA_SESSION", SessionCookieSecure: true, SessionCookiePath: "/", SessionCookieDomain: &blank}},
		{name: "plain name needs nothing", auth: Auth{SessionCookieName: "UPDA_SESSION", SessionCookiePath: "/sub"}},
		{name: "plain name with a domain", auth: Auth{SessionCookieName: "UPDA_SESSION", SessionCookieDomain: &domain}},
		{name: "host prefix without secure", auth: Auth{SessionCookieName: "__Host-UPDA_SESSION", SessionCookiePath: "/"}, wantErr: true},
		{name: "host prefix with a sub path", auth: Auth{SessionCookieName: "__Host-UPDA_SESSION", SessionCookieSecure: true, SessionCookiePath: "/sub"}, wantErr: true},
		{name: "host prefix with a domain", auth: Auth{SessionCookieName: "__Host-UPDA_SESSION", SessionCookieSecure: true, SessionCookiePath: "/", SessionCookieDomain: &domain}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateAuth(&tt.auth)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestSessionCookieNameDefaultCarriesHostPrefix(t *testing.T) {
	t.Setenv("AUTH_SESSION_SECRET", "session-secret")
	t.Setenv("AUTH_SESSION_USER", "alice")
	t.Setenv("AUTH_SESSION_PASSWORD", "secret")

	var auth Auth
	require.NoError(t, envconfig.Process(t.Context(), &auth))

	require.Equal(t, "__Host-UPDA_SESSION", auth.SessionCookieName)
	require.NoError(t, validateAuth(&auth), "the shipped defaults must satisfy the prefix")
}

// "prefer" encrypts where the server supports TLS and falls back where it does not, so nothing breaks
func TestDatabaseSslDefaults(t *testing.T) {
	var db Database
	require.NoError(t, envconfig.Process(t.Context(), &db))
	require.Equal(t, "prefer", db.PostgresSslMode)
	require.Empty(t, db.PostgresSslRootCert)

	t.Setenv("DB_POSTGRES_SSL_MODE", "yes-please")
	var invalid Database
	require.NoError(t, envconfig.Process(t.Context(), &invalid))
	require.Error(t, validate.ValidOrError(invalid))
}

func TestDefaultCsp(t *testing.T) {
	require.Equal(t, defaultCspValue, defaultCsp(&Auth{Type: "session", OidcIssuerUrl: "https://idp.example.com"}))
	require.Equal(t, defaultCspValue, defaultCsp(&Auth{Type: "oidc", OidcIssuerUrl: ""}))

	csp := defaultCsp(&Auth{Type: "oidc", OidcIssuerUrl: "https://idp.example.com/realms/upda"})
	require.Contains(t, csp, "connect-src 'self' https://idp.example.com;")
	require.Contains(t, csp, "frame-src 'self' https://idp.example.com")
	require.Contains(t, csp, "script-src 'self';", "nothing else is widened")
}

// AES only accepts these key sizes, so any other secret broke the first encrypted write at runtime
func TestValidateSecret(t *testing.T) {
	for _, n := range []int{16, 24, 32} {
		require.NoError(t, validateSecret(&Secret{Secret: strings.Repeat("k", n)}))
	}
	for _, n := range []int{1, 30, 64} {
		require.Error(t, validateSecret(&Secret{Secret: strings.Repeat("k", n)}))
	}
}

// the error middleware logs through log.Ctx on a request context that carries no logger
func TestConfigureLoggerEnablesContextLogging(t *testing.T) {
	var lc Logging
	require.NoError(t, envconfig.Process(t.Context(), &lc))
	configureLogger(&lc)

	require.NotEqual(t, zerolog.Disabled, log.Ctx(t.Context()).GetLevel())
}
