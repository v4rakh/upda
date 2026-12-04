package service

import (
	"context"
	"fmt"

	"git.myservermanager.com/varakh/upda/internal/locker"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
)

type LockMemService struct {
	registry *locker.InMemoryLockRegistry
}

func NewLockMemService() LockService {
	return &LockMemService{registry: locker.NewInMemoryLockRegistry()}
}

// Lock locks a given resource until it is released
func (s *LockMemService) Lock(ctx context.Context, resource string) (Lock, error) {
	return s.LockWithOptions(ctx, resource)
}

// LockWithOptions locks a given resource until it is released. Every option is ignored: an in-memory lock
// never expires and acquiring it blocks until the lock is free.
func (s *LockMemService) LockWithOptions(_ context.Context, resource string, _ ...LockOption) (Lock, error) {
	if resource == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	token := s.registry.Lock(resource)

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
