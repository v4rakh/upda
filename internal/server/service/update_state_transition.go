package service

import (
	"context"

	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/rs/zerolog/log"
)

type UpdateStateTransitionService struct {
	repo         repository.UpdateStateTransitionRepository
	stateDefRepo repository.UpdateStateDefinitionRepository
}

func NewUpdateStateTransitionService(r repository.UpdateStateTransitionRepository, stateDefRepo repository.UpdateStateDefinitionRepository) *UpdateStateTransitionService {
	return &UpdateStateTransitionService{
		repo:         r,
		stateDefRepo: stateDefRepo,
	}
}

func (s *UpdateStateTransitionService) Get(ctx context.Context, id string) (*model.UpdateStateTransition, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	return s.repo.Find(ctx, id)
}

func (s *UpdateStateTransitionService) GetAll(ctx context.Context) ([]*model.UpdateStateTransition, error) {
	return s.repo.FindAll(ctx)
}

func (s *UpdateStateTransitionService) GetByFromStateId(ctx context.Context, fromStateId string) ([]*model.UpdateStateTransition, error) {
	if fromStateId == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	return s.repo.FindByFromStateId(ctx, fromStateId)
}

func (s *UpdateStateTransitionService) GetByFromStateName(ctx context.Context, fromStateName string) ([]*model.UpdateStateTransition, error) {
	if fromStateName == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	return s.repo.FindByFromStateName(ctx, fromStateName)
}

// IsTransitionAllowed checks if a transition from one state to another is allowed.
// Returns true if:
// - The source and target state are the same
// - The target state is the initial state
// - The transition explicitly exists in the transitions table
func (s *UpdateStateTransitionService) IsTransitionAllowed(ctx context.Context, fromStateName string, toStateName string) (bool, error) {
	if fromStateName == "" || toStateName == "" {
		return false, service_error.ErrValidationNotBlank
	}

	// Same state transition is always allowed
	if fromStateName == toStateName {
		return true, nil
	}

	// Check if target state exists
	target, err := s.stateDefRepo.FindByName(ctx, toStateName)
	if err != nil {
		return false, err
	}
	// without this, a state lacking outgoing transitions traps its updates, for good if it skips new versions
	if target.IsInitial {
		return true, nil
	}

	return s.repo.IsTransitionAllowed(ctx, fromStateName, toStateName)
}

func (s *UpdateStateTransitionService) Create(ctx context.Context, fromStateId string, toStateId string) (*model.UpdateStateTransition, error) {
	if fromStateId == "" || toStateId == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	// Verify from state exists
	_, err := s.stateDefRepo.Find(ctx, fromStateId)
	if err != nil {
		return nil, err
	}

	// Verify to state exists
	_, err = s.stateDefRepo.Find(ctx, toStateId)
	if err != nil {
		return nil, err
	}

	// Cannot create self-transition
	if fromStateId == toStateId {
		return nil, service_error.ErrValidationNotBlank
	}

	// Check if transition already exists
	exists, err := s.repo.Exists(ctx, fromStateId, toStateId)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, service_error.ErrResourceConflict
	}

	e, err := s.repo.Create(ctx, fromStateId, toStateId)
	if err != nil {
		return nil, err
	}

	log.Ctx(ctx).Info().Msgf("Created update state transition from '%s' to '%s'", e.FromState.Name, e.ToState.Name)
	return e, nil
}

func (s *UpdateStateTransitionService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return service_error.ErrValidationNotBlank
	}

	existing, err := s.repo.Find(ctx, id)
	if err != nil {
		return err
	}

	if _, err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	log.Ctx(ctx).Info().Msgf("Deleted update state transition from '%s' to '%s'", existing.FromState.Name, existing.ToState.Name)
	return nil
}
