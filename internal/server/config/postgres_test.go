package config

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

// TestPostgresDsnEscapesCredentials pins the escaping the URL form provides. The keyword list it replaced was
// built with fmt.Sprintf, where a password holding a space or a quote malformed the connection string, and one
// shaped like a keyword overrode the parameters written after it, because a later keyword wins.
func TestPostgresDsnEscapesCredentials(t *testing.T) {
	tests := []struct {
		name     string
		password string
	}{
		{name: "plain", password: "secret"},
		{name: "with a space", password: "pass word"},
		{name: "with a quote", password: "pass'word"},
		{name: "with an at sign and a slash", password: "p@ss/word"},
		{name: "shaped like keywords", password: "secret host=attacker.example sslmode=disable"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &Database{
				PostgresHost:     "db.example.com",
				PostgresPort:     5432,
				PostgresName:     "upda",
				PostgresUser:     "upda-user",
				PostgresPassword: tt.password,
				PostgresTimeZone: "Etc/UTC",
			}

			cfg, err := pgx.ParseConfig(postgresDsn(db))
			require.NoError(t, err)

			require.Equal(t, "db.example.com", cfg.Host)
			require.Equal(t, uint16(5432), cfg.Port)
			require.Equal(t, "upda", cfg.Database)
			require.Equal(t, "upda-user", cfg.User)
			require.Equal(t, tt.password, cfg.Password)
			require.Equal(t, "Etc/UTC", cfg.RuntimeParams["TimeZone"])
		})
	}
}
