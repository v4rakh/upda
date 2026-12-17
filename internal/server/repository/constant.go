//nolint:dupl
package repository

import (
	"context"

	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"gorm.io/gorm"
)

type ConstantRepository interface {
	FindAll(ctx context.Context) ([]*model.Constant, error)
	FindById(ctx context.Context, id string) (*model.Constant, error)
	FindByKey(ctx context.Context, key string) (*model.Constant, error)
	Create(ctx context.Context, key string, value string) (*model.Constant, error)
	Update(ctx context.Context, id string, value string) (*model.Constant, error)
	Delete(ctx context.Context, id string) (int64, error)
}

type ConstantDbRepo struct {
	db *gorm.DB
}

func NewConstantDbRepo(db *gorm.DB) *ConstantDbRepo {
	return &ConstantDbRepo{
		db: db,
	}
}

func (r *ConstantDbRepo) FindAll(ctx context.Context) ([]*model.Constant, error) {
	var e []*model.Constant
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Order("key asc").Find(&e); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return e, nil
}

func (r *ConstantDbRepo) FindById(ctx context.Context, id string) (*model.Constant, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e model.Constant
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Find(&e, "id = ?", id); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return &e, nil
}

func (r *ConstantDbRepo) FindByKey(ctx context.Context, key string) (*model.Constant, error) {
	if key == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e model.Constant
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Find(&e, "key = ?", key); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return &e, nil
}

func (r *ConstantDbRepo) Create(ctx context.Context, key string, value string) (*model.Constant, error) {
	if key == "" || value == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e = &model.Constant{
		Key:   key,
		Value: value,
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

func (r *ConstantDbRepo) Update(ctx context.Context, id string, value string) (*model.Constant, error) {
	if id == "" || value == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.Constant

	if e, err = r.FindById(ctx, id); err != nil {
		return nil, err
	}

	e.Value = value

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Model(e).Select("value").Updates(e); res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return e, nil
}

func (r *ConstantDbRepo) Delete(ctx context.Context, id string) (int64, error) {
	if id == "" {
		return 0, service_error.ErrValidationNotBlank
	}

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Delete(&model.Constant{}, "id = ?", id); res.Error != nil {
		return 0, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	return res.RowsAffected, nil
}
