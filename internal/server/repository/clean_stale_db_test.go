package repository

import (
	"testing"
	"time"

	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/dto"
	"github.com/stretchr/testify/require"
)

// the clean tasks delete with these statements, so a wrong condition removes rows still in use or keeps every row
func TestDeleteStale(t *testing.T) {
	db := newTestDB(t)
	events := NewEventDbRepo(db)
	invocations := NewActionInvocationDbRepo(db)
	action, err := NewActionDbRepo(db).Create(t.Context(), "label", constant.ActionTypeShoutrrr.String(), dto.ActionMatchers{}, map[string]any{}, true)
	require.NoError(t, err)

	cutoff := time.Now().Add(-24 * time.Hour)
	const old, recent = 48 * time.Hour, time.Hour
	age := func(table string, id string, by time.Duration) {
		require.NoError(t, db.Exec("UPDATE "+table+" SET updated_at = ? WHERE id = ?", time.Now().Add(-by), id).Error)
	}
	remaining := func(table string) []string {
		var ids []string
		require.NoError(t, db.Raw("SELECT id FROM "+table).Scan(&ids).Error)
		return ids
	}

	newEvent := func(state constant.EventState, idleFor time.Duration) string {
		e, err := events.Create(t.Context(), constant.EventNameUpdateCreated.String(), state.String(), map[string]any{})
		require.NoError(t, err)
		age("events", e.ID.String(), idleFor)
		return e.ID.String()
	}

	// an event and action pair is unique, so every invocation gets its own recent event
	const maxRetries = 3
	newInvocation := func(state constant.ActionInvocationState, retryCount int, idleFor time.Duration) string {
		inv, err := invocations.Create(t.Context(), newEvent(constant.EventStateEnqueued, recent), action.ID.String(), state.String())
		require.NoError(t, err)
		require.NoError(t, db.Exec("UPDATE action_invocations SET retry_count = ? WHERE id = ?", retryCount, inv.ID).Error)
		age("action_invocations", inv.ID.String(), idleFor)
		return inv.ID.String()
	}

	t.Run("action invocations", func(t *testing.T) {
		keep := []string{
			newInvocation(constant.ActionInvocationStateError, maxRetries, recent),
			newInvocation(constant.ActionInvocationStateSuccess, 0, recent),
			newInvocation(constant.ActionInvocationStateRetrying, 1, old),
			newInvocation(constant.ActionInvocationStateRunning, 0, old),
			newInvocation(constant.ActionInvocationStateCreated, 0, old),
		}
		newInvocation(constant.ActionInvocationStateError, maxRetries, old)
		newInvocation(constant.ActionInvocationStateSuccess, 0, old)

		// the arguments the actions clean task passes
		n, err := invocations.DeleteByUpdatedAtBeforeAndStates(t.Context(), cutoff, maxRetries, constant.ActionInvocationStateError.String())
		require.NoError(t, err)
		require.EqualValues(t, 1, n)
		n, err = invocations.DeleteByUpdatedAtBeforeAndStates(t.Context(), cutoff, 0, constant.ActionInvocationStateSuccess.String())
		require.NoError(t, err)
		require.EqualValues(t, 1, n)

		require.ElementsMatch(t, keep, remaining("action_invocations"))
	})

	t.Run("updates", func(t *testing.T) {
		updates := NewUpdateDbRepo(db)
		newUpdate := func(host string, silentFor time.Duration) string {
			e, err := updates.Create(t.Context(), "app", "provider", host, "1.0.0", "pending", nil)
			require.NoError(t, err)
			require.NoError(t, db.Exec("UPDATE updates SET reported_at = ? WHERE id = ?", time.Now().Add(-silentFor), e.ID).Error)
			return e.ID.String()
		}
		newUpdate("reporting", recent)
		stale := newUpdate("retired", old)

		found, err := updates.FindAllByReportedAtBefore(t.Context(), cutoff)
		require.NoError(t, err)
		require.Len(t, found, 1)
		require.Equal(t, stale, found[0].ID.String())
	})

	t.Run("events", func(t *testing.T) {
		keep := remaining("events")
		keep = append(keep, newEvent(constant.EventStateCreated, recent), newEvent(constant.EventStateEnqueued, recent))
		newEvent(constant.EventStateCreated, old)
		newEvent(constant.EventStateEnqueued, old)

		// the arguments the events clean task passes
		n, err := events.DeleteByUpdatedAtBeforeAndStates(t.Context(), cutoff, constant.EventStateCreated.String(), constant.EventStateEnqueued.String())
		require.NoError(t, err)
		require.EqualValues(t, 2, n)

		require.ElementsMatch(t, keep, remaining("events"))
	})
}
