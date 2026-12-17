package repository

import (
	"context"

	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"gorm.io/gorm"
)

type WebhookRepository interface {
	Paginate(ctx context.Context, page int, pageSize int, orderBy string, order string) ([]*model.Webhook, error)
	Count(ctx context.Context) (int64, error)
	Find(ctx context.Context, id string) (*model.Webhook, error)
	Create(ctx context.Context, label string, t string, token string, ignoreHost bool, ignoreHostReplacement string) (*model.Webhook, error)
	UpdateLabel(ctx context.Context, id string, label string) (*model.Webhook, error)
	UpdateIgnoreHost(ctx context.Context, id string, ignoreHost bool) (*model.Webhook, error)
	UpdateIgnoreHostReplacement(ctx context.Context, id string, ignoreHostReplacement string) (*model.Webhook, error)
	Delete(ctx context.Context, id string) (int64, error)
}

type WebhookDbRepo struct {
	db *gorm.DB
}

func NewWebhookDbRepo(db *gorm.DB) *WebhookDbRepo {
	return &WebhookDbRepo{
		db: db,
	}
}

func (r *WebhookDbRepo) Find(ctx context.Context, id string) (*model.Webhook, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e model.Webhook
	var res *gorm.DB
	if res = r.db.WithContext(ctx).Find(&e, "id = ?", id); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return &e, nil
}

func (r *WebhookDbRepo) Create(ctx context.Context, label string, t string, token string, ignoreHost bool, ignoreHostReplacement string) (*model.Webhook, error) {
	if label == "" || t == "" || token == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	e := &model.Webhook{
		Label:                 label,
		Type:                  t,
		Token:                 token,
		IgnoreHost:            ignoreHost,
		IgnoreHostReplacement: ignoreHostReplacement,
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

func (r *WebhookDbRepo) UpdateLabel(ctx context.Context, id string, label string) (*model.Webhook, error) {
	if id == "" || label == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.Webhook

	if e, err = r.Find(ctx, id); err != nil {
		return nil, err
	}

	e.Label = label

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Model(e).Select("label").Updates(e); res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return e, nil
}

func (r *WebhookDbRepo) UpdateIgnoreHost(ctx context.Context, id string, ignoreHost bool) (*model.Webhook, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.Webhook

	if e, err = r.Find(ctx, id); err != nil {
		return nil, err
	}

	e.IgnoreHost = ignoreHost

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Model(e).Select("ignore_host").Updates(e); res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return e, nil
}

func (r *WebhookDbRepo) UpdateIgnoreHostReplacement(ctx context.Context, id string, ignoreHostReplacement string) (*model.Webhook, error) {
	if id == "" || ignoreHostReplacement == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.Webhook

	if e, err = r.Find(ctx, id); err != nil {
		return nil, err
	}

	e.IgnoreHostReplacement = ignoreHostReplacement

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Model(e).Select("ignore_host_replacement").Updates(e); res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return e, nil
}

func (r *WebhookDbRepo) Delete(ctx context.Context, id string) (int64, error) {
	if id == "" {
		return 0, service_error.ErrValidationNotBlank
	}

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Delete(&model.Webhook{}, "id = ?", id); res.Error != nil {
		return 0, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return res.RowsAffected, nil
}

func (r *WebhookDbRepo) Paginate(ctx context.Context, page int, pageSize int, orderBy string, order string) ([]*model.Webhook, error) {
	if page == 0 {
		return nil, service_error.ErrValidationPageGreaterZero
	}
	if pageSize <= 0 {
		return nil, service_error.ErrValidationPageSizeGreaterZero
	}

	offset := (page - 1) * pageSize

	var e []*model.Webhook
	var res *gorm.DB

	if orderBy != "" && order != "" {
		res = r.db.WithContext(ctx).Order(orderBy + " " + order).Offset(offset).Limit(pageSize).Find(&e)
	} else {
		res = r.db.WithContext(ctx).Order("label asc").Offset(offset).Limit(pageSize).Find(&e)
	}

	if res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return e, nil
}

func (r *WebhookDbRepo) Count(ctx context.Context) (int64, error) {
	var c int64
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Model(&model.Webhook{}).Count(&c); res.Error != nil {
		return 0, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return c, nil
}
