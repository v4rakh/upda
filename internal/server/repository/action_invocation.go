package repository

import (
	"context"
	"errors"
	"time"

	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"gorm.io/gorm"
)

type ActionInvocationRepository interface {
	Paginate(ctx context.Context, page int, pageSize int, orderBy string, order string) ([]*model.ActionInvocation, error)
	Count(ctx context.Context) (int64, error)
	Find(ctx context.Context, id string) (*model.ActionInvocation, error)
	FindAllByState(ctx context.Context, limit int, maxRetries int, state ...string) ([]*model.ActionInvocation, error)
	Create(ctx context.Context, eventId string, actionId string, state string) (*model.ActionInvocation, error)
	Claim(ctx context.Context, id string, state string, from ...string) (bool, error)
	RequeueRunning(ctx context.Context, before time.Time, maxRetries int) (int64, error)
	UpdateState(ctx context.Context, id string, state string) (*model.ActionInvocation, error)
	UpdateMessage(ctx context.Context, id string, message *string) (*model.ActionInvocation, error)
	UpdateFailure(ctx context.Context, id string, state string, retryCount int, message string) error
	Delete(ctx context.Context, id string) (int64, error)
	DeleteByUpdatedAtBeforeAndStates(ctx context.Context, time time.Time, retryCount int, state ...string) (int64, error)
}

type ActionInvocationDbRepo struct {
	db *gorm.DB
}

func NewActionInvocationDbRepo(db *gorm.DB) *ActionInvocationDbRepo {
	return &ActionInvocationDbRepo{
		db: db,
	}
}

func (r *ActionInvocationDbRepo) Find(ctx context.Context, id string) (*model.ActionInvocation, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e model.ActionInvocation
	var res *gorm.DB
	if res = r.db.WithContext(ctx).Find(&e, "id = ?", id); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return &e, nil
}

func (r *ActionInvocationDbRepo) Create(ctx context.Context, eventId string, actionId string, state string) (*model.ActionInvocation, error) {
	if eventId == "" || actionId == "" || state == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	e := &model.ActionInvocation{
		EventID:  eventId,
		ActionID: actionId,
		State:    state,
	}

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Create(&e); res.Error != nil {
		// the event and action pair is unique, so a conflict means this invocation is already enqueued
		if errors.Is(res.Error, gorm.ErrDuplicatedKey) {
			return nil, service_error.ErrResourceConflict
		}
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrDatabaseRowsExpected
	}

	return e, nil
}

// Claim moves an invocation to state only while it is in one of from, so two processes never both claim it
func (r *ActionInvocationDbRepo) Claim(ctx context.Context, id string, state string, from ...string) (bool, error) {
	if id == "" || state == "" || len(from) == 0 {
		return false, service_error.ErrValidationNotBlank
	}

	res := r.db.WithContext(ctx).Model(&model.ActionInvocation{}).Where("id = ? AND state IN ?", id, from).Update("state", state)
	if res.Error != nil {
		return false, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return res.RowsAffected == 1, nil
}

func (r *ActionInvocationDbRepo) UpdateState(ctx context.Context, id string, state string) (*model.ActionInvocation, error) {
	if id == "" || state == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.ActionInvocation

	if e, err = r.Find(ctx, id); err != nil {
		return nil, err
	}

	e.State = state

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Model(e).Select("state").Updates(e); res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return e, nil
}

func (r *ActionInvocationDbRepo) UpdateMessage(ctx context.Context, id string, message *string) (*model.ActionInvocation, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.ActionInvocation

	if e, err = r.Find(ctx, id); err != nil {
		return nil, err
	}

	e.Message = message

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Model(e).Select("message").Updates(e); res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return e, nil
}

func (r *ActionInvocationDbRepo) Delete(ctx context.Context, id string) (int64, error) {
	if id == "" {
		return 0, service_error.ErrValidationNotBlank
	}

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Delete(&model.ActionInvocation{}, "id = ?", id); res.Error != nil {
		return 0, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return res.RowsAffected, nil
}

func (r *ActionInvocationDbRepo) Paginate(ctx context.Context, page int, pageSize int, orderBy string, order string) ([]*model.ActionInvocation, error) {
	if page == 0 {
		return nil, service_error.ErrValidationPageGreaterZero
	}
	if pageSize <= 0 {
		return nil, service_error.ErrValidationPageSizeGreaterZero
	}

	offset := (page - 1) * pageSize

	var e []*model.ActionInvocation
	var res *gorm.DB

	if orderBy != "" && order != "" {
		res = r.db.WithContext(ctx).Order(orderBy + " " + order).Offset(offset).Limit(pageSize).Find(&e)
	} else {
		res = r.db.WithContext(ctx).Order("created_at desc").Offset(offset).Limit(pageSize).Find(&e)
	}

	if res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return e, nil
}

func (r *ActionInvocationDbRepo) Count(ctx context.Context) (int64, error) {
	var c int64
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Model(&model.ActionInvocation{}).Count(&c); res.Error != nil {
		return 0, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return c, nil
}

func (r *ActionInvocationDbRepo) FindAllByState(ctx context.Context, limit int, maxRetries int, state ...string) ([]*model.ActionInvocation, error) {
	if limit <= 0 {
		return nil, service_error.ErrValidationLimitGreaterZero
	}

	var e []*model.ActionInvocation

	if res := r.db.WithContext(ctx).Model(&model.ActionInvocation{}).Scopes(allGetActionInvocationCriterion(state, maxRetries)).Order("created_at asc").Limit(limit).Find(&e); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return e, nil
}

func (r *ActionInvocationDbRepo) DeleteByUpdatedAtBeforeAndStates(ctx context.Context, time time.Time, maxRetries int, state ...string) (int64, error) {
	if len(state) == 0 {
		return 0, service_error.ErrValidationNotEmpty
	}

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Where("retry_count >= ?", maxRetries).Where("state IN ?", state).Where("updated_at < ?", time).Delete(&model.ActionInvocation{}); res.Error != nil {
		return 0, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return res.RowsAffected, nil
}

func criterionActonInvocationMaxRetries(maxRetries int) func(db *gorm.DB) *gorm.DB {
	if maxRetries > 0 {
		return func(db *gorm.DB) *gorm.DB {
			return db.Where("retry_count < ? ", maxRetries)
		}
	}

	return func(db *gorm.DB) *gorm.DB {
		return db
	}
}

func criterionActionInvocationState(states []string) func(db *gorm.DB) *gorm.DB {
	if len(states) > 0 {
		return func(db *gorm.DB) *gorm.DB {
			return db.Where("state IN (?)", states)
		}
	}
	return func(db *gorm.DB) *gorm.DB {
		return db
	}
}

func allGetActionInvocationCriterion(states []string, maxRetries int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Scopes(criterionActionInvocationState(states), criterionActonInvocationMaxRetries(maxRetries))
	}
}

// RequeueRunning moves invocations stuck in running since before back to retrying, or to error once they
// used up their retries, so a process that died mid-invocation does not lose them
func (r *ActionInvocationDbRepo) RequeueRunning(ctx context.Context, before time.Time, maxRetries int) (int64, error) {
	res := r.db.WithContext(ctx).Model(&model.ActionInvocation{}).
		Where("state = ? AND updated_at < ?", constant.ActionInvocationStateRunning.String(), before).
		Updates(map[string]any{
			"retry_count": gorm.Expr("retry_count + 1"),
			"state": gorm.Expr("CASE WHEN retry_count + 1 >= ? THEN ? ELSE ? END", maxRetries,
				constant.ActionInvocationStateError.String(), constant.ActionInvocationStateRetrying.String()),
			"message": "interrupted while running",
		})
	if res.Error != nil {
		return 0, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return res.RowsAffected, nil
}

// UpdateFailure writes the outcome of a failed attempt in one statement, so no other process can claim the
// invocation while its retry count is still the old one
func (r *ActionInvocationDbRepo) UpdateFailure(ctx context.Context, id string, state string, retryCount int, message string) error {
	if id == "" || state == "" {
		return service_error.ErrValidationNotBlank
	}

	res := r.db.WithContext(ctx).Model(&model.ActionInvocation{}).Where("id = ?", id).Updates(map[string]any{
		"state":       state,
		"retry_count": retryCount,
		"message":     message,
	})
	if res.Error != nil {
		return service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return service_error.ErrResourceNotFound
	}

	return nil
}
