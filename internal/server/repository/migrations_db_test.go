package repository

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// a down migration only runs when a release is rolled back, which is the worst time to find it broken
func TestMigrationsRoundTrip(t *testing.T) {
	db := newTestDB(t)

	applyMigrations(t, db, "down")
	var tables []string
	require.NoError(t, db.Raw("select tablename from pg_tables where schemaname = 'public'").Scan(&tables).Error)
	require.Empty(t, tables, "the down migrations left tables behind")

	applyMigrations(t, db, "up")
}
