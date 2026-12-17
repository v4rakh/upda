package service

import (
	"context"
	"encoding/json"

	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/dto"
	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog/log"
)

type ActionService struct {
	repo         repository.ActionRepository
	eventService *EventService
}

func NewActionService(r repository.ActionRepository, e *EventService) *ActionService {
	return &ActionService{
		repo:         r,
		eventService: e,
	}
}

func (s *ActionService) Get(ctx context.Context, id string) (*model.Action, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	e, err := s.repo.Find(ctx, id)

	if err != nil {
		return nil, err
	}

	return e, nil
}

func (s *ActionService) Create(ctx context.Context, label string, t constant.ActionType, matchEvent *string, matchHost *string, matchApplication *string, matchProvider *string, payload interface{}, enabled bool) (*model.Action, error) {
	if label == "" || t == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	if isValid, validationErr := s.IsValidPayload(t, payload); !isValid {
		return nil, service_error.NewServiceError(service_error.ErrCodeIllegalArgument, validationErr)
	}

	var err error
	var e *model.Action
	if e, err = s.repo.Create(ctx, label, t.String(), matchEvent, matchHost, matchApplication, matchProvider, payload, enabled); err != nil {
		return nil, err
	} else {
		log.Ctx(ctx).Info().Msg("Created action")
		return e, nil
	}
}

func (s *ActionService) IsValidPayload(t constant.ActionType, payload interface{}) (bool, error) {
	if t == "" {
		return false, service_error.ErrValidationNotBlank
	}
	if payload == nil {
		return false, service_error.ErrValidationNotEmpty
	}

	switch t {
	case constant.ActionTypeShoutrrr:
		return isValidPayloadOf[dto.ActionPayloadShoutrrrDto](payload)
	case constant.ActionTypeYafe:
		return isValidPayloadOf[dto.ActionPayloadYafeDto](payload)
	}

	return true, nil
}

func isValidPayloadOf[T any](payload interface{}) (bool, error) {
	pb, err := json.Marshal(payload)
	if err != nil {
		return false, err
	}

	var p T
	if err = json.Unmarshal(pb, &p); err != nil {
		return false, err
	}

	if err = validator.New().Struct(p); err != nil {
		return false, err
	}

	return true, nil
}

func (s *ActionService) UpdateLabel(ctx context.Context, id string, label string) (*model.Action, error) {
	if id == "" || label == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.Action
	var err error

	if _, err = s.Get(ctx, id); err != nil {
		return nil, err
	}

	if e, err = s.repo.UpdateLabel(ctx, id, label); err != nil {
		return nil, err
	}

	log.Ctx(ctx).Info().Msgf("Modified action '%v'", id)
	return e, nil
}

func (s *ActionService) UpdateMatchEvent(ctx context.Context, id string, matchEvent *string) (*model.Action, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.Action
	var err error

	if _, err = s.Get(ctx, id); err != nil {
		return nil, err
	}

	if e, err = s.repo.UpdateMatchEvent(ctx, id, matchEvent); err != nil {
		return nil, err
	}

	log.Ctx(ctx).Info().Msgf("Modified action '%v'", id)
	return e, nil
}

func (s *ActionService) UpdateMatchApplication(ctx context.Context, id string, matchApplication *string) (*model.Action, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.Action
	var err error

	if _, err = s.Get(ctx, id); err != nil {
		return nil, err
	}

	if e, err = s.repo.UpdateMatchApplication(ctx, id, matchApplication); err != nil {
		return nil, err
	}

	log.Ctx(ctx).Info().Msgf("Modified action '%v'", id)
	return e, nil
}

func (s *ActionService) UpdateMatchProvider(ctx context.Context, id string, matchProvider *string) (*model.Action, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.Action
	var err error

	if _, err = s.Get(ctx, id); err != nil {
		return nil, err
	}

	if e, err = s.repo.UpdateMatchProvider(ctx, id, matchProvider); err != nil {
		return nil, err
	}

	log.Ctx(ctx).Info().Msgf("Modified action '%v'", id)
	return e, nil
}

func (s *ActionService) UpdateMatchHost(ctx context.Context, id string, matchHost *string) (*model.Action, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.Action
	var err error

	if _, err = s.Get(ctx, id); err != nil {
		return nil, err
	}

	if e, err = s.repo.UpdateMatchHost(ctx, id, matchHost); err != nil {
		return nil, err
	}

	log.Ctx(ctx).Info().Msgf("Modified action '%v'", id)
	return e, nil
}

func (s *ActionService) UpdateTypeAndPayload(ctx context.Context, id string, t constant.ActionType, payload interface{}) (*model.Action, error) {
	if id == "" || t == "" {
		return nil, service_error.ErrValidationNotBlank
	}
	if payload == nil {
		return nil, service_error.ErrValidationNotEmpty
	}

	var e *model.Action
	var err error

	if _, err = s.Get(ctx, id); err != nil {
		return nil, err
	}

	if isValid, validationErr := s.IsValidPayload(t, payload); !isValid {
		return nil, service_error.NewServiceError(service_error.ErrCodeIllegalArgument, validationErr)
	}

	if e, err = s.repo.UpdateTypeAndPayload(ctx, id, t.String(), payload); err != nil {
		return nil, err
	}

	log.Ctx(ctx).Info().Msgf("Modified action '%v'", id)
	return e, nil
}

func (s *ActionService) UpdateEnabled(ctx context.Context, id string, enabled bool) (*model.Action, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.Action
	var err error

	if _, err = s.Get(ctx, id); err != nil {
		return nil, err
	}

	if e, err = s.repo.UpdateEnabled(ctx, id, enabled); err != nil {
		return nil, err
	}

	log.Ctx(ctx).Info().Msgf("Modified action '%v'", id)
	return e, nil
}

func (s *ActionService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return service_error.ErrValidationNotBlank
	}

	e, err := s.Get(ctx, id)
	if err != nil {
		return err
	}

	if _, err = s.repo.Delete(ctx, e.ID.String()); err != nil {
		return err
	}

	log.Ctx(ctx).Info().Msgf("Deleted action '%v'", id)

	return nil
}

func (s *ActionService) Paginate(ctx context.Context, page int, pageSize int, orderBy string, order string) ([]*model.Action, error) {
	return s.repo.Paginate(ctx, page, pageSize, orderBy, order)
}

func (s *ActionService) Count(ctx context.Context) (int64, error) {
	return s.repo.Count(ctx)
}

func (s *ActionService) GetAll(ctx context.Context) ([]*model.Action, error) {
	return s.repo.FindAll(ctx)
}

func (s *ActionService) GetByEnabled(ctx context.Context, enabled bool) ([]*model.Action, error) {
	return s.repo.FindByEnabled(ctx, enabled)
}
