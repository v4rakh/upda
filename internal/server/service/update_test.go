package service

import (
	"errors"
	"testing"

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

func (r *fakeUpdateRepo) FindBy(application string, provider string, host string) (*model.Update, error) {
	if e, ok := r.rows[updateKey(application, provider, host)]; ok {
		return e, nil
	}
	return nil, service_error.ErrResourceNotFound
}

func (r *fakeUpdateRepo) Create(application string, provider string, host string, version string, state string, _ interface{}) (*model.Update, error) {
	e := &model.Update{ID: uuid.New(), Application: application, Provider: provider, Host: host, Version: version, State: state}
	r.rows[updateKey(application, provider, host)] = e
	return e, nil
}

func (r *fakeUpdateRepo) Update(id string, version string, _ interface{}) (*model.Update, error) {
	for _, e := range r.rows {
		if e.ID.String() == id {
			e.Version = version
			return e, nil
		}
	}
	return nil, service_error.ErrResourceNotFound
}

func (r *fakeUpdateRepo) UpdateState(id string, state string) (*model.Update, error) {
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

func (r *fakeStateDefinitionRepo) FindInitial() (*model.UpdateStateDefinition, error) {
	for _, d := range r.definitions {
		if d.IsInitial {
			return d, nil
		}
	}
	return nil, service_error.ErrResourceNotFound
}

func (r *fakeStateDefinitionRepo) FindByName(name string) (*model.UpdateStateDefinition, error) {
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

func (r *fakeEventRepo) Create(_ string, _ string, _ interface{}) (*model.Event, error) {
	return &model.Event{}, nil
}

func newUpsertService() (*UpdateService, *fakeUpdateRepo) {
	updateRepo := &fakeUpdateRepo{rows: make(map[string]*model.Update)}
	stateDefRepo := &fakeStateDefinitionRepo{definitions: []*model.UpdateStateDefinition{
		{Name: "pending", Label: "Pending", IsInitial: true},
		{Name: "approved", Label: "Approved"},
	}}

	stateDefService := NewUpdateStateDefinitionService(stateDefRepo, updateRepo)
	eventService := NewEventService(&fakeEventRepo{}, stateDefService)

	// the transition service is unused on the upsert path
	return NewUpdateService(updateRepo, eventService, stateDefService, nil), updateRepo
}

// TestUpsertReportsSuccessOnCreate guards against the error of the preceding lookup leaking into the create result,
// which made the webhook routes answer 404 for a row that was written.
func TestUpsertReportsSuccessOnCreate(t *testing.T) {
	s, repo := newUpsertService()

	e, err := s.Upsert("app", "provider", "host", "1.0.0", nil)

	if err != nil {
		t.Fatalf("Upsert() on create error = %v, want nil", err)
	}
	if errors.Is(err, service_error.ErrResourceNotFound) {
		t.Error("Upsert() returned the not-found error of the preceding lookup")
	}
	if e == nil {
		t.Fatal("Upsert() returned no entity")
	}
	if e.Version != "1.0.0" {
		t.Errorf("version = %q, want %q", e.Version, "1.0.0")
	}
	if e.State != "pending" {
		t.Errorf("state = %q, want %q", e.State, "pending")
	}
	if len(repo.rows) != 1 {
		t.Errorf("rows = %d, want 1", len(repo.rows))
	}
}

// TestUpsertReportsSuccessOnUpdate pins the pre-existing behaviour of the update branch.
func TestUpsertReportsSuccessOnUpdate(t *testing.T) {
	s, _ := newUpsertService()

	if _, err := s.Upsert("app", "provider", "host", "1.0.0", nil); err != nil {
		t.Fatalf("Upsert() on create error = %v, want nil", err)
	}

	e, err := s.Upsert("app", "provider", "host", "2.0.0", nil)

	if err != nil {
		t.Fatalf("Upsert() on update error = %v, want nil", err)
	}
	if e.Version != "2.0.0" {
		t.Errorf("version = %q, want %q", e.Version, "2.0.0")
	}
}

// conflictOnceUpdateRepo reports the first insert as a conflict, as the unique index on
// (application, provider, host) does when a concurrent caller inserted the row first.
type conflictOnceUpdateRepo struct {
	*fakeUpdateRepo
	conflicted bool
}

func (r *conflictOnceUpdateRepo) Create(application string, provider string, host string, version string, state string, metadata interface{}) (*model.Update, error) {
	if !r.conflicted {
		r.conflicted = true

		// the concurrent winner's row is now present, exactly as it would be after a unique violation
		if _, err := r.fakeUpdateRepo.Create(application, provider, host, "9.9.9-winner", state, metadata); err != nil {
			return nil, err
		}

		return nil, service_error.ErrResourceConflict
	}

	return r.fakeUpdateRepo.Create(application, provider, host, version, state, metadata)
}

// TestUpsertRetriesAfterLosingTheInsertRace covers two concurrent first ingests of the same triple. The loser
// used to surface the unique violation as a general database error, which the handler answered with 500.
func TestUpsertRetriesAfterLosingTheInsertRace(t *testing.T) {
	s, repo := newUpsertService()
	conflicting := &conflictOnceUpdateRepo{fakeUpdateRepo: repo}
	s.repo = conflicting

	e, err := s.Upsert("app", "provider", "host", "1.0.0", nil)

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
