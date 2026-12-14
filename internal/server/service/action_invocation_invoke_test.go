package service

import (
	"testing"

	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type fakeInvokeRepo struct {
	repository.ActionInvocationRepository
	invocations []*model.ActionInvocation
	claimable   bool
	claims      int
}

func (r *fakeInvokeRepo) FindAllByState(_ int, _ int, _ ...string) ([]*model.ActionInvocation, error) {
	return r.invocations, nil
}

func (r *fakeInvokeRepo) Claim(_ string, _ string, _ ...string) (bool, error) {
	r.claims++
	return r.claimable, nil
}

// another replica claimed the invocation first, so this process must not send it a second time. The event and
// action services are nil, so going past the claim would panic
func TestInvokeSkipsInvocationClaimedElsewhere(t *testing.T) {
	repo := &fakeInvokeRepo{invocations: []*model.ActionInvocation{{ID: uuid.New()}}}

	s := NewActionInvocationService(repo, nil, nil, nil, nil)

	require.NoError(t, s.Invoke(t.Context(), 10, 3))
	require.Equal(t, 1, repo.claims)
}
