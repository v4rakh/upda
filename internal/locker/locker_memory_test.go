package locker

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	testLockName = "test_lock"
)

func TestLockLocksAndUnlocks(t *testing.T) {
	a := assert.New(t)

	r := NewInMemoryLockRegistry()
	token := r.Lock(testLockName)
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

func TestClearDropsEveryLock(t *testing.T) {
	a := assert.New(t)

	r := NewInMemoryLockRegistry()
	r.Lock(testLockName)

	r.Clear()

	a.False(r.Exists(testLockName))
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
