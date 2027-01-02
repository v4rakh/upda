package repository

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/dto"
	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// newTestDB starts Postgres and applies the up migrations, which is what these statements run against in production.
// It skips unless TEST_DIR is set, like the other container tests. initdb restarts the server once, so readiness
// waits for the second ready line, and the simple protocol lets one Exec run a migration file with several statements
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	if os.Getenv("TEST_DIR") == "" {
		t.Skip("'TEST_DIR' environment not set")
	}

	ctx := context.Background()
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "postgres:17-alpine",
			ExposedPorts: []string{"5432"},
			Env:          map[string]string{"POSTGRES_USER": "upda", "POSTGRES_PASSWORD": "upda", "POSTGRES_DB": "upda"},
			WaitingFor:   wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(time.Minute),
		},
		Started: true,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = c.Terminate(ctx) })

	host, err := c.Host(ctx)
	require.NoError(t, err)
	port, err := c.MappedPort(ctx, "5432")
	require.NoError(t, err)
	portNumber, _, _ := strings.Cut(port.Port(), "/")

	dsn := fmt.Sprintf("postgres://upda:upda@%s:%s/upda?sslmode=disable", host, portNumber)
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: dsn, PreferSimpleProtocol: true}), &gorm.Config{TranslateError: true})
	require.NoError(t, err)

	applyMigrations(t, db, "up")

	return db
}

// applyMigrations runs every migration file of a direction in version order, down ones newest first
func applyMigrations(t *testing.T, db *gorm.DB, direction string) {
	t.Helper()

	files, err := filepath.Glob("../config/migrations_postgres/*." + direction + ".sql")
	require.NoError(t, err)
	version := func(f string) int {
		n, _ := strconv.Atoi(strings.SplitN(filepath.Base(f), "_", 2)[0])
		return n
	}
	slices.SortFunc(files, func(a, b string) int { return version(a) - version(b) })
	if direction == "down" {
		slices.Reverse(files)
	}
	for _, f := range files {
		sql, err := os.ReadFile(f)
		require.NoError(t, err)
		require.NoError(t, db.Exec(string(sql)).Error, f)
	}
}

// TestActionInvocationStateWrites uses one event per invocation, because an event and action pair is unique. The
// CASE in RequeueRunning must see the retry count from before the statement, or an invocation errors one try early
// or late, and UpdateFailure must move updated_at, or RequeueRunning takes the invocation again
func TestActionInvocationStateWrites(t *testing.T) {
	db := newTestDB(t)
	repo := NewActionInvocationDbRepo(db)
	events := NewEventDbRepo(db)

	action, err := NewActionDbRepo(db).Create(t.Context(), "label", constant.ActionTypeShoutrrr.String(), dto.ActionMatchers{}, map[string]any{}, true)
	require.NoError(t, err)

	newInvocation := func(state string, retryCount int, idleFor time.Duration) string {
		event, err := events.Create(t.Context(), constant.EventNameUpdateCreated.String(), constant.EventStateCreated.String(), map[string]any{})
		require.NoError(t, err)
		inv, err := repo.Create(t.Context(), event.ID.String(), action.ID.String(), state)
		require.NoError(t, err)
		require.NoError(t, db.Exec("UPDATE action_invocations SET retry_count = ?, updated_at = ? WHERE id = ?",
			retryCount, time.Now().Add(-idleFor), inv.ID).Error)
		return inv.ID.String()
	}
	find := func(id string) *model.ActionInvocation {
		inv, err := repo.Find(t.Context(), id)
		require.NoError(t, err)
		return inv
	}

	running, retrying, errored := constant.ActionInvocationStateRunning.String(), constant.ActionInvocationStateRetrying.String(), constant.ActionInvocationStateError.String()

	t.Run("RequeueRunning", func(t *testing.T) {
		firstTry := newInvocation(running, 0, time.Hour)
		secondTry := newInvocation(running, 1, time.Hour)
		lastTry := newInvocation(running, 2, time.Hour)
		busy := newInvocation(running, 0, time.Minute)
		waiting := newInvocation(retrying, 0, time.Hour)

		n, err := repo.RequeueRunning(t.Context(), time.Now().Add(-15*time.Minute), 3)
		require.NoError(t, err)
		require.EqualValues(t, 3, n)

		require.Equal(t, retrying, find(firstTry).State)
		require.Equal(t, 1, find(firstTry).RetryCount)
		require.Equal(t, retrying, find(secondTry).State)
		require.Equal(t, errored, find(lastTry).State)
		require.Equal(t, 3, find(lastTry).RetryCount)
		require.Equal(t, running, find(busy).State)
		require.Equal(t, 0, find(waiting).RetryCount)
	})

	t.Run("Claim", func(t *testing.T) {
		id := newInvocation(constant.ActionInvocationStateCreated.String(), 0, 0)

		claimed, err := repo.Claim(t.Context(), id, running, constant.ActionInvocationStateCreated.String(), retrying)
		require.NoError(t, err)
		require.True(t, claimed)

		claimed, err = repo.Claim(t.Context(), id, running, constant.ActionInvocationStateCreated.String(), retrying)
		require.NoError(t, err)
		require.False(t, claimed, "a second process claimed the same invocation")
	})

	// a second enqueue of the same pair, after a lock handover or an interrupted pass, must not send twice
	t.Run("Create", func(t *testing.T) {
		event, err := events.Create(t.Context(), constant.EventNameUpdateCreated.String(), constant.EventStateCreated.String(), map[string]any{})
		require.NoError(t, err)
		_, err = repo.Create(t.Context(), event.ID.String(), action.ID.String(), constant.ActionInvocationStateCreated.String())
		require.NoError(t, err)

		_, err = repo.Create(t.Context(), event.ID.String(), action.ID.String(), constant.ActionInvocationStateCreated.String())
		require.ErrorIs(t, err, service_error.ErrResourceConflict)
	})

	t.Run("UpdateFailure", func(t *testing.T) {
		id := newInvocation(running, 1, time.Hour)

		require.NoError(t, repo.UpdateFailure(t.Context(), id, retrying, 2, "boom"))

		inv := find(id)
		require.Equal(t, retrying, inv.State)
		require.Equal(t, 2, inv.RetryCount)
		require.Equal(t, "boom", *inv.Message)
		require.WithinDuration(t, time.Now(), inv.UpdatedAt, time.Minute)
	})
}
