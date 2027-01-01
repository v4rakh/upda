package service

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/google/uuid"
)

type fakeUpdateRepo struct {
	repository.UpdateRepository
	rows map[string]*model.Update
}

func updateKey(application string, provider string, host string) string {
	return application + "|" + provider + "|" + host
}

func (r *fakeUpdateRepo) FindBy(_ context.Context, application string, provider string, host string) (*model.Update, error) {
	if e, ok := r.rows[updateKey(application, provider, host)]; ok {
		return e, nil
	}
	return nil, service_error.ErrResourceNotFound
}

func (r *fakeUpdateRepo) Create(_ context.Context, application string, provider string, host string, version string, state string, metadata interface{}) (*model.Update, error) {
	e := &model.Update{ID: uuid.New(), Application: application, Provider: provider, Host: host, Version: version, State: state}
	e.Metadata, _ = json.Marshal(metadata)
	r.rows[updateKey(application, provider, host)] = e
	return e, nil
}

func (r *fakeUpdateRepo) Update(_ context.Context, id string, version string, metadata interface{}) (*model.Update, error) {
	for _, e := range r.rows {
		if e.ID.String() == id {
			e.Version = version
			e.ReportedAt = time.Now()
			if metadata != nil {
				e.Metadata, _ = json.Marshal(metadata)
			}
			return e, nil
		}
	}
	return nil, service_error.ErrResourceNotFound
}

func (r *fakeUpdateRepo) FindAllBy(_ context.Context, application string, provider string, host string) ([]*model.Update, error) {
	matches := func(want string, got string) bool { return want == "" || want == got }
	var found []*model.Update
	for _, e := range r.rows {
		if matches(application, e.Application) && matches(provider, e.Provider) && matches(host, e.Host) {
			found = append(found, e)
		}
	}
	return found, nil
}

func (r *fakeUpdateRepo) FindAllByReportedAtBefore(_ context.Context, t time.Time) ([]*model.Update, error) {
	var found []*model.Update
	for _, e := range r.rows {
		if e.ReportedAt.Before(t) {
			found = append(found, e)
		}
	}
	return found, nil
}

func (r *fakeUpdateRepo) Delete(_ context.Context, id string) (int64, error) {
	for k, e := range r.rows {
		if e.ID.String() == id {
			delete(r.rows, k)
			return 1, nil
		}
	}
	return 0, nil
}

func (r *fakeUpdateRepo) UpdateReportedAt(_ context.Context, id string, reportedAt time.Time) error {
	for _, e := range r.rows {
		if e.ID.String() == id {
			e.ReportedAt = reportedAt
			return nil
		}
	}
	return service_error.ErrResourceNotFound
}

func (r *fakeUpdateRepo) UpdateState(_ context.Context, id string, state string) (*model.Update, error) {
	for _, e := range r.rows {
		if e.ID.String() == id {
			e.State = state
			return e, nil
		}
	}
	return nil, service_error.ErrResourceNotFound
}

type fakeStateDefinitionRepo struct {
	repository.UpdateStateDefinitionRepository
	definitions []*model.UpdateStateDefinition
}

func (r *fakeStateDefinitionRepo) FindInitial(_ context.Context) (*model.UpdateStateDefinition, error) {
	for _, d := range r.definitions {
		if d.IsInitial {
			return d, nil
		}
	}
	return nil, service_error.ErrResourceNotFound
}

func (r *fakeStateDefinitionRepo) FindByName(_ context.Context, name string) (*model.UpdateStateDefinition, error) {
	for _, d := range r.definitions {
		if d.Name == name {
			return d, nil
		}
	}
	return nil, service_error.ErrResourceNotFound
}

type fakeEventRepo struct {
	repository.EventRepository
	names []string
}

func (r *fakeEventRepo) Create(_ context.Context, name string, _ string, _ interface{}) (*model.Event, error) {
	r.names = append(r.names, name)
	return &model.Event{}, nil
}

func newUpsertService() (*UpdateService, *fakeUpdateRepo) {
	updateRepo := &fakeUpdateRepo{rows: make(map[string]*model.Update)}
	stateDefRepo := &fakeStateDefinitionRepo{definitions: []*model.UpdateStateDefinition{
		{Name: "pending", Label: "Pending", IsInitial: true},
		{Name: "approved", Label: "Approved"},
		{Name: "ignored", Label: "Ignored", SkipOnNewVersion: true},
	}}

	stateDefService := NewUpdateStateDefinitionService(stateDefRepo, updateRepo)
	eventService := NewEventService(&fakeEventRepo{}, stateDefService)

	// the transition service is unused on the upsert path
	return NewUpdateService(updateRepo, eventService, stateDefService, nil), updateRepo
}

// reports the first insert as a conflict, as the unique index on (application, provider, host) does
type conflictOnceUpdateRepo struct {
	*fakeUpdateRepo
	conflicted bool
}

func (r *conflictOnceUpdateRepo) Create(ctx context.Context, application string, provider string, host string, version string, state string, metadata interface{}) (*model.Update, error) {
	if !r.conflicted {
		r.conflicted = true

		// the concurrent winner's row is now present, exactly as it would be after a unique violation
		if _, err := r.fakeUpdateRepo.Create(ctx, application, provider, host, "9.9.9-winner", state, metadata); err != nil {
			return nil, err
		}

		return nil, service_error.ErrResourceConflict
	}

	return r.fakeUpdateRepo.Create(ctx, application, provider, host, version, state, metadata)
}

// the loser of the insert race used to surface the unique violation as a 500
func TestUpsertRetriesAfterLosingTheInsertRace(t *testing.T) {
	s, repo := newUpsertService()
	conflicting := &conflictOnceUpdateRepo{fakeUpdateRepo: repo}
	s.repo = conflicting

	e, err := s.Upsert(t.Context(), "app", "provider", "host", "1.0.0", nil)

	if err != nil {
		t.Fatalf("Upsert() error = %v, want nil", err)
	}
	if e == nil {
		t.Fatal("Upsert() returned no entity")
	}
	if e.Version != "1.0.0" {
		t.Errorf("version = %q, want the retry to apply the caller's version", e.Version)
	}
	if len(repo.rows) != 1 {
		t.Errorf("rows = %d, want 1", len(repo.rows))
	}
}

// scheduled reporters repeat the same payload on every run and must not reopen triage
func TestUpsertKeepsStateWhenNothingChanged(t *testing.T) {
	tests := []struct {
		name      string
		version   string
		metadata  interface{}
		wantState string
	}{
		{name: "same version and metadata", version: "1.0.0", metadata: map[string]interface{}{"a": "x", "b": 1}, wantState: "approved"},
		{name: "same version without metadata", version: "1.0.0", metadata: nil, wantState: "approved"},
		{name: "same version, new metadata", version: "1.0.0", metadata: map[string]interface{}{"a": "y", "b": 1}, wantState: "pending"},
		{name: "new version", version: "1.1.0", metadata: map[string]interface{}{"a": "x", "b": 1}, wantState: "pending"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, repo := newUpsertService()
			e, err := s.Upsert(t.Context(), "app", "provider", "host", "1.0.0", nil)
			if err != nil {
				t.Fatalf("Upsert() error = %v", err)
			}
			e.State = "approved"
			// jsonb hands keys back reordered and reformatted
			e.Metadata = []byte(`{"b": 1, "a": "x"}`)

			if e, err = s.Upsert(t.Context(), "app", "provider", "host", tt.version, tt.metadata); err != nil {
				t.Fatalf("Upsert() error = %v", err)
			}

			if e.State != tt.wantState {
				t.Errorf("state = %q, want %q", e.State, tt.wantState)
			}
			if e.Version != tt.version {
				t.Errorf("version = %q, want %q", e.Version, tt.version)
			}
			if len(repo.rows) != 1 {
				t.Errorf("rows = %d, want 1", len(repo.rows))
			}
		})
	}
}

// a host that stopped reporting must stand out, so every report moves reported_at, also one that changes nothing
func TestUpsertRecordsEveryReport(t *testing.T) {
	tests := []struct {
		name    string
		state   string
		version string
	}{
		{name: "same version", state: "approved", version: "1.0.0"},
		{name: "new version", state: "approved", version: "1.1.0"},
		{name: "new version skipped by the state", state: "ignored", version: "1.1.0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, repo := newUpsertService()
			e, err := s.Upsert(t.Context(), "app", "provider", "host", "1.0.0", nil)
			if err != nil {
				t.Fatalf("Upsert() error = %v", err)
			}
			e.State = tt.state
			e.ReportedAt = time.Time{}

			if _, err = s.Upsert(t.Context(), "app", "provider", "host", tt.version, nil); err != nil {
				t.Fatalf("Upsert() error = %v", err)
			}

			if stored := repo.rows[updateKey("app", "provider", "host")]; stored.ReportedAt.IsZero() {
				t.Error("reported_at was not moved")
			}
		})
	}
}

// a retired host or a removed application leaves many updates, each deleted update still has to reach the actions
func TestDeleteBy(t *testing.T) {
	tests := []struct {
		name                        string
		application, provider, host string
		wantLeft                    []string
	}{
		{name: "host", host: "retired", wantLeft: []string{"a|docker|retired2"}},
		{name: "application", application: "a", wantLeft: []string{"b|docker|retired"}},
		{name: "provider and host", provider: "docker", host: "retired", wantLeft: []string{"a|docker|retired2", "a|apt|retired"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, repo := newUpsertService()
			for _, key := range []string{"a|docker|retired", "b|docker|retired", "a|docker|retired2", "a|apt|retired"} {
				u := strings.Split(key, "|")
				if _, err := s.Upsert(t.Context(), u[0], u[1], u[2], "1.0.0", nil); err != nil {
					t.Fatalf("Upsert() error = %v", err)
				}
			}
			events := &fakeEventRepo{}
			s.eventService = NewEventService(events, s.stateDefService)

			if err := s.DeleteBy(t.Context(), tt.application, tt.provider, tt.host); err != nil {
				t.Fatalf("DeleteBy() error = %v", err)
			}

			left := slices.Sorted(maps.Keys(repo.rows))
			if slices.Sort(tt.wantLeft); !slices.Equal(left, tt.wantLeft) {
				t.Fatalf("left = %v, want %v", left, tt.wantLeft)
			}
			if want := slices.Repeat([]string{"update_deleted"}, 4-len(left)); !reflect.DeepEqual(events.names, want) {
				t.Errorf("events = %v, want %v", events.names, want)
			}
			if err := s.DeleteBy(t.Context(), tt.application, tt.provider, tt.host); !errors.Is(err, service_error.ErrResourceNotFound) {
				t.Errorf("DeleteBy() without matching updates error = %v, want not found", err)
			}
		})
	}

	s, _ := newUpsertService()
	if err := s.DeleteBy(t.Context(), "", "", ""); !errors.Is(err, service_error.ErrValidationNotBlank) {
		t.Errorf("DeleteBy() without attributes error = %v, want a validation error", err)
	}
}

// the cleanup task on two replicas, or a bulk delete overlapping it, deletes the same update twice
func TestDeleteCreatesOneEventWhenRacing(t *testing.T) {
	s, repo := newUpsertService()
	if _, err := s.Upsert(t.Context(), "app", "provider", "host", "1.0.0", nil); err != nil {
		t.Fatalf("Upsert() error = %v", err)
	}
	e := repo.rows[updateKey("app", "provider", "host")]
	events := &fakeEventRepo{}
	s.eventService = NewEventService(events, s.stateDefService)

	for range 2 {
		if err := s.delete(t.Context(), e); err != nil {
			t.Fatalf("delete() error = %v", err)
		}
	}

	if want := []string{"update_deleted"}; !reflect.DeepEqual(events.names, want) {
		t.Errorf("events = %v, want %v", events.names, want)
	}
}

// the cleanup removes what a retired host left, so actions must see every removal as they do for a manual delete
func TestCleanStale(t *testing.T) {
	s, repo := newUpsertService()
	for _, host := range []string{"retired", "reporting"} {
		if _, err := s.Upsert(t.Context(), "app", "provider", host, "1.0.0", nil); err != nil {
			t.Fatalf("Upsert() error = %v", err)
		}
	}
	cutoff := time.Now().Add(-24 * time.Hour)
	repo.rows[updateKey("app", "provider", "retired")].ReportedAt = cutoff.Add(-time.Hour)
	repo.rows[updateKey("app", "provider", "reporting")].ReportedAt = time.Now()
	events := &fakeEventRepo{}
	s.eventService = NewEventService(events, s.stateDefService)

	c, err := s.CleanStale(t.Context(), cutoff)

	if err != nil {
		t.Fatalf("CleanStale() error = %v", err)
	}
	if c != 1 || len(repo.rows) != 1 || repo.rows[updateKey("app", "provider", "reporting")] == nil {
		t.Errorf("cleaned = %d, rows = %v, want only the update that still reports", c, repo.rows)
	}
	if want := []string{"update_deleted"}; !reflect.DeepEqual(events.names, want) {
		t.Errorf("events = %v, want %v", events.names, want)
	}
}
