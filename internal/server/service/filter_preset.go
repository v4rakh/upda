package service

import (
	"context"

	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/rs/zerolog/log"
)

type FilterPresetService struct {
	repo repository.FilterPresetRepository
}

func NewFilterPresetService(r repository.FilterPresetRepository) *FilterPresetService {
	return &FilterPresetService{
		repo: r,
	}
}

func (s *FilterPresetService) GetByType(ctx context.Context, t constant.FilterPresetType) ([]*model.FilterPreset, error) {
	if t == "" {
		return nil, service_error.ErrValidationNotBlank
	}
	return s.repo.FindByType(ctx, t.String())
}

func (s *FilterPresetService) Create(ctx context.Context, t constant.FilterPresetType, label string, parameters string, color *string) (*model.FilterPreset, error) {
	if t == "" || label == "" || parameters == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.FilterPreset
	var err error

	if e, err = s.repo.Create(ctx, t.String(), label, parameters, color); err != nil {
		return nil, err
	}

	log.Ctx(ctx).Info().Msgf("Created filter preset '%s' ('%s')", e.Type, e.Label)

	return e, err
}

func (s *FilterPresetService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return service_error.ErrValidationNotBlank
	}

	var err error
	if _, err = s.repo.FindById(ctx, id); err != nil {
		return err
	}

	if _, err = s.repo.Delete(ctx, id); err != nil {
		return err
	}

	log.Ctx(ctx).Info().Msgf("Deleted filter preset '%v'", id)
	return nil
}
