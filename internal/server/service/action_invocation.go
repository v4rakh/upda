package service

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"git.myservermanager.com/varakh/upda/internal/json"
	"git.myservermanager.com/varakh/upda/internal/meta"
	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/dto"
	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	strutil "git.myservermanager.com/varakh/upda/internal/str"
	"github.com/nicholas-fedor/shoutrrr"
	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

var errEnqueueIncomplete = errors.New("could not enqueue every matching action")

// staleRunningAfter is far longer than a send takes, so only invocations whose process died are requeued
const staleRunningAfter = 15 * time.Minute

type ActionInvocationService struct {
	repo            repository.ActionInvocationRepository
	actionService   *ActionService
	eventService    *EventService
	secretService   *SecretService
	constantService *ConstantService
}

func NewActionInvocationService(r repository.ActionInvocationRepository, a *ActionService, e *EventService, s *SecretService, c *ConstantService) *ActionInvocationService {
	return &ActionInvocationService{
		repo:            r,
		actionService:   a,
		eventService:    e,
		secretService:   s,
		constantService: c,
	}
}

func (s *ActionInvocationService) Enqueue(ctx context.Context, batchSize int) error {
	if batchSize <= 0 {
		return service_error.NewServiceError(service_error.ErrCodeGeneral, errors.New("cannot enqueue actions from events with invalid configured batch size"))
	}

	var events []*model.Event
	var err error

	if events, err = s.eventService.GetByState(ctx, batchSize, constant.EventStateCreated); err != nil {
		return err
	}

	var actions []*model.Action
	if actions, err = s.actionService.GetByEnabled(ctx, true); err != nil {
		return err
	}

	for _, event := range events {
		if err = s.EnqueueFromEvent(ctx, event, actions); err != nil {
			log.Ctx(ctx).Error().Err(err).Msgf("Could not enqueue action for event '%s' (%s)", event.Name, event.ID)
		}
	}

	return nil
}

func (s *ActionInvocationService) EnqueueFromEvent(ctx context.Context, event *model.Event, actions []*model.Action) error {
	if event == nil || actions == nil {
		return service_error.NewServiceError(service_error.ErrCodeIllegalArgument, service_error.ErrValidationNotEmpty)
	}

	var err error

	// match requires event payload
	var eventPayload *dto.EventPayloadInformationDto
	if eventPayload, err = s.eventService.ExtractPayloadInfo(event); err != nil {
		return err
	}

	filteredActions := make([]*model.Action, 0)

	for _, action := range actions {
		matchesEvent := action.MatchEvent == nil || *action.MatchEvent == event.Name
		matchesHost := action.MatchHost == nil || *action.MatchHost == eventPayload.Host
		matchesApplication := action.MatchApplication == nil || *action.MatchApplication == eventPayload.Application
		matchesProvider := action.MatchProvider == nil || *action.MatchProvider == eventPayload.Provider

		if matchesEvent && matchesHost && matchesApplication && matchesProvider {
			filteredActions = append(filteredActions, action)
		}
	}

	if len(filteredActions) == 0 {
		log.Ctx(ctx).Debug().Msgf("No actions found which match event '%s', nothing to enqueue", event.Name)
	}

	enqueueFailed := false

	for _, action := range filteredActions {
		if _, err = s.Create(ctx, event, action, constant.ActionInvocationStateCreated); err != nil {
			// an earlier attempt already enqueued this action, e.g. one interrupted before the event was marked
			if errors.Is(err, service_error.ErrResourceConflict) {
				log.Ctx(ctx).Debug().Msgf("Action '%s' (%v) is already enqueued for event '%v'", action.Label, action.ID, event.ID)
				continue
			}
			log.Ctx(ctx).Error().Err(err).Msgf("Could not enqueue action '%s' (%v)", action.Label, action.ID)
			enqueueFailed = true
			continue
		}
	}

	// leave the event claimable so the next run retries the failed action, which the unique event and
	// action pair keeps from sending twice
	if enqueueFailed {
		return service_error.NewServiceError(service_error.ErrCodeGeneral, errEnqueueIncomplete)
	}

	// mark event as enqueued
	if _, err = s.eventService.UpdateState(ctx, event.ID.String(), constant.EventStateEnqueued); err != nil {
		return err
	}

	return nil
}

// Invoke claims each pending invocation before running it, because without a distributed lock another replica
// can select the same invocation in the same tick
func (s *ActionInvocationService) Invoke(ctx context.Context, batchSize int, maxRetries int) error {
	if batchSize <= 0 {
		return service_error.NewServiceError(service_error.ErrCodeGeneral, errors.New("cannot invoke actions with invalid configured batch size"))
	}
	if maxRetries <= 0 {
		return service_error.NewServiceError(service_error.ErrCodeGeneral, errors.New("cannot invoke actions with invalid configured max retries"))
	}

	var err error
	var actionInvocations []*model.ActionInvocation

	var requeued int64
	if requeued, err = s.repo.RequeueRunning(ctx, time.Now().Add(-staleRunningAfter), maxRetries); err != nil {
		log.Ctx(ctx).Error().Err(err).Msg("Could not requeue action invocations stuck in running")
	} else if requeued > 0 {
		log.Ctx(ctx).Warn().Int64("count", requeued).Msg("Requeued action invocations stuck in running")
	}

	if actionInvocations, err = s.GetByState(ctx, batchSize, maxRetries, constant.ActionInvocationStateCreated, constant.ActionInvocationStateRetrying); err != nil {
		return err
	}

	if len(actionInvocations) == 0 {
		log.Ctx(ctx).Debug().Msgf("No action invocations found to process")
		return nil
	}

	for _, actionInvocation := range actionInvocations {
		// on shutdown, stop before claiming another invocation so none is left running
		if err = ctx.Err(); err != nil {
			return err
		}

		var claimed bool
		if claimed, err = s.repo.Claim(ctx, actionInvocation.ID.String(), constant.ActionInvocationStateRunning.String(),
			constant.ActionInvocationStateCreated.String(), constant.ActionInvocationStateRetrying.String()); err != nil {
			log.Ctx(ctx).Error().Err(err).Msgf("Could not mark action invocation '%v' as running", actionInvocation.ID)
			continue
		}
		if !claimed {
			log.Ctx(ctx).Debug().Msgf("Action invocation '%v' was claimed by another process", actionInvocation.ID)
			continue
		}

		s.invokeClaimed(ctx, actionInvocation, maxRetries)
	}

	return nil
}

// invokeClaimed runs one claimed invocation in its own span, as the polling tick around it is no trace worth keeping
func (s *ActionInvocationService) invokeClaimed(ctx context.Context, actionInvocation *model.ActionInvocation, maxRetries int) {
	ctx, span := otel.Tracer(meta.Name).Start(ctx, "action invocation", trace.WithAttributes(
		attribute.String("upda.action_invocation.id", actionInvocation.ID.String()),
		attribute.String("upda.action.id", actionInvocation.ActionID),
		attribute.String("upda.event.id", actionInvocation.EventID),
		attribute.Int("upda.action_invocation.retry_count", actionInvocation.RetryCount),
	))
	defer span.End()
	if sc := span.SpanContext(); sc.IsValid() {
		ctx = log.With().Str("trace_id", sc.TraceID().String()).Logger().WithContext(ctx)
	}
	// shutdown cancels only the action itself: the claimed invocation must still record its outcome, or it
	// stays running until requeued and sends again
	execCtx := ctx
	ctx = context.WithoutCancel(ctx)

	log.Ctx(ctx).Debug().Msgf("Invoking action '%v' for event '%v'", actionInvocation.ActionID, actionInvocation.EventID)

	var err error
	var event *model.Event
	if event, err = s.eventService.Get(ctx, actionInvocation.EventID); err != nil {
		log.Ctx(ctx).Error().Err(err).Msgf("Could not find event '%v' for action '%v' and action invocation '%v'", actionInvocation.EventID, actionInvocation.ActionID, actionInvocation.ID)
		s.fail(ctx, actionInvocation, maxRetries, err)
		return
	}

	var eventPayload *dto.EventPayloadInformationDto
	if eventPayload, err = s.eventService.ExtractPayloadInfo(event); err != nil {
		log.Ctx(ctx).Error().Err(err).Msgf("Could not extract event's '%v' information for action '%v' and action invocation '%v'", actionInvocation.EventID, actionInvocation.ActionID, actionInvocation.ID)
		s.fail(ctx, actionInvocation, maxRetries, err)
		return
	}

	var action *model.Action
	if action, err = s.actionService.Get(ctx, actionInvocation.ActionID); err != nil {
		log.Ctx(ctx).Error().Err(err).Msgf("Could not find action '%v' for action invocation '%v'", actionInvocation.ActionID, actionInvocation.ID)
		s.fail(ctx, actionInvocation, maxRetries, err)
		return
	}
	span.SetAttributes(attribute.String("upda.action.type", action.Type), attribute.String("upda.event.name", event.Name))

	if err = s.Execute(execCtx, action, eventPayload); err != nil {
		log.Ctx(ctx).Error().Err(err).Msgf("Could not invoke action '%s' (%v) for action invocation '%v'", action.Label, action.ID, actionInvocation.ID)
		s.fail(ctx, actionInvocation, maxRetries, err)
		return
	}

	log.Ctx(ctx).Debug().Msgf("Processed action invocation '%v' for event '%s' (%v) and action '%s' (%v)", actionInvocation.ID, event.Name, event.ID, action.Label, action.ID)
	if _, err = s.UpdateState(ctx, actionInvocation.ID.String(), constant.ActionInvocationStateSuccess); err != nil {
		log.Ctx(ctx).Error().Err(err).Msgf("Could not mark action invocation '%v' as success", actionInvocation.ID)
	}
	if _, err = s.UpdateMessage(ctx, actionInvocation.ID.String(), nil); err != nil {
		log.Ctx(ctx).Error().Err(err).Msgf("Could not update action invocation '%v' message", actionInvocation.ID)
	}
}

// fail moves a claimed invocation to retrying, or to error once it used up its retries. Every error
// path after the claim calls it, so an invocation never stays in running
func (s *ActionInvocationService) fail(ctx context.Context, actionInvocation *model.ActionInvocation, maxRetries int, cause error) {
	span := trace.SpanFromContext(ctx)
	span.RecordError(cause)
	span.SetStatus(codes.Error, cause.Error())

	newRetryCount := actionInvocation.RetryCount + 1
	newState := constant.ActionInvocationStateRetrying

	if newRetryCount >= maxRetries {
		log.Ctx(ctx).Info().Msgf("Action invocation '%v' exceeded max retry count of '%d'. Not trying again.", actionInvocation.ID, newRetryCount)
		newState = constant.ActionInvocationStateError
	}

	if err := s.repo.UpdateFailure(ctx, actionInvocation.ID.String(), newState.String(), newRetryCount, cause.Error()); err != nil {
		log.Ctx(ctx).Error().Err(err).Msgf("Could not mark action invocation '%v' as '%v'", actionInvocation.ID, newState)
	}
}

// Execute runs an action for one event. A shoutrrr action sends to every URL before it returns the joined
// errors, so one failing target does not keep the others from receiving the message
func (s *ActionInvocationService) Execute(ctx context.Context, action *model.Action, eventPayloadInfo *dto.EventPayloadInformationDto) error {
	if action == nil || eventPayloadInfo == nil {
		return service_error.ErrValidationNotEmpty
	}

	var err error
	var bytes []byte

	if bytes, err = action.Payload.MarshalJSON(); err != nil {
		return service_error.NewServiceError(service_error.ErrCodeGeneral, err)
	}

	switch action.Type {
	case constant.ActionTypeShoutrrr.String():
		var payload dto.ActionPayloadShoutrrrDto
		if payload, err = json.UnmarshalGenericJSON[dto.ActionPayloadShoutrrrDto](bytes); err != nil {
			return service_error.NewServiceError(service_error.ErrCodeGeneral, err)
		}

		// event data is untrusted: replace variables last, so that markers within event data are never expanded
		body := s.replaceConstants(ctx, payload.Body)
		body = s.replaceSecrets(ctx, body)
		body = s.replaceVars(body, eventPayloadInfo, nil)

		var errs []error
		for _, url := range payload.Urls {
			url = s.replaceConstants(ctx, url)
			url = s.replaceSecrets(ctx, url)
			url = s.replaceVars(url, eventPayloadInfo, escapeURLValue)
			errs = append(errs, shoutrrr.SendContext(ctx, url, body, nil))
		}
		if err = errors.Join(errs...); err != nil {
			return err
		}
	case constant.ActionTypeYafe.String():
		var payload dto.ActionPayloadYafeDto
		if payload, err = json.UnmarshalGenericJSON[dto.ActionPayloadYafeDto](bytes); err != nil {
			return service_error.NewServiceError(service_error.ErrCodeGeneral, err)
		}

		// event data is untrusted: variables only reach input values, so an event can never pick the flow or target
		url := s.replaceSecrets(ctx, s.replaceConstants(ctx, payload.Url))
		apiKey := s.replaceSecrets(ctx, s.replaceConstants(ctx, payload.ApiKey))
		flow := s.replaceSecrets(ctx, s.replaceConstants(ctx, payload.Flow))
		inputs := make(map[string]string, len(payload.Inputs))
		for k, v := range payload.Inputs {
			inputs[k] = s.replaceVars(s.replaceSecrets(ctx, s.replaceConstants(ctx, v)), eventPayloadInfo, nil)
		}

		var jobID string
		if jobID, err = enqueueYafeJob(ctx, url, apiKey, flow, inputs); err != nil {
			return err
		}
		log.Ctx(ctx).Info().Str("jobId", jobID).Str("flow", flow).Msg("Enqueued yafe job")
	default:
		return service_error.NewServiceError(service_error.ErrCodeGeneral, errors.New("no matching action type found for invocation"))
	}

	return nil
}

func (s *ActionInvocationService) replaceSecrets(ctx context.Context, str string) string {
	if str == "" {
		return str
	}

	var matches = strutil.ExtractBetween(str, "<SECRET>", "</SECRET>")
	var err error

	for _, match := range matches {
		var val string
		if val, err = s.secretService.GetValueByKey(ctx, match[1]); err != nil {
			log.Ctx(ctx).Warn().Err(err).Msgf("Could not inject secret '%s'", match[1])
			continue
		}
		str = strings.ReplaceAll(str, match[0], val)
	}

	return str
}

func (s *ActionInvocationService) replaceConstants(ctx context.Context, str string) string {
	if str == "" {
		return str
	}

	var matches = strutil.ExtractBetween(str, "<CONST>", "</CONST>")
	var err error

	for _, match := range matches {
		var val string
		if val, err = s.constantService.GetValueByKey(ctx, match[1]); err != nil {
			log.Ctx(ctx).Warn().Err(err).Msgf("Could not inject constant '%s'", match[1])
			continue
		}
		str = strings.ReplaceAll(str, match[0], val)
	}

	return str
}

// replaceVars replaces all variables in a single pass, so that markers within replaced values are not expanded
// escape, when not nil, is applied to every substituted value
func (s *ActionInvocationService) replaceVars(str string, eventPayloadInfo *dto.EventPayloadInformationDto, escape func(string) string) string {
	if str == "" || eventPayloadInfo == nil {
		return str
	}
	if escape == nil {
		escape = func(v string) string { return v }
	}

	return strings.NewReplacer(
		"<VAR>APPLICATION</VAR>", escape(eventPayloadInfo.Application),
		"<VAR>PROVIDER</VAR>", escape(eventPayloadInfo.Provider),
		"<VAR>HOST</VAR>", escape(eventPayloadInfo.Host),
		"<VAR>VERSION</VAR>", escape(eventPayloadInfo.Version),
		"<VAR>STATE</VAR>", escape(eventPayloadInfo.State),
		"<VAR>COMMENT_AUTHOR</VAR>", escape(eventPayloadInfo.CommentAuthor),
		"<VAR>COMMENT_CONTENT</VAR>", escape(eventPayloadInfo.CommentContent),
	).Replace(str)
}

// escapeURLValue percent-encodes every reserved character, so an event value cannot change the path,
// query or target of a URL it is substituted into
func escapeURLValue(v string) string {
	return strings.ReplaceAll(url.QueryEscape(v), "+", "%20")
}

func (s *ActionInvocationService) Paginate(ctx context.Context, page int, pageSize int, orderBy string, order string) ([]*model.ActionInvocation, error) {
	return s.repo.Paginate(ctx, page, pageSize, orderBy, order)
}

func (s *ActionInvocationService) Get(ctx context.Context, id string) (*model.ActionInvocation, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	e, err := s.repo.Find(ctx, id)

	if err != nil {
		return nil, err
	}

	return e, nil
}

func (s *ActionInvocationService) GetByState(ctx context.Context, limit int, maxRetries int, state ...constant.ActionInvocationState) ([]*model.ActionInvocation, error) {
	if len(state) == 0 {
		return nil, service_error.ErrValidationNotEmpty
	}
	if limit <= 0 {
		return nil, service_error.ErrValidationLimitGreaterZero
	}
	if maxRetries <= 0 {
		return nil, service_error.ErrValidationMaxRetriesGreaterZero
	}

	return s.repo.FindAllByState(ctx, limit, maxRetries, constant.FromVariadicToStr(state...)...)
}

func (s *ActionInvocationService) Count(ctx context.Context) (int64, error) {
	return s.repo.Count(ctx)
}

func (s *ActionInvocationService) Delete(ctx context.Context, id string) error {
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

func (s *ActionInvocationService) UpdateState(ctx context.Context, id string, state constant.ActionInvocationState) (*model.ActionInvocation, error) {
	if id == "" || state == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.ActionInvocation
	var err error

	if _, err = s.Get(ctx, id); err != nil {
		return nil, err
	}

	if e, err = s.repo.UpdateState(ctx, id, state.String()); err != nil {
		return nil, err
	}

	log.Ctx(ctx).Info().Msgf("Modified action invocation '%v'", id)
	return e, nil
}

func (s *ActionInvocationService) UpdateMessage(ctx context.Context, id string, message *string) (*model.ActionInvocation, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.ActionInvocation
	var err error

	if _, err = s.Get(ctx, id); err != nil {
		return nil, err
	}

	if e, err = s.repo.UpdateMessage(ctx, id, message); err != nil {
		return nil, err
	}

	log.Ctx(ctx).Info().Msgf("Modified action invocation '%v'", id)
	return e, nil
}

func (s *ActionInvocationService) Create(ctx context.Context, event *model.Event, action *model.Action, state constant.ActionInvocationState) (*model.ActionInvocation, error) {
	if state == "" {
		return nil, service_error.ErrValidationNotBlank
	}
	if action == nil || event == nil {
		return nil, service_error.ErrValidationNotEmpty
	}

	var err error
	var e *model.ActionInvocation
	if e, err = s.repo.Create(ctx, event.ID.String(), action.ID.String(), state.String()); err != nil {
		return nil, err
	} else {
		log.Ctx(ctx).Info().Msg("Created action invocation")
		return e, nil
	}
}

func (s *ActionInvocationService) CleanStale(ctx context.Context, time time.Time, maxRetries int, state ...constant.ActionInvocationState) (int64, error) {
	if len(state) == 0 {
		return 0, service_error.ErrValidationNotEmpty
	}

	return s.repo.DeleteByUpdatedAtBeforeAndStates(ctx, time, maxRetries, constant.FromVariadicToStr(state...)...)
}
