package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

const (
	testLockName = "test_lock"
)

// TestLockCanBeReleasedAfterItsExpiry replaces a test which asserted the opposite. The expiry governs when an
// idle entry may be swept from the registry, not when the lock is taken away from whoever holds it.
func TestLockCanBeReleasedAfterItsExpiry(t *testing.T) {
	a := assert.New(t)

	s := NewLockMemService()
	ctx := context.Background()

	lock, lockErr := s.LockWithOptions(ctx, testLockName, WithLockExpiry(50*time.Millisecond))
	a.NoError(lockErr)
	a.NotNil(lock)

	time.Sleep(60 * time.Millisecond)

	a.NoError(lock.Unlock(ctx))
}

func TestLockReleasedOnlyOnce(t *testing.T) {
	a := assert.New(t)

	s := NewLockMemService()
	ctx := context.Background()

	lock, lockErr := s.Lock(ctx, testLockName)
	a.NoError(lockErr)

	a.NoError(lock.Unlock(ctx))

	unlockErr := lock.Unlock(ctx)
	a.Error(unlockErr)
	a.ErrorContains(unlockErr, "could not release lock")
}

func TestLockRejectsBlankResource(t *testing.T) {
	a := assert.New(t)

	s := NewLockMemService()

	lock, lockErr := s.Lock(context.Background(), "")
	a.Error(lockErr)
	a.Nil(lock)
}

func TestLockIsReusableAfterRelease(t *testing.T) {
	a := assert.New(t)

	s := NewLockMemService()
	ctx := context.Background()

	first, err := s.Lock(ctx, testLockName)
	a.NoError(err)
	a.NoError(first.Unlock(ctx))

	second, err := s.Lock(ctx, testLockName)
	a.NoError(err)
	a.NoError(second.Unlock(ctx))
}
