package locker

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

const (
	testLockName = "test_lock"
)

// TestExpiredIdleLockIsCollected covers the registry sweep. An entry which is expired and held by nobody is
// removed; before the ownership fix the sweep also unlocked it, which is a fatal error on a free mutex.
func TestExpiredIdleLockIsCollected(t *testing.T) {
	a := assert.New(t)

	r := NewInMemoryLockRegistry()
	r.locks[testLockName] = &lockCtr{expires: time.Now().Add(-time.Second).UnixNano()}

	a.False(r.Exists(testLockName))
}

// TestExpiredHeldLockIsNotReleased is the point of the fix: reaching the TTL must not take the lock away from
// whoever holds it, because that breaks mutual exclusion for the holder and leaves a mutex it can no longer release.
func TestExpiredHeldLockIsNotReleased(t *testing.T) {
	a := assert.New(t)

	r := NewInMemoryLockRegistry()
	token := r.LockWithTTL(testLockName, 50*time.Millisecond)

	time.Sleep(60 * time.Millisecond)

	a.True(r.Exists(testLockName), "a held lock must survive its expiry")
	a.NoError(r.Unlock(testLockName, token), "the holder must still be able to release it")
	a.False(r.Exists(testLockName))
}

func TestLockNeverExpires(t *testing.T) {
	a := assert.New(t)

	r := NewInMemoryLockRegistry()
	r.Lock(testLockName)
	a.True(r.Exists(testLockName))

	time.Sleep(250 * time.Millisecond)
	a.True(r.Exists(testLockName))
}

func TestLockLocksAndUnlocks(t *testing.T) {
	a := assert.New(t)

	r := NewInMemoryLockRegistry()
	token := r.LockWithTTL(testLockName, 250*time.Millisecond)
	a.True(r.Exists(testLockName))
	a.NoError(r.Unlock(testLockName, token))
	a.False(r.Exists(testLockName))
}

func TestUnlockRequiresTheOwnerToken(t *testing.T) {
	a := assert.New(t)

	r := NewInMemoryLockRegistry()
	token := r.Lock(testLockName)

	a.ErrorIs(r.Unlock(testLockName, token+1), ErrNotLockOwner, "a foreign token must not release the lock")
	a.ErrorIs(r.Unlock(testLockName, 0), ErrNotLockOwner, "the zero token is never issued")
	a.True(r.Exists(testLockName))

	a.NoError(r.Unlock(testLockName, token))
	a.ErrorIs(r.Unlock(testLockName, token), ErrNoSuchLock, "releasing twice must not succeed")
}

func TestUnlockUnknownLock(t *testing.T) {
	a := assert.New(t)

	r := NewInMemoryLockRegistry()

	a.ErrorIs(r.Unlock("absent", 1), ErrNoSuchLock)
}

func TestConcurrentLockUnlock(t *testing.T) {
	a := assert.New(t)

	const goroutines = 50

	r := NewInMemoryLockRegistry()

	var wg sync.WaitGroup
	var guarded int

	wg.Add(goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()

			token := r.Lock(testLockName)
			guarded++
			_ = r.Unlock(testLockName, token)
		}()
	}
	wg.Wait()

	a.Equal(goroutines, guarded, "every goroutine must have held the lock exclusively")
	a.False(r.Exists(testLockName))
}
