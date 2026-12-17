package service

import (
	"context"
	"testing"
	"time"

	"git.myservermanager.com/varakh/upda/internal/server/constant"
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

func (r *fakeInvokeRepo) FindAllByState(_ context.Context, _ int, _ int, _ ...string) ([]*model.ActionInvocation, error) {
	return r.invocations, nil
}

func (r *fakeInvokeRepo) Claim(_ context.Context, _ string, _ string, _ ...string) (bool, error) {
	r.claims++
	return r.claimable, nil
}

func (r *fakeInvokeRepo) RequeueRunning(_ context.Context, _ time.Time, _ int) (int64, error) {
	return 0, nil
}

func (r *fakeInvokeRepo) Find(_ context.Context, _ string) (*model.ActionInvocation, error) {
	return r.invocations[0], nil
}

func (r *fakeInvokeRepo) UpdateState(ctx context.Context, _ string, state string) (*model.ActionInvocation, error) {
	// a query on a cancelled context fails like this
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.invocations[0].State = state
	return r.invocations[0], nil
}

func (r *fakeInvokeRepo) UpdateFailure(ctx context.Context, _ string, state string, retryCount int, message string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.invocations[0].State = state
	r.invocations[0].RetryCount = retryCount
	r.invocations[0].Message = &message
	return nil
}

// a failure before the action runs used to leave the invocation in running, where it was never retried. The
// event repository knows no event, so loading it fails
func TestInvokeRetriesWhenTheEventCannotBeLoaded(t *testing.T) {
	inv := &model.ActionInvocation{ID: uuid.New(), EventID: uuid.NewString(), State: constant.ActionInvocationStateRunning.String()}
	repo := &fakeInvokeRepo{invocations: []*model.ActionInvocation{inv}, claimable: true}

	s := NewActionInvocationService(repo, nil, NewEventService(&fakeEnqueueEventRepo{}, nil), nil, nil)

	require.NoError(t, s.Invoke(t.Context(), 10, 3))
	require.Equal(t, constant.ActionInvocationStateRetrying.String(), inv.State)
	require.Equal(t, 1, inv.RetryCount)
	require.NotNil(t, inv.Message)
}

// another replica claimed the invocation first, so this process must not send it a second time. The event and
// action services are nil, so going past the claim would panic
func TestInvokeSkipsInvocationClaimedElsewhere(t *testing.T) {
	repo := &fakeInvokeRepo{invocations: []*model.ActionInvocation{{ID: uuid.New()}}}

	s := NewActionInvocationService(repo, nil, nil, nil, nil)

	require.NoError(t, s.Invoke(t.Context(), 10, 3))
	require.Equal(t, 1, repo.claims)
}

// cancelingEventRepo stands in for a shutdown that cancels the task while the invocation runs
type cancelingEventRepo struct {
	repository.EventRepository
	cancel context.CancelFunc
}

func (r *cancelingEventRepo) Find(_ context.Context, _ string) (*model.Event, error) {
	r.cancel()
	return nil, context.Canceled
}

// a shutdown mid-invocation must not keep the claimed invocation from recording its outcome, or it stays
// running until requeued and sends again
func TestInvokeRecordsOutcomeWhenCancelledMidway(t *testing.T) {
	inv := &model.ActionInvocation{ID: uuid.New(), EventID: uuid.NewString(), State: constant.ActionInvocationStateRunning.String()}
	repo := &fakeInvokeRepo{invocations: []*model.ActionInvocation{inv}, claimable: true}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := NewActionInvocationService(repo, nil, NewEventService(&cancelingEventRepo{cancel: cancel}, nil), nil, nil)

	require.NoError(t, s.Invoke(ctx, 10, 3))
	require.Equal(t, constant.ActionInvocationStateRetrying.String(), inv.State)
	require.Equal(t, 1, inv.RetryCount)
}
