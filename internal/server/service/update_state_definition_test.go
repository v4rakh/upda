package service

import (
	"errors"
	"testing"

	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/google/uuid"
)

func (r *fakeStateDefinitionRepo) Find(id string) (*model.UpdateStateDefinition, error) {
	for _, d := range r.definitions {
		if d.ID.String() == id {
			return d, nil
		}
	}
	return nil, service_error.ErrResourceNotFound
}

func (r *fakeStateDefinitionRepo) ExistsByName(name string) (bool, error) {
	for _, d := range r.definitions {
		if d.Name == name {
			return true, nil
		}
	}
	return false, nil
}

func (r *fakeStateDefinitionRepo) Update(id string, name string, label string, _ string, _ string, _ *string, isInitial bool, skipOnNewVersion bool, sortOrder int) (*model.UpdateStateDefinition, error) {
	for _, d := range r.definitions {
		if d.ID.String() == id {
			d.Name = name
			d.Label = label
			d.IsInitial = isInitial
			d.SkipOnNewVersion = skipOnNewVersion
			d.SortOrder = sortOrder
			return d, nil
		}
	}
	return nil, service_error.ErrResourceNotFound
}

func (r *fakeUpdateRepo) Paginate(_ int, _ int, _ string, _ string, _ string, _ string, state ...string) ([]*model.Update, error) {
	matched := make([]*model.Update, 0, len(r.rows))
	for _, e := range r.rows {
		for _, s := range state {
			if e.State == s {
				matched = append(matched, e)
				break
			}
		}
	}
	return matched, nil
}

// newStateDefinitionService returns the service plus the id of the "approved" definition,
// optionally with one update parked in that state.
func newStateDefinitionService(inUse bool) (*UpdateStateDefinitionService, string) {
	approved := &model.UpdateStateDefinition{ID: uuid.New(), Name: "approved", Label: "Approved"}
	stateDefRepo := &fakeStateDefinitionRepo{definitions: []*model.UpdateStateDefinition{
		{ID: uuid.New(), Name: "pending", Label: "Pending", IsInitial: true},
		approved,
	}}

	updateRepo := &fakeUpdateRepo{rows: make(map[string]*model.Update)}
	if inUse {
		updateRepo.rows[updateKey("app", "provider", "host")] = &model.Update{ID: uuid.New(), State: approved.Name}
	}

	return NewUpdateStateDefinitionService(stateDefRepo, updateRepo), approved.ID.String()
}

// TestUpdateStateDefinitionRename covers the in-use check on rename. Updates store the state name as
// plain text with no cascade, so a rename used to orphan them and both readers of that name fail open.
func TestUpdateStateDefinitionRename(t *testing.T) {
	const (
		color = "gray"
		icon  = "TagOutlined"
	)

	t.Run("rename of a state in use is refused", func(t *testing.T) {
		s, id := newStateDefinitionService(true)

		_, err := s.Update(id, "accepted", "Approved", color, icon, nil, false, false, 0)

		if !errors.Is(err, service_error.ErrStateInUse) {
			t.Errorf("err = %v, want %v", err, service_error.ErrStateInUse)
		}
	})

	t.Run("label change of a state in use is allowed", func(t *testing.T) {
		s, id := newStateDefinitionService(true)

		e, err := s.Update(id, "approved", "Accepted", color, icon, nil, false, false, 0)

		if err != nil {
			t.Fatalf("Update() error = %v, want nil", err)
		}
		if e.Label != "Accepted" {
			t.Errorf("label = %q, want %q", e.Label, "Accepted")
		}
		if e.Name != "approved" {
			t.Errorf("name = %q, want %q", e.Name, "approved")
		}
	})

	t.Run("rename of an unused state is allowed", func(t *testing.T) {
		s, id := newStateDefinitionService(false)

		e, err := s.Update(id, "accepted", "Accepted", color, icon, nil, false, false, 0)

		if err != nil {
			t.Fatalf("Update() error = %v, want nil", err)
		}
		if e.Name != "accepted" {
			t.Errorf("name = %q, want %q", e.Name, "accepted")
		}
	})
}
