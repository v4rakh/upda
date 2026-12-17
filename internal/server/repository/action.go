package repository

import (
	"context"
	"encoding/json"

	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"gorm.io/gorm"
)

type ActionRepository interface {
	Paginate(ctx context.Context, page int, pageSize int, orderBy string, order string) ([]*model.Action, error)
	Count(ctx context.Context) (int64, error)
	Find(ctx context.Context, id string) (*model.Action, error)
	FindByEnabled(ctx context.Context, enabled bool) ([]*model.Action, error)
	FindAll(ctx context.Context) ([]*model.Action, error)
	Create(ctx context.Context, label string, t string, matchEvent *string, matchHost *string, matchApplication *string, matchProvider *string, payload interface{}, enabled bool) (*model.Action, error)
	UpdateLabel(ctx context.Context, id string, label string) (*model.Action, error)
	UpdateMatchEvent(ctx context.Context, id string, matchEvent *string) (*model.Action, error)
	UpdateMatchApplication(ctx context.Context, id string, matchApplication *string) (*model.Action, error)
	UpdateMatchProvider(ctx context.Context, id string, matchProvider *string) (*model.Action, error)
	UpdateMatchHost(ctx context.Context, id string, matchHost *string) (*model.Action, error)
	UpdateTypeAndPayload(ctx context.Context, id string, t string, payload interface{}) (*model.Action, error)
	UpdateEnabled(ctx context.Context, id string, enabled bool) (*model.Action, error)
	Delete(ctx context.Context, id string) (int64, error)
}

type ActionDbRepo struct {
	db *gorm.DB
}

func NewActionDbRepo(db *gorm.DB) *ActionDbRepo {
	return &ActionDbRepo{
		db: db,
	}
}

func (r *ActionDbRepo) Find(ctx context.Context, id string) (*model.Action, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e model.Action
	var res *gorm.DB
	if res = r.db.WithContext(ctx).Find(&e, "id = ?", id); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return &e, nil
}

func (r *ActionDbRepo) FindByEnabled(ctx context.Context, enabled bool) ([]*model.Action, error) {
	var e []*model.Action

	res := r.db.WithContext(ctx).Find(&e, "enabled = ?", enabled)

	if res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return e, nil
}

func (r *ActionDbRepo) Create(ctx context.Context, label string, t string, matchEvent *string, matchHost *string, matchApplication *string, matchProvider *string, payload interface{}, enabled bool) (*model.Action, error) {
	if label == "" || t == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	e := &model.Action{
		Label:            label,
		Type:             t,
		MatchEvent:       matchEvent,
		MatchHost:        matchHost,
		MatchApplication: matchApplication,
		MatchProvider:    matchProvider,
		Enabled:          enabled,
	}

	if payload != nil {
		bytes, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		e.Payload = bytes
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

func (r *ActionDbRepo) UpdateLabel(ctx context.Context, id string, label string) (*model.Action, error) {
	if id == "" || label == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.Action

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

func (r *ActionDbRepo) UpdateMatchEvent(ctx context.Context, id string, matchEvent *string) (*model.Action, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.Action

	if e, err = r.Find(ctx, id); err != nil {
		return nil, err
	}

	e.MatchEvent = matchEvent

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Model(e).Select("match_event").Updates(e); res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return e, nil
}

func (r *ActionDbRepo) UpdateMatchApplication(ctx context.Context, id string, matchApplication *string) (*model.Action, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.Action

	if e, err = r.Find(ctx, id); err != nil {
		return nil, err
	}

	e.MatchApplication = matchApplication

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Model(e).Select("match_application").Updates(e); res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return e, nil
}

func (r *ActionDbRepo) UpdateMatchProvider(ctx context.Context, id string, matchProvider *string) (*model.Action, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.Action

	if e, err = r.Find(ctx, id); err != nil {
		return nil, err
	}

	e.MatchProvider = matchProvider

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Model(e).Select("match_provider").Updates(e); res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return e, nil
}

func (r *ActionDbRepo) UpdateMatchHost(ctx context.Context, id string, matchHost *string) (*model.Action, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.Action

	if e, err = r.Find(ctx, id); err != nil {
		return nil, err
	}

	e.MatchHost = matchHost

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Model(e).Select("match_host").Updates(e); res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return e, nil
}

func (r *ActionDbRepo) UpdateTypeAndPayload(ctx context.Context, id string, t string, payload interface{}) (*model.Action, error) {
	if id == "" || t == "" {
		return nil, service_error.ErrValidationNotBlank
	}
	if payload == nil {
		return nil, service_error.ErrValidationNotEmpty
	}

	var err error
	var e *model.Action

	if e, err = r.Find(ctx, id); err != nil {
		return nil, err
	}

	e.Type = t

	var b []byte
	if b, err = json.Marshal(payload); err != nil {
		return nil, err
	}
	e.Payload = b

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Model(e).Select("type", "payload").Updates(e); res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return e, nil
}

func (r *ActionDbRepo) UpdateEnabled(ctx context.Context, id string, enabled bool) (*model.Action, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.Action

	if e, err = r.Find(ctx, id); err != nil {
		return nil, err
	}

	e.Enabled = enabled

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Model(e).Select("enabled").Updates(e); res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return e, nil
}

func (r *ActionDbRepo) Delete(ctx context.Context, id string) (int64, error) {
	if id == "" {
		return 0, service_error.ErrValidationNotBlank
	}

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Delete(&model.Action{}, "id = ?", id); res.Error != nil {
		return 0, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return res.RowsAffected, nil
}

func (r *ActionDbRepo) Paginate(ctx context.Context, page int, pageSize int, orderBy string, order string) ([]*model.Action, error) {
	if page == 0 {
		return nil, service_error.ErrValidationPageGreaterZero
	}
	if pageSize <= 0 {
		return nil, service_error.ErrValidationPageSizeGreaterZero
	}

	offset := (page - 1) * pageSize

	var e []*model.Action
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

func (r *ActionDbRepo) Count(ctx context.Context) (int64, error) {
	var c int64
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Model(&model.Action{}).Count(&c); res.Error != nil {
		return 0, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return c, nil
}

func (r *ActionDbRepo) FindAll(ctx context.Context) ([]*model.Action, error) {
	var e []*model.Action

	if res := r.db.WithContext(ctx).Model(&model.Action{}).Order("updated_at desc").Find(&e); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return e, nil
}
