package sessiongormstore

import (
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gorilla/securecookie"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wader/gormstore/v2"
)

// Concurrent requests load their sessions through one store; under -race this fails if New writes shared state again.
func TestGormStore_NewConcurrently(t *testing.T) {
	store := &gormStore{Store: &gormstore.Store{
		Codecs: securecookie.CodecsFromPairs([]byte("0123456789abcdef0123456789abcdef")),
	}}
	store.Options(sessions.Options{MaxAge: 3600})

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			// a cookie which does not decode is a new session, as in the library, and never reaches the database
			r := httptest.NewRequest("GET", "/", nil)
			r.Header.Set("Cookie", "s=garbage")
			session, err := store.New(r, "s")
			assert.NoError(t, err)
			assert.True(t, session.IsNew)
			assert.Equal(t, 3600, session.Options.MaxAge)
		})
	}
	wg.Wait()
	require.Equal(t, 3600, store.SessionOpts.MaxAge)
}
