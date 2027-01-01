package service

import (
	"context"
	"encoding/json"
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
}

func (r *fakeEventRepo) Create(_ context.Context, _ string, _ string, _ interface{}) (*model.Event, error) {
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
