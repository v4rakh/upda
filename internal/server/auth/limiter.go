package auth

import (
	"cmp"
	"errors"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

const (
	DefaultMaxFailures = 5
	DefaultWindow      = time.Minute
	DefaultMaxClients  = 10_000

	ipv6ClientBits     = 64
	headerForwardedFor = "X-Forwarded-For"
)

var ErrTooManyLogins = errors.New("too many login attempts, try again later")

// LoginLimits configures how failed logins are limited, zero values meaning the defaults.
type LoginLimits struct {
	MaxFailures int           // Failed logins per client within Window before it is blocked
	Window      time.Duration // Time after which all failed logins are forgotten
	MaxClients  int           // Clients with failed logins to track, others are blocked when exceeded

	TrustedProxies []netip.Prefix // senders whose X-Forwarded-For is believed
}

func (c LoginLimits) Validate() error {
	if c.MaxFailures <= 0 || c.Window <= 0 || c.MaxClients <= 0 {
		return errors.New("login limits must be greater than 0")
	}
	return nil
}

func (c LoginLimits) withDefaults() LoginLimits {
	c.MaxFailures = cmp.Or(c.MaxFailures, DefaultMaxFailures)
	c.Window = cmp.Or(c.Window, DefaultWindow)
	c.MaxClients = cmp.Or(c.MaxClients, DefaultMaxClients)
	return c
}

type LoginLimiter struct {
	limits LoginLimits

	mu       sync.Mutex
	failures map[netip.Addr]int
	resetAt  time.Time
}

func NewLoginLimiter(limits LoginLimits) *LoginLimiter {
	limits = limits.withDefaults()

	return &LoginLimiter{
		limits:   limits,
		failures: make(map[netip.Addr]int),
		// the window starts here, so a failure recorded before the first Allow is not forgotten right away
		resetAt: time.Now().Add(limits.Window),
	}
}

// Allow reserves an attempt for the client and reports whether it may try to log in. The attempt counts as
// failed until Succeeded returns it, so parallel requests cannot all pass while the count is still low.
func (l *LoginLimiter) Allow(r *http.Request) bool {
	client := clientAddr(r, l.limits.TrustedProxies)

	l.mu.Lock()
	defer l.mu.Unlock()

	if now := time.Now(); now.After(l.resetAt) {
		clear(l.failures)
		l.resetAt = now.Add(l.limits.Window)
	}

	// Unix socket clients have no address
	if !client.IsValid() {
		return true
	}

	count, tracked := l.failures[client]
	if count >= l.limits.MaxFailures || (!tracked && len(l.failures) >= l.limits.MaxClients) {
		return false
	}

	l.failures[client]++
	return true
}

// Succeeded returns the attempt Allow reserved, for any outcome other than rejected credentials.
// It does nothing when a window reset already dropped the reservation.
func (l *LoginLimiter) Succeeded(r *http.Request) {
	client := clientAddr(r, l.limits.TrustedProxies)
	if !client.IsValid() {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if count, tracked := l.failures[client]; tracked {
		if count <= 1 {
			delete(l.failures, client)
		} else {
			l.failures[client] = count - 1
		}
	}
}

// X-Forwarded-For can be forged, so it is only followed as long as the sender is a trusted proxy.
func clientAddr(r *http.Request, trustedProxies []netip.Prefix) netip.Addr {
	remote, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}
	}
	addr := remote.Addr().Unmap().WithZone("")

	forwarded := strings.Split(strings.Join(r.Header.Values(headerForwardedFor), ","), ",")
	for i := len(forwarded) - 1; i >= 0 && isTrusted(addr, trustedProxies); i-- {
		next, err := netip.ParseAddr(strings.TrimSpace(forwarded[i]))
		if err != nil {
			break
		}
		addr = next.Unmap().WithZone("")
	}

	// A single client usually owns a whole IPv6 network
	if addr.Is6() {
		return netip.PrefixFrom(addr, ipv6ClientBits).Masked().Addr()
	}
	return addr
}

func isTrusted(addr netip.Addr, trustedProxies []netip.Prefix) bool {
	for _, proxy := range trustedProxies {
		if proxy.Contains(addr) {
			return true
		}
	}
	return false
}

func ParseTrustedProxies(values []string) ([]netip.Prefix, error) {
	proxies := make([]netip.Prefix, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if addr, err := netip.ParseAddr(value); err == nil {
			addr = addr.Unmap()
			proxies = append(proxies, netip.PrefixFrom(addr, addr.BitLen()))
			continue
		}
		prefix, err := netip.ParsePrefix(value)
		if err != nil {
			return nil, err
		}
		proxies = append(proxies, prefix)
	}
	return proxies, nil
}
