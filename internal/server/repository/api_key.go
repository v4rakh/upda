package repository

import (
	"context"
	"time"

	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"gorm.io/gorm"
)

type ApiKeyRepository interface {
	FindAll(ctx context.Context) ([]*model.ApiKey, error)
	FindAllByOwnerId(ctx context.Context, ownerId string) ([]*model.ApiKey, error)
	FindById(ctx context.Context, id string) (*model.ApiKey, error)
	FindByKeyHash(ctx context.Context, keyHash string) (*model.ApiKey, error)
	Create(ctx context.Context, label string, keyHash string, role string, ownerId string, owner string, expiresAt *time.Time) (*model.ApiKey, error)
	Delete(ctx context.Context, id string) (int64, error)
}

type ApiKeyDbRepo struct {
	db *gorm.DB
}

func NewApiKeyDbRepo(db *gorm.DB) *ApiKeyDbRepo {
	return &ApiKeyDbRepo{
		db: db,
	}
}

func (r *ApiKeyDbRepo) FindAll(ctx context.Context) ([]*model.ApiKey, error) {
	var e []*model.ApiKey

	if res := r.db.WithContext(ctx).Order("created_at desc").Find(&e); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return e, nil
}

func (r *ApiKeyDbRepo) FindAllByOwnerId(ctx context.Context, ownerId string) ([]*model.ApiKey, error) {
	if ownerId == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e []*model.ApiKey

	if res := r.db.WithContext(ctx).Order("created_at desc").Find(&e, "owner_id = ?", ownerId); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return e, nil
}

func (r *ApiKeyDbRepo) FindById(ctx context.Context, id string) (*model.ApiKey, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	return r.findOne(ctx, "id = ?", id)
}

func (r *ApiKeyDbRepo) FindByKeyHash(ctx context.Context, keyHash string) (*model.ApiKey, error) {
	if keyHash == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	return r.findOne(ctx, "key_hash = ?", keyHash)
}

func (r *ApiKeyDbRepo) findOne(ctx context.Context, query string, arg string) (*model.ApiKey, error) {
	var e model.ApiKey
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Find(&e, query, arg); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return &e, nil
}

func (r *ApiKeyDbRepo) Create(ctx context.Context, label string, keyHash string, role string, ownerId string, owner string, expiresAt *time.Time) (*model.ApiKey, error) {
	if label == "" || keyHash == "" || role == "" || ownerId == "" || owner == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	e := &model.ApiKey{
		Label:     label,
		KeyHash:   keyHash,
		Role:      role,
		OwnerID:   ownerId,
		Owner:     owner,
		ExpiresAt: expiresAt,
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

func (r *ApiKeyDbRepo) Delete(ctx context.Context, id string) (int64, error) {
	if id == "" {
		return 0, service_error.ErrValidationNotBlank
	}

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Delete(&model.ApiKey{}, "id = ?", id); res.Error != nil {
		return 0, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return res.RowsAffected, nil
}
