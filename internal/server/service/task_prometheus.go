package service

import (
	"context"

	"git.myservermanager.com/varakh/upda/internal/server/config"
	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"github.com/go-co-op/gocron/v2"
	"github.com/rs/zerolog/log"
)

type PrometheusTask struct {
	updateService          *UpdateService
	stateDefinitionService *UpdateStateDefinitionService
	eventService           *EventService
	actionService          *ActionService
	webhookService         *WebhookService
	prometheusService      *PrometheusService
	taskService            *TaskService
	prometheusConfig       *config.Prometheus
}

const (
	jobNamePrometheusRefresh = "PROMETHEUS_REFRESH"
)

func NewPrometheusTask(u *UpdateService, sd *UpdateStateDefinitionService, e *EventService, w *WebhookService, a *ActionService, p *PrometheusService, t *TaskService, c *config.Prometheus) *PrometheusTask {
	return &PrometheusTask{
		updateService:          u,
		stateDefinitionService: sd,
		eventService:           e,
		actionService:          a,
		webhookService:         w,
		prometheusService:      p,
		taskService:            t,
		prometheusConfig:       c,
	}
}

// Init initializes background tasks for the service, should be called directly after NewPrometheusTask
func (s *PrometheusTask) Init() error {
	return s.configurePrometheusRefreshTask()
}

// configurePrometheusRefreshTask keeps the last gauge values when a read fails, because reporting 0 would fire
// alerts on a database hiccup
func (s *PrometheusTask) configurePrometheusRefreshTask() error {
	if !s.prometheusConfig.Enabled {
		return nil
	}

	if err := s.prometheusService.RegisterGaugeNoLabels(constant.MetricUpdatesTotal, constant.MetricUpdatesTotalHelp); err != nil {
		return err
	}
	if err := s.prometheusService.RegisterGauge(constant.MetricUpdatesByState, constant.MetricUpdatesByStateHelp, []string{constant.MetricUpdatesByStateLabel}); err != nil {
		return err
	}
	if err := s.prometheusService.RegisterGaugeNoLabels(constant.MetricWebhooks, constant.MetricWebhooksHelp); err != nil {
		return err
	}
	if err := s.prometheusService.RegisterGaugeNoLabels(constant.MetricEvents, constant.MetricEventsHelp); err != nil {
		return err
	}
	if err := s.prometheusService.RegisterGaugeNoLabels(constant.MetricActions, constant.MetricActionsHelp); err != nil {
		return err
	}

	runnable := func(ctx context.Context) {
		updates, updatesError := s.updateService.GetAll(ctx)
		if updatesError != nil {
			log.Ctx(ctx).Error().Err(updatesError).Msg("Could not fetch updates for prometheus metric")
		} else if err := s.prometheusService.SetGaugeNoLabels(constant.MetricUpdatesTotal, float64(len(updates))); err != nil {
			log.Ctx(ctx).Error().Err(err).Msg("Could not refresh updates all prometheus metric")
		}

		// Count updates by state dynamically
		stateCounters := make(map[string]int64)
		for _, update := range updates {
			stateCounters[update.State]++
		}

		// Get all state definitions to ensure we report 0 for states with no updates
		stateDefs, stateErr := s.stateDefinitionService.GetAll(ctx)
		if stateErr != nil {
			log.Ctx(ctx).Error().Err(stateErr).Msg("Could not get state definitions for prometheus metrics")
		} else if updatesError == nil {
			for _, stateDef := range stateDefs {
				count := stateCounters[stateDef.Name]
				if err := s.prometheusService.SetGauge(constant.MetricUpdatesByState, []string{stateDef.Name}, float64(count)); err != nil {
					log.Ctx(ctx).Error().Err(err).Msgf("Could not refresh updates by state prometheus metric for state '%s'", stateDef.Name)
				}
			}
		}

		var webhooksTotal int64
		var webhooksError error
		if webhooksTotal, webhooksError = s.webhookService.Count(ctx); webhooksError != nil {
			log.Ctx(ctx).Error().Err(webhooksError).Msg("Could not fetch webhooks count for prometheus metric")
		} else if webhooksError = s.prometheusService.SetGaugeNoLabels(constant.MetricWebhooks, float64(webhooksTotal)); webhooksError != nil {
			log.Ctx(ctx).Error().Err(webhooksError).Msg("Could not refresh webhooks prometheus metric")
		}

		var eventsTotal int64
		var eventsError error
		if eventsTotal, eventsError = s.eventService.Count(ctx); eventsError != nil {
			log.Ctx(ctx).Error().Err(eventsError).Msg("Could not fetch events count for prometheus metric")
		} else if eventsError = s.prometheusService.SetGaugeNoLabels(constant.MetricEvents, float64(eventsTotal)); eventsError != nil {
			log.Ctx(ctx).Error().Err(eventsError).Msg("Could not refresh events prometheus metric")
		}

		var actionsTotal int64
		var actionsError error
		if actionsTotal, actionsError = s.actionService.Count(ctx); actionsError != nil {
			log.Ctx(ctx).Error().Err(actionsError).Msg("Could not fetch actions count for prometheus metric")
		} else if actionsError = s.prometheusService.SetGaugeNoLabels(constant.MetricActions, float64(actionsTotal)); actionsError != nil {
			log.Ctx(ctx).Error().Err(actionsError).Msg("Could not refresh actions prometheus metric")
		}
	}

	_, err := s.taskService.Enqueue(gocron.DurationJob(s.prometheusConfig.RefreshInterval), gocron.NewTask(runnable), jobNamePrometheusRefresh)
	return err
}
