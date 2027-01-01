package service

import (
	"context"
	"time"

	"git.myservermanager.com/varakh/upda/internal/server/config"
	"github.com/go-co-op/gocron/v2"
	"github.com/rs/zerolog/log"
)

type UpdatesCleanTask struct {
	updateService *UpdateService
	taskService   *TaskService
	taskConfig    *config.Task
}

const (
	jobUpdatesCleanStale = "UPDATES_CLEAN"
)

func NewUpdatesCleanTask(u *UpdateService, t *TaskService, c *config.Task) *UpdatesCleanTask {
	return &UpdatesCleanTask{
		updateService: u,
		taskService:   t,
		taskConfig:    c,
	}
}

// Init initializes background tasks for the service, should be called directly after NewUpdatesCleanTask
func (s *UpdatesCleanTask) Init() error {
	return s.configureUpdatesCleanTask()
}

func (s *UpdatesCleanTask) configureUpdatesCleanTask() error {
	if !s.taskConfig.UpdateCleanStaleEnabled {
		return nil
	}

	runnable := func(ctx context.Context) {
		t := time.Now().Add(-s.taskConfig.UpdateCleanStaleMaxAge)

		c, err := s.updateService.CleanStale(ctx, t)
		if err != nil {
			log.Ctx(ctx).Error().Err(err).Msgf("Could not clean up updates not reported for %s (%s), cleaned up '%d'", s.taskConfig.UpdateCleanStaleMaxAge, t, c)
			return
		}

		if c > 0 {
			log.Ctx(ctx).Info().Msgf("Cleaned up '%d' updates not reported for %s", c, s.taskConfig.UpdateCleanStaleMaxAge)
		} else {
			log.Ctx(ctx).Debug().Msg("No stale updates found to clean up")
		}
	}

	_, err := s.taskService.Enqueue(gocron.DurationJob(s.taskConfig.UpdateCleanStaleInterval), gocron.NewTask(runnable), jobUpdatesCleanStale)
	return err
}
