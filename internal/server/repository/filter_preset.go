package repository

import (
	"context"

	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"gorm.io/gorm"
)

type FilterPresetRepository interface {
	FindByType(ctx context.Context, t string) ([]*model.FilterPreset, error)
	FindById(ctx context.Context, id string) (*model.FilterPreset, error)
	Create(ctx context.Context, t string, label string, parameters string, color *string) (*model.FilterPreset, error)
	Delete(ctx context.Context, id string) (int64, error)
}

type FilterPresetDbRepo struct {
	db *gorm.DB
}

func NewFilterPresetDbRepo(db *gorm.DB) *FilterPresetDbRepo {
	return &FilterPresetDbRepo{
		db: db,
	}
}

func (r *FilterPresetDbRepo) FindByType(ctx context.Context, t string) ([]*model.FilterPreset, error) {
	if t == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e []*model.FilterPreset
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Order("label asc").Find(&e, "type = ?", t); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return e, nil
}

func (r *FilterPresetDbRepo) FindById(ctx context.Context, id string) (*model.FilterPreset, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e model.FilterPreset
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Find(&e, "id = ?", id); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return &e, nil
}

func (r *FilterPresetDbRepo) Create(ctx context.Context, t string, label string, parameters string, color *string) (*model.FilterPreset, error) {
	if t == "" || label == "" || parameters == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e = &model.FilterPreset{
		Type:       t,
		Label:      label,
		Parameters: parameters,
		Color:      color,
	}

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Create(&e); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrDatabaseRowsExpected
	}

	return e, nil
}

func (r *FilterPresetDbRepo) Delete(ctx context.Context, id string) (int64, error) {
	if id == "" {
		return 0, service_error.ErrValidationNotBlank
	}

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Delete(&model.FilterPreset{}, "id = ?", id); res.Error != nil {
		return 0, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	return res.RowsAffected, nil
}
