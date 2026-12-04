package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// testRedisPassword holds the characters that break URL parsing, which is how the previous DSN based
// construction ended up reporting the whole connection string - credentials included - in its error.
const (
	testRedisUsername = "redis-user"
	testRedisPassword = "p@ss/word?with#specials"
)

func TestNewRedisClient(t *testing.T) {
	// nothing listens on port 1, so the ping is refused immediately rather than waiting for a timeout
	newLock := func() *Lock {
		return &Lock{
			RedisHost:     "127.0.0.1",
			RedisPort:     1,
			RedisDbName:   0,
			RedisUsername: testRedisUsername,
			RedisPassword: testRedisPassword,
		}
	}

	t.Run("blank name", func(t *testing.T) {
		_, err := NewRedisClient("", newLock())
		require.Error(t, err)
	})

	t.Run("missing configuration", func(t *testing.T) {
		_, err := NewRedisClient("upda-test", nil)
		require.Error(t, err)
	})

	t.Run("unreachable server never reports the credentials", func(t *testing.T) {
		_, err := NewRedisClient("upda-test", newLock())

		require.Error(t, err)
		require.Contains(t, err.Error(), "failed to connect to REDIS")
		require.NotContains(t, err.Error(), testRedisPassword)
		require.NotContains(t, err.Error(), testRedisUsername)
		require.NotContains(t, err.Error(), "redis://")
	})

	t.Run("credentials with URL significant characters are accepted", func(t *testing.T) {
		// the DSN form could not represent these without escaping; direct options take them verbatim
		_, err := NewRedisClient("upda-test", newLock())

		require.Error(t, err)
		require.NotContains(t, err.Error(), "parse")
	})
}
