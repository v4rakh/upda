package service

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"time"

	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/rs/zerolog/log"
)

type UpdateService struct {
	repo                   repository.UpdateRepository
	eventService           *EventService
	stateDefService        *UpdateStateDefinitionService
	stateTransitionService *UpdateStateTransitionService
}

func NewUpdateService(r repository.UpdateRepository, e *EventService, stateDefService *UpdateStateDefinitionService, stateTransitionService *UpdateStateTransitionService) *UpdateService {
	return &UpdateService{
		repo:                   r,
		eventService:           e,
		stateDefService:        stateDefService,
		stateTransitionService: stateTransitionService,
	}
}

func (s *UpdateService) Get(ctx context.Context, id string) (*model.Update, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	return s.repo.Find(ctx, id)
}

func (s *UpdateService) GetAll(ctx context.Context) ([]*model.Update, error) {
	return s.repo.FindAll(ctx)
}

// Upsert inserts or updates an update
// a concurrent caller can win the race between the lookup and the insert, so the loser retries once and
// lands in the update branch rather than reporting a conflict
func (s *UpdateService) Upsert(ctx context.Context, application string, provider string, host string, version string, metadata interface{}) (*model.Update, error) {
	e, err := s.upsert(ctx, application, provider, host, version, metadata)
	if err != nil && errors.Is(err, service_error.ErrResourceConflict) {
		log.Ctx(ctx).Debug().Msgf("Update '%s/%s/%s' was created concurrently, retrying as an update", application, provider, host)
		return s.upsert(ctx, application, provider, host, version, metadata)
	}

	return e, err
}

func (s *UpdateService) upsert(ctx context.Context, application string, provider string, host string, version string, metadata interface{}) (*model.Update, error) {
	if application == "" || provider == "" || host == "" || version == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.Update
	var err error

	e, err = s.repo.FindBy(ctx, application, provider, host)

	if err != nil && !errors.Is(err, service_error.ErrResourceNotFound) {
		return nil, err
	} else if err != nil && errors.Is(err, service_error.ErrResourceNotFound) {
		// Get dynamic initial state - required
		// NOTE: must not shadow err, the shared exit below reports it
		initialState, stateErr := s.stateDefService.GetInitial(ctx)
		if stateErr != nil {
			return nil, service_error.ErrInitialStateRequired
		}
		if e, err = s.repo.Create(ctx, application, provider, host, version, initialState.Name, metadata); err != nil {
			return nil, err
		}
		s.eventService.CreateUpdateCreated(ctx, e)
		log.Ctx(ctx).Info().Msgf("Created update '%v'", e)
	} else {
		old := e

		if unchanged(e, version, metadata) {
			return s.markReported(ctx, e)
		}

		// Check if current state has SkipOnNewVersion flag
		currentStateDef, stateErr := s.stateDefService.GetByName(ctx, e.State)
		if stateErr != nil {
			log.Ctx(ctx).Warn().Msgf("Could not find state definition for '%s', proceeding with update", e.State)
		} else if currentStateDef.SkipOnNewVersion {
			log.Ctx(ctx).Info().Msgf("Skipping update '%v' in state '%s' (skipOnNewVersion=true)", e.ID, e.State)
			return s.markReported(ctx, e)
		}

		if e, err = s.repo.Update(ctx, e.ID.String(), version, metadata); err != nil {
			return nil, err
		}
		log.Ctx(ctx).Info().Msgf("Updated update '%v'", e)

		// this reset is deliberately exempt from the transition policy UpdateState enforces: a new version
		// must return the update to triage even where that transition edge was removed
		initialState, initErr := s.stateDefService.GetInitial(ctx)
		if initErr != nil {
			log.Ctx(ctx).Warn().Msg("Could not find initial state for reset")
		} else if e.State != initialState.Name {
			log.Ctx(ctx).Info().Msgf("Setting update '%v' state from '%s' to initial state '%s'", e.ID, e.State, initialState.Name)
			if e, err = s.repo.UpdateState(ctx, e.ID.String(), initialState.Name); err != nil {
				return nil, err
			}
		}

		// after the reset, so the event carries the state the update is left in
		s.eventService.CreateUpdateUpdated(ctx, old, e)
	}

	return e, nil
}

func (s *UpdateService) markReported(ctx context.Context, e *model.Update) (*model.Update, error) {
	now := time.Now()
	if err := s.repo.UpdateReportedAt(ctx, e.ID.String(), now); err != nil {
		return nil, err
	}
	e.ReportedAt = now

	return e, nil
}

// unchanged reports whether a payload repeats the stored version and metadata, so scheduled reporters don't reopen
// triage or trigger actions on every run. Metadata is compared as decoded JSON because jsonb reorders keys.
func unchanged(e *model.Update, version string, metadata interface{}) bool {
	if e.Version != version {
		return false
	}
	if metadata == nil {
		return true
	}

	b, err := json.Marshal(metadata)
	if err != nil {
		return false
	}

	var stored, reported interface{}
	if json.Unmarshal(e.Metadata, &stored) != nil || json.Unmarshal(b, &reported) != nil {
		return false
	}

	return reflect.DeepEqual(stored, reported)
}

func (s *UpdateService) UpdateState(ctx context.Context, id string, state string) (*model.Update, error) {
	if id == "" || state == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.Update
	var err error

	if e, err = s.Get(ctx, id); err != nil {
		return nil, err
	}

	// Validate target state exists
	_, err = s.stateDefService.GetByName(ctx, state)
	if err != nil {
		if errors.Is(err, service_error.ErrResourceNotFound) {
			return nil, service_error.ErrStateNotFound
		}
		return nil, err
	}

	// Validate transition is allowed
	allowed, err := s.stateTransitionService.IsTransitionAllowed(ctx, e.State, state)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, service_error.ErrStateTransitionNotAllowed
	}

	oldUpdate := e
	if e, err = s.repo.UpdateState(ctx, id, state); err != nil {
		return nil, err
	}

	s.eventService.CreateUpdateUpdated(ctx, oldUpdate, e)

	log.Ctx(ctx).Info().Msgf("Modified update '%v'", id)
	return e, nil
}

func (s *UpdateService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return service_error.ErrValidationNotBlank
	}

	var e *model.Update
	var err error
	if e, err = s.Get(ctx, id); err != nil {
		return err
	}

	return s.delete(ctx, e)
}

// DeleteBy deletes every update matching the given attributes exactly, e.g., all of a retired host. Blank attributes
// match anything, but at least one must be given.
func (s *UpdateService) DeleteBy(ctx context.Context, application string, provider string, host string) error {
	if application == "" && provider == "" && host == "" {
		return service_error.ErrValidationNotBlank
	}

	updates, err := s.repo.FindAllBy(ctx, application, provider, host)
	if err != nil {
		return err
	}
	if len(updates) == 0 {
		return service_error.ErrResourceNotFound
	}

	for _, e := range updates {
		if err = s.delete(ctx, e); err != nil {
			return err
		}
	}

	log.Ctx(ctx).Info().Msgf("Deleted '%d' updates of application '%s', provider '%s' and host '%s'", len(updates), application, provider, host)
	return nil
}

// CleanStale deletes the updates not reported since t, e.g., those of a retired host, and reports how many it deleted
func (s *UpdateService) CleanStale(ctx context.Context, t time.Time) (int, error) {
	updates, err := s.repo.FindAllByReportedAtBefore(ctx, t)
	if err != nil {
		return 0, err
	}

	for i, e := range updates {
		if err = s.delete(ctx, e); err != nil {
			return i, err
		}
	}

	return len(updates), nil
}

// delete creates no event when a concurrent delete removed the row first, so the actions run once per update
func (s *UpdateService) delete(ctx context.Context, e *model.Update) error {
	n, err := s.repo.Delete(ctx, e.ID.String())
	if err != nil {
		return err
	}
	if n == 0 {
		return nil
	}

	s.eventService.CreateUpdateDeleted(ctx, e)

	log.Ctx(ctx).Info().Msgf("Deleted update '%v'", e.ID)
	return nil
}

func (s *UpdateService) Paginate(ctx context.Context, page int, pageSize int, orderBy string, order string, searchTerm string, searchIn string, state ...string) ([]*model.Update, error) {
	return s.repo.Paginate(ctx, page, pageSize, orderBy, order, searchTerm, searchIn, state...)
}

func (s *UpdateService) Count(ctx context.Context, searchTerm string, searchIn string, state ...string) (int64, error) {
	return s.repo.Count(ctx, searchTerm, searchIn, state...)
}
