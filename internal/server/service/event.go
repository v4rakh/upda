package service

import (
	"context"
	"errors"
	"time"

	"git.myservermanager.com/varakh/upda/api"
	"git.myservermanager.com/varakh/upda/internal/json"
	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/dto"
	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/rs/zerolog/log"
)

type EventService struct {
	repo                   repository.EventRepository
	stateDefinitionService *UpdateStateDefinitionService
}

func NewEventService(r repository.EventRepository, stateDefinitionService *UpdateStateDefinitionService) *EventService {
	return &EventService{
		repo:                   r,
		stateDefinitionService: stateDefinitionService,
	}
}

// resolveStateLabel looks up the label for a state name. Returns the name itself as fallback.
func (s *EventService) resolveStateLabel(ctx context.Context, stateName string) string {
	if stateName == "" {
		return ""
	}
	if s.stateDefinitionService == nil {
		return stateName
	}
	def, err := s.stateDefinitionService.GetByName(ctx, stateName)
	if err != nil || def == nil {
		return stateName
	}
	return def.Label
}

func (s *EventService) CreateUpdateCreated(ctx context.Context, e *model.Update) *model.Event {
	if e == nil {
		return nil
	}

	s.CreateWithWarnOnly(ctx, constant.EventNameUpdateCreated, &api.EventPayloadUpdateCreatedDto{
		ID:          e.ID.String(),
		Application: e.Application,
		Provider:    e.Provider,
		Host:        e.Host,
		Version:     e.Version,
		State:       e.State,
		StateLabel:  s.resolveStateLabel(ctx, e.State),
	})

	return nil
}

func (s *EventService) CreateUpdateUpdated(ctx context.Context, old *model.Update, updated *model.Update) *model.Event {
	if old == nil || updated == nil {
		return nil
	}

	eventName := constant.EventNameUpdateUpdated

	if old.State != updated.State {
		eventName = constant.EventNameUpdateUpdatedState
	}

	if old.Version != updated.Version {
		eventName = constant.EventNameUpdateUpdatedVersion
	}

	s.CreateWithWarnOnly(ctx, eventName, &api.EventPayloadUpdateUpdatedDto{
		ID:              updated.ID.String(),
		Application:     updated.Application,
		Provider:        updated.Provider,
		Host:            updated.Host,
		VersionPrior:    old.Version,
		Version:         updated.Version,
		StatePrior:      old.State,
		StatePriorLabel: s.resolveStateLabel(ctx, old.State),
		State:           updated.State,
		StateLabel:      s.resolveStateLabel(ctx, updated.State),
	})

	return nil
}

func (s *EventService) CreateUpdateDeleted(ctx context.Context, e *model.Update) *model.Event {
	if e == nil {
		return nil
	}

	s.CreateWithWarnOnly(ctx, constant.EventNameUpdateDeleted, &api.EventPayloadUpdateDeletedDto{
		Application: e.Application,
		Provider:    e.Provider,
		Host:        e.Host,
		Version:     e.Version,
		State:       e.State,
		StateLabel:  s.resolveStateLabel(ctx, e.State),
	})

	return nil
}

func (s *EventService) CreateCommentCreated(ctx context.Context, comment *model.Comment, update *model.Update) *model.Event {
	if comment == nil || update == nil {
		return nil
	}

	s.CreateWithWarnOnly(ctx, constant.EventNameCommentCreated, &api.EventPayloadCommentCreatedDto{
		CommentID:   comment.ID.String(),
		Author:      comment.Author,
		Content:     comment.Content,
		UpdateID:    update.ID.String(),
		Application: update.Application,
		Provider:    update.Provider,
		Host:        update.Host,
		Version:     update.Version,
		State:       update.State,
		StateLabel:  s.resolveStateLabel(ctx, update.State),
	})

	return nil
}

func (s *EventService) CreateWithWarnOnly(ctx context.Context, name constant.EventName, payload interface{}) *model.Event {
	var e *model.Event
	var err error

	if e, err = s.Create(ctx, name, payload); err != nil {
		log.Ctx(ctx).Warn().Err(err).Msgf("Could not create event '%s'", name)
		return nil
	}

	return e
}

func (s *EventService) Create(ctx context.Context, name constant.EventName, payload interface{}) (*model.Event, error) {
	if name == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.Event
	var err error

	if e, err = s.repo.Create(ctx, name.String(), constant.EventStateCreated.String(), payload); err != nil {
		return nil, err
	}

	log.Ctx(ctx).Info().Msgf("Created event '%v'", e.Name)

	return e, err
}

func (s *EventService) Get(ctx context.Context, id string) (*model.Event, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	return s.repo.Find(ctx, id)
}

func (s *EventService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return service_error.ErrValidationNotBlank
	}

	if _, err := s.Get(ctx, id); err != nil {
		return err
	}

	if _, err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	log.Ctx(ctx).Info().Msgf("Deleted event '%v'", id)
	return nil
}

func (s *EventService) CleanStale(ctx context.Context, time time.Time, state ...constant.EventState) (int64, error) {
	if len(state) == 0 {
		return 0, service_error.ErrValidationNotEmpty
	}

	return s.repo.DeleteByUpdatedAtBeforeAndStates(ctx, time, constant.FromVariadicToStr(state...)...)
}

func (s *EventService) Window(ctx context.Context, size int, skip int, orderBy string, order string, updateId *string) ([]*model.Event, error) {
	return s.repo.Window(ctx, size, skip, orderBy, order, updateId)
}

func (s *EventService) WindowHasNext(ctx context.Context, size int, skip int, orderBy string, order string, updateId *string) (bool, error) {
	return s.repo.WindowHasNext(ctx, size, skip, orderBy, order, updateId)
}

func (s *EventService) Count(ctx context.Context, state ...constant.EventState) (int64, error) {
	return s.repo.Count(ctx, constant.FromVariadicToStr(state...)...)
}

func (s *EventService) GetByState(ctx context.Context, limit int, state ...constant.EventState) ([]*model.Event, error) {
	if len(state) == 0 {
		return nil, service_error.ErrValidationNotEmpty
	}
	if limit <= 0 {
		return nil, service_error.ErrValidationLimitGreaterZero
	}

	return s.repo.FindAllByState(ctx, limit, constant.FromVariadicToStr(state...)...)
}

func (s *EventService) UpdateState(ctx context.Context, id string, state constant.EventState) (*model.Event, error) {
	if id == "" || state == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.Event
	var err error

	if _, err = s.Get(ctx, id); err != nil {
		return nil, err
	}

	if e, err = s.repo.UpdateState(ctx, id, state.String()); err != nil {
		return nil, err
	}

	log.Ctx(ctx).Info().Msgf("Modified event '%v'", id)
	return e, nil
}

func (s *EventService) ExtractPayloadInfo(event *model.Event) (*dto.EventPayloadInformationDto, error) {
	if event == nil {
		return nil, service_error.ErrValidationNotEmpty
	}

	var err error
	var bytes []byte

	if bytes, err = event.Payload.MarshalJSON(); err != nil {
		return nil, service_error.NewServiceError(service_error.ErrCodeGeneral, err)
	}

	switch event.Name {
	case constant.EventNameUpdateCreated.String():
		var p api.EventPayloadUpdateCreatedDto
		if p, err = json.UnmarshalGenericJSON[api.EventPayloadUpdateCreatedDto](bytes); err != nil {
			return nil, service_error.NewServiceError(service_error.ErrCodeGeneral, err)
		}
		return &dto.EventPayloadInformationDto{Host: p.Host, Application: p.Application, Provider: p.Provider, Version: p.Version, State: p.State, StateLabel: p.StateLabel}, nil
	case constant.EventNameUpdateDeleted.String():
		var p api.EventPayloadUpdateDeletedDto
		if p, err = json.UnmarshalGenericJSON[api.EventPayloadUpdateDeletedDto](bytes); err != nil {
			return nil, service_error.NewServiceError(service_error.ErrCodeGeneral, err)
		}
		return &dto.EventPayloadInformationDto{Host: p.Host, Application: p.Application, Provider: p.Provider, Version: p.Version, State: p.State, StateLabel: p.StateLabel}, nil
	case constant.EventNameUpdateUpdatedState.String(), constant.EventNameUpdateUpdatedVersion.String(), constant.EventNameUpdateUpdated.String():
		var p api.EventPayloadUpdateUpdatedDto
		if p, err = json.UnmarshalGenericJSON[api.EventPayloadUpdateUpdatedDto](bytes); err != nil {
			return nil, service_error.NewServiceError(service_error.ErrCodeGeneral, err)
		}
		return &dto.EventPayloadInformationDto{Host: p.Host, Application: p.Application, Provider: p.Provider, Version: p.Version, State: p.State, StateLabel: p.StateLabel}, nil
	case constant.EventNameCommentCreated.String():
		var p api.EventPayloadCommentCreatedDto
		if p, err = json.UnmarshalGenericJSON[api.EventPayloadCommentCreatedDto](bytes); err != nil {
			return nil, service_error.NewServiceError(service_error.ErrCodeGeneral, err)
		}
		return &dto.EventPayloadInformationDto{Host: p.Host, Application: p.Application, Provider: p.Provider, Version: p.Version, State: p.State, StateLabel: p.StateLabel, CommentAuthor: p.Author, CommentContent: p.Content}, nil
	}

	return nil, service_error.NewServiceError(service_error.ErrCodeGeneral, errors.New("no matching event found"))
}
