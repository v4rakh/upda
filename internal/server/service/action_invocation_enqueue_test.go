package service

import (
	"encoding/json"
	"testing"

	"git.myservermanager.com/varakh/upda/api"
	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/datatypes"
)

type fakeActionInvocationRepo struct {
	repository.ActionInvocationRepository
	pairs    map[string]struct{}
	created  int
	failures int
}

// Create models the unique constraint on (event_id, action_id), failing the configured number of calls
// first to stand in for a transient database error
func (r *fakeActionInvocationRepo) Create(eventId string, actionId string, state string) (*model.ActionInvocation, error) {
	if r.failures > 0 {
		r.failures--
		return nil, service_error.ErrDatabaseRowsExpected
	}

	key := eventId + "|" + actionId
	if _, exists := r.pairs[key]; exists {
		return nil, service_error.ErrResourceConflict
	}

	r.pairs[key] = struct{}{}
	r.created++

	return &model.ActionInvocation{ID: uuid.New(), EventID: eventId, ActionID: actionId, State: state}, nil
}

type fakeEnqueueEventRepo struct {
	repository.EventRepository
	event            *model.Event
	updateStateCalls int
	failFirstUpdate  bool
}

func (r *fakeEnqueueEventRepo) Find(id string) (*model.Event, error) {
	if r.event != nil && r.event.ID.String() == id {
		return r.event, nil
	}
	return nil, service_error.ErrResourceNotFound
}

func (r *fakeEnqueueEventRepo) UpdateState(_ string, state string) (*model.Event, error) {
	r.updateStateCalls++

	if r.failFirstUpdate && r.updateStateCalls == 1 {
		return nil, service_error.ErrDatabaseRowsExpected
	}

	r.event.State = state
	return r.event, nil
}

// TestEnqueueFromEventIsIdempotent covers a run interrupted after the invocations were created but before the
// event was marked enqueued - a failed update, a restart, a kill. The event stays in created, so the next tick
// processes it again, and without the unique constraint the actions were enqueued and therefore sent twice.
func TestEnqueueFromEventIsIdempotent(t *testing.T) {
	payload, err := json.Marshal(api.EventPayloadUpdateCreatedDto{
		Application: "app",
		Provider:    "provider",
		Host:        "host",
		Version:     "1.0.0",
		State:       "pending",
	})
	require.NoError(t, err)

	event := &model.Event{
		ID:      uuid.New(),
		Name:    constant.EventNameUpdateCreated.String(),
		State:   constant.EventStateCreated.String(),
		Payload: datatypes.JSON(payload),
	}

	eventRepo := &fakeEnqueueEventRepo{event: event, failFirstUpdate: true}
	invocationRepo := &fakeActionInvocationRepo{pairs: make(map[string]struct{})}

	s := NewActionInvocationService(invocationRepo, nil, NewEventService(eventRepo, nil), nil, nil)

	actions := []*model.Action{{
		ID:      uuid.New(),
		Label:   "notify",
		Type:    constant.ActionTypeShoutrrr.String(),
		Enabled: true,
	}}

	// first run: the invocation is created, marking the event fails, so it remains claimable
	require.Error(t, s.EnqueueFromEvent(event, actions))
	require.Equal(t, 1, invocationRepo.created)
	require.Equal(t, constant.EventStateCreated.String(), event.State)

	// next tick: the same event is processed again and must not enqueue the action a second time
	require.NoError(t, s.EnqueueFromEvent(event, actions))
	require.Equal(t, 1, invocationRepo.created, "the action must not be enqueued twice")
	require.Equal(t, constant.EventStateEnqueued.String(), event.State)
}

// TestEnqueueFromEventKeepsTheEventOnFailure covers a transient failure on one action out of several. The
// event used to be marked enqueued regardless, so that action was never sent and nothing retried it.
func TestEnqueueFromEventKeepsTheEventOnFailure(t *testing.T) {
	payload, err := json.Marshal(api.EventPayloadUpdateCreatedDto{
		Application: "app",
		Provider:    "provider",
		Host:        "host",
		Version:     "1.0.0",
		State:       "pending",
	})
	require.NoError(t, err)

	event := &model.Event{
		ID:      uuid.New(),
		Name:    constant.EventNameUpdateCreated.String(),
		State:   constant.EventStateCreated.String(),
		Payload: datatypes.JSON(payload),
	}

	eventRepo := &fakeEnqueueEventRepo{event: event}
	invocationRepo := &fakeActionInvocationRepo{pairs: make(map[string]struct{}), failures: 1}

	s := NewActionInvocationService(invocationRepo, nil, NewEventService(eventRepo, nil), nil, nil)

	actions := []*model.Action{
		{ID: uuid.New(), Label: "first", Type: constant.ActionTypeShoutrrr.String(), Enabled: true},
		{ID: uuid.New(), Label: "second", Type: constant.ActionTypeShoutrrr.String(), Enabled: true},
	}

	// first run: the first action fails, the second is enqueued, and the event stays claimable
	require.Error(t, s.EnqueueFromEvent(event, actions))
	require.Equal(t, 1, invocationRepo.created)
	require.Equal(t, constant.EventStateCreated.String(), event.State)
	require.Equal(t, 0, eventRepo.updateStateCalls, "the event must not be marked enqueued while an action is missing")

	// next tick: the action which failed is enqueued, the one which succeeded is not enqueued again
	require.NoError(t, s.EnqueueFromEvent(event, actions))
	require.Equal(t, 2, invocationRepo.created)
	require.Equal(t, constant.EventStateEnqueued.String(), event.State)
}
