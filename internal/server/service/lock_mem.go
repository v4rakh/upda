package service

import (
	"context"
	"fmt"
	"time"

	"git.myservermanager.com/varakh/upda/internal/locker"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
)

type LockMemService struct {
	registry *locker.InMemoryLockRegistry
}

func NewLockMemService() LockService {
	return &LockMemService{registry: locker.NewInMemoryLockRegistry()}
}

// Lock locks a given resource without any options (default expiration)
func (s *LockMemService) Lock(ctx context.Context, resource string) (Lock, error) {
	return s.LockWithOptions(ctx, resource, WithLockExpiry(0))
}

// LockWithOptions locks a given resource, only TTL as option is supported
func (s *LockMemService) LockWithOptions(_ context.Context, resource string, options ...LockOption) (Lock, error) {
	if resource == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var expiration time.Duration = 0
	if options != nil {
		lockOptions := &LockOptions{}
		for _, o := range options {
			o.Apply(lockOptions)
		}

		if lockOptions.expiry != nil {
			expiration = *lockOptions.expiry
		}
	}

	token := s.registry.LockWithTTL(resource, expiration)

	l := &inMemoryLock{
		registry: s.registry,
		resource: resource,
		token:    token,
	}

	return l, nil
}

var _ Lock = (*inMemoryLock)(nil)

type inMemoryLock struct {
	registry *locker.InMemoryLockRegistry
	resource string
	token    uint64
}

func (r inMemoryLock) Unlock(_ context.Context) error {
	if err := r.registry.Unlock(r.resource, r.token); err != nil {
		return service_error.NewServiceError(service_error.ErrCodeConflict, fmt.Errorf("lock: could not release lock '%s': %w", r.resource, err))
	}
	return nil
}
