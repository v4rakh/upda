package repository

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// new updates start in the initial state, so a failed write must never leave the states without one
func TestUpdateStateDefinitionInitial(t *testing.T) {
	db := newTestDB(t)
	repo := NewUpdateStateDefinitionDbRepo(db)

	initial := func() string {
		t.Helper()
		var names []string
		require.NoError(t, db.Raw("SELECT name FROM update_state_definitions WHERE is_initial").Scan(&names).Error)
		require.Len(t, names, 1, "states marked initial")
		return names[0]
	}
	require.Equal(t, "pending", initial(), "the seeded initial state")

	_, err := repo.Create(t.Context(), "approved", "Duplicate", "gray", "TagOutlined", nil, true, false, 9)
	require.Error(t, err)
	require.Equal(t, "pending", initial(), "a failed create unset the initial state")

	_, err = repo.Create(t.Context(), "review", "Review", "gray", "TagOutlined", nil, true, false, 9)
	require.NoError(t, err)
	require.Equal(t, "review", initial())

	pending, err := repo.FindByName(t.Context(), "pending")
	require.NoError(t, err)
	_, err = repo.Update(t.Context(), pending.ID.String(), "approved", pending.Label, pending.Color, pending.Icon, nil, true, false, 0)
	require.Error(t, err)
	require.Equal(t, "review", initial(), "a failed update unset the initial state")

	_, err = repo.Update(t.Context(), pending.ID.String(), "pending", pending.Label, pending.Color, pending.Icon, nil, true, false, 0)
	require.NoError(t, err)
	require.Equal(t, "pending", initial())

	_, err = repo.Update(t.Context(), pending.ID.String(), "pending", "Pending again", pending.Color, pending.Icon, nil, true, false, 0)
	require.NoError(t, err)
	require.Equal(t, "pending", initial(), "saving the initial state again unset it")
}
