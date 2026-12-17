//nolint:dupl
package repository

import (
	"context"

	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"gorm.io/gorm"
)

type SecretRepository interface {
	FindAll(ctx context.Context) ([]*model.Secret, error)
	FindById(ctx context.Context, id string) (*model.Secret, error)
	FindByKey(ctx context.Context, key string) (*model.Secret, error)
	Create(ctx context.Context, key string, value string) (*model.Secret, error)
	Update(ctx context.Context, id string, value string) (*model.Secret, error)
	Delete(ctx context.Context, id string) (int64, error)
}

type SecretDbRepo struct {
	db *gorm.DB
}

func NewSecretDbRepo(db *gorm.DB) *SecretDbRepo {
	return &SecretDbRepo{
		db: db,
	}
}

func (r *SecretDbRepo) FindAll(ctx context.Context) ([]*model.Secret, error) {
	var e []*model.Secret
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Order("key asc").Find(&e); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return e, nil
}

func (r *SecretDbRepo) FindById(ctx context.Context, id string) (*model.Secret, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e model.Secret
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Find(&e, "id = ?", id); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return &e, nil
}

func (r *SecretDbRepo) FindByKey(ctx context.Context, key string) (*model.Secret, error) {
	if key == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e model.Secret
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Find(&e, "key = ?", key); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return &e, nil
}

func (r *SecretDbRepo) Create(ctx context.Context, key string, value string) (*model.Secret, error) {
	if key == "" || value == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e = &model.Secret{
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

func (r *SecretDbRepo) Update(ctx context.Context, id string, value string) (*model.Secret, error) {
	if id == "" || value == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.Secret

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

func (r *SecretDbRepo) Delete(ctx context.Context, id string) (int64, error) {
	if id == "" {
		return 0, service_error.ErrValidationNotBlank
	}

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Delete(&model.Secret{}, "id = ?", id); res.Error != nil {
		return 0, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	return res.RowsAffected, nil
}
