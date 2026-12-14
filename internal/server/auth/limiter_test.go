package auth

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func request(remote string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.RemoteAddr = remote

	return req
}

// an attempt that Allow reserved and Succeeded never returned counts as a failure
func TestLoginLimiterCountsOnlyFailures(t *testing.T) {
	limiter := NewLoginLimiter(LoginLimits{MaxFailures: 2, Window: time.Minute, MaxClients: 10})
	client := request("192.0.2.1:1000")

	for range 10 {
		require.True(t, limiter.Allow(client))
		limiter.Succeeded(client)
	}

	require.True(t, limiter.Allow(client))
	require.True(t, limiter.Allow(client))
	require.False(t, limiter.Allow(client), "the client has spent its failures")

	require.True(t, limiter.Allow(request("192.0.2.2:1000")), "another client is unaffected")
}

func TestLoginLimiterIsPerIpv6Network(t *testing.T) {
	limiter := NewLoginLimiter(LoginLimits{MaxFailures: 1, Window: time.Minute, MaxClients: 10})

	require.True(t, limiter.Allow(request("[2001:db8:1:2:3::4]:1000")))

	require.False(t, limiter.Allow(request("[2001:db8:1:2:ffff::9999]:1000")), "the same /64 has to share a budget")
	require.True(t, limiter.Allow(request("[2001:db8:1:3::1]:1000")), "a different /64 is a different client")
}

func TestLoginLimiterDoesNotLimitWithoutAnAddress(t *testing.T) {
	limiter := NewLoginLimiter(LoginLimits{MaxFailures: 1, Window: time.Minute, MaxClients: 10})
	socket := request("@")

	for range 5 {
		require.True(t, limiter.Allow(socket), "a unix socket client has no address to limit by")
	}
}

func TestLoginLimiterFullAndReset(t *testing.T) {
	limiter := NewLoginLimiter(LoginLimits{})
	limiter.resetAt = time.Now().Add(time.Hour)

	addr := netip.MustParseAddr("10.0.0.0")
	for range DefaultMaxClients {
		limiter.failures[addr] = 1
		addr = addr.Next()
	}

	// tracking is full, so a client which is not in it already is blocked rather than tracked
	require.False(t, limiter.Allow(request("192.0.2.1:1000")))

	limiter.resetAt = time.Now().Add(-time.Second)
	require.True(t, limiter.Allow(request("192.0.2.1:1000")))
	assert.Len(t, limiter.failures, 1, "the window has passed, so only the new attempt is tracked")
}

func TestLoginLimits(t *testing.T) {
	limits := LoginLimits{MaxFailures: 1}
	require.Error(t, limits.Validate())
	require.NoError(t, limits.withDefaults().Validate())

	assert.Equal(t, DefaultMaxFailures, LoginLimits{}.withDefaults().MaxFailures)
	assert.Equal(t, DefaultWindow, LoginLimits{}.withDefaults().Window)
	assert.Equal(t, DefaultMaxClients, LoginLimits{}.withDefaults().MaxClients)
}

func TestClientAddr(t *testing.T) {
	proxies, err := ParseTrustedProxies([]string{"127.0.0.1", " 10.0.0.0/8"})
	require.NoError(t, err)

	tests := []struct {
		name, remote, forwarded, want string
	}{
		{"direct", "192.0.2.1:1", "", "192.0.2.1"},
		{"ignores header of untrusted sender", "192.0.2.1:1", "198.51.100.1", "192.0.2.1"},
		{"uses header of trusted proxy", "127.0.0.1:1", "198.51.100.1", "198.51.100.1"},
		{"ignores forged entries", "127.0.0.1:1", "203.0.113.9, 198.51.100.1, 10.1.1.1", "198.51.100.1"},
		{"trusted proxy without header", "127.0.0.1:1", "", "127.0.0.1"},
		{"ipv4 mapped", "[::ffff:127.0.0.1]:1", "198.51.100.1", "198.51.100.1"},
		{"ipv6 network", "[2001:db8:1:2:3::4]:1", "", "2001:db8:1:2::"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := request(tt.remote)
			if tt.forwarded != "" {
				req.Header.Set(headerForwardedFor, tt.forwarded)
			}
			assert.Equal(t, tt.want, clientAddr(req, proxies).String())
		})
	}

	_, err = ParseTrustedProxies([]string{"proxy.local"})
	require.Error(t, err)
}

// failures used to be counted after the response, so parallel requests all passed while the count was 0
func TestLoginLimiterHoldsUnderParallelAttempts(t *testing.T) {
	limiter := NewLoginLimiter(LoginLimits{MaxFailures: 5, Window: time.Minute, MaxClients: 10})

	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if limiter.Allow(request("192.0.2.1:1000")) {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()

	require.Equal(t, int32(5), allowed.Load())
}
