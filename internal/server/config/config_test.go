package config

import (
	"testing"

	"git.myservermanager.com/varakh/upda/internal/validate"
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
