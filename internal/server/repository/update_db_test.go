package repository

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// updated_at tells when an update last changed, so a report that changes nothing may only move reported_at
func TestUpdateReportedAt(t *testing.T) {
	db := newTestDB(t)
	repo := NewUpdateDbRepo(db)

	e, err := repo.Create(t.Context(), "app", "provider", "host", "1.0.0", "pending", nil)
	require.NoError(t, err)
	require.False(t, e.ReportedAt.IsZero(), "a created update counts as reported")

	past := time.Now().Add(-48 * time.Hour)
	require.NoError(t, db.Exec("UPDATE updates SET updated_at = ?, reported_at = ? WHERE id = ?", past, past, e.ID).Error)

	reported := time.Now()
	require.NoError(t, repo.UpdateReportedAt(t.Context(), e.ID.String(), reported))
	found, err := repo.Find(t.Context(), e.ID.String())
	require.NoError(t, err)
	require.WithinDuration(t, reported, found.ReportedAt, time.Millisecond)
	require.WithinDuration(t, past, found.UpdatedAt, time.Millisecond, "a report without change moved updated_at")

	_, err = repo.Update(t.Context(), e.ID.String(), "1.1.0", nil)
	require.NoError(t, err)
	found, err = repo.Find(t.Context(), e.ID.String())
	require.NoError(t, err)
	require.True(t, found.ReportedAt.After(reported), "a new version is a report too")
}

// people type names in any case, so the search ignores it
func TestUpdatePaginateSearchIgnoresCase(t *testing.T) {
	repo := NewUpdateDbRepo(newTestDB(t))
	_, err := repo.Create(t.Context(), "Nextcloud", "provider", "Host-A", "1.0.0", "pending", nil)
	require.NoError(t, err)

	for _, in := range []struct{ term, column string }{{"nextCLOUD", "application"}, {"host-a", "host"}} {
		found, err := repo.Paginate(t.Context(), 1, 10, "", "", in.term, in.column)
		require.NoError(t, err)
		require.Len(t, found, 1, in.column)
	}
}

// rows that tie on the ordered column keep one order, so no row shows on two pages or none
func TestUpdatePaginateBreaksTiesById(t *testing.T) {
	db := newTestDB(t)
	repo := NewUpdateDbRepo(db)
	var ids []string
	for _, host := range []string{"a", "b", "c", "d", "e"} {
		e, err := repo.Create(t.Context(), "app", "provider", host, "1.0.0", "pending", nil)
		require.NoError(t, err)
		ids = append(ids, e.ID.String())
	}
	require.NoError(t, db.Exec("UPDATE updates SET updated_at = ?", time.Now()).Error)
	slices.Sort(ids)

	var paged []string
	for page := 1; page <= len(ids); page++ {
		found, err := repo.Paginate(t.Context(), page, 1, "updated_at", "desc", "", "")
		require.NoError(t, err)
		require.Len(t, found, 1)
		paged = append(paged, found[0].ID.String())
	}
	require.Equal(t, ids, paged)
}
