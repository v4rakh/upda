package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"gorm.io/gorm"
)

type UpdateRepository interface {
	Paginate(ctx context.Context, page int, pageSize int, orderBy string, order string, searchTerm string, searchIn string, state ...string) ([]*model.Update, error)
	Count(ctx context.Context, searchTerm string, searchIn string, state ...string) (int64, error)
	FindAll(ctx context.Context) ([]*model.Update, error)
	Find(ctx context.Context, id string) (*model.Update, error)
	FindBy(ctx context.Context, application string, provider string, host string) (*model.Update, error)
	FindAllBy(ctx context.Context, application string, provider string, host string) ([]*model.Update, error)
	FindAllByReportedAtBefore(ctx context.Context, t time.Time) ([]*model.Update, error)
	Create(ctx context.Context, application string, provider string, host string, version string, state string, metadata interface{}) (*model.Update, error)
	Update(ctx context.Context, id string, version string, metadata interface{}) (*model.Update, error)
	UpdateState(ctx context.Context, id string, state string) (*model.Update, error)
	UpdateReportedAt(ctx context.Context, id string, reportedAt time.Time) error
	Delete(ctx context.Context, id string) (int64, error)
}

type UpdateDbRepo struct {
	db *gorm.DB
}

func NewUpdateDbRepo(db *gorm.DB) *UpdateDbRepo {
	return &UpdateDbRepo{
		db: db,
	}
}

func (r *UpdateDbRepo) FindAll(ctx context.Context) ([]*model.Update, error) {
	var e []*model.Update
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Find(&e); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return e, nil
}

func (r *UpdateDbRepo) Find(ctx context.Context, id string) (*model.Update, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e model.Update
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Find(&e, "id = ?", id); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return &e, nil
}

func (r *UpdateDbRepo) FindBy(ctx context.Context, application string, provider string, host string) (*model.Update, error) {
	if application == "" || provider == "" || host == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.Update
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Find(&e, &model.Update{Application: application, Provider: provider, Host: host}); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	if res.RowsAffected == 0 || e == nil {
		return nil, service_error.ErrResourceNotFound
	}

	return e, nil
}

// FindAllBy matches exactly and leaves blank attributes out, so all blank would match every update and is refused
func (r *UpdateDbRepo) FindAllBy(ctx context.Context, application string, provider string, host string) ([]*model.Update, error) {
	if application == "" && provider == "" && host == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e []*model.Update
	if res := r.db.WithContext(ctx).Where(&model.Update{Application: application, Provider: provider, Host: host}).Find(&e); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return e, nil
}

func (r *UpdateDbRepo) FindAllByReportedAtBefore(ctx context.Context, t time.Time) ([]*model.Update, error) {
	var e []*model.Update
	if res := r.db.WithContext(ctx).Where("reported_at < ?", t).Find(&e); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return e, nil
}

func (r *UpdateDbRepo) Create(ctx context.Context, application string, provider string, host string, version string, state string, metadata interface{}) (*model.Update, error) {
	if application == "" || provider == "" || host == "" || version == "" || state == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	e := &model.Update{
		Application: application,
		Provider:    provider,
		Host:        host,
		Version:     version,
		State:       state,
	}

	if metadata != nil {
		b, err := json.Marshal(metadata)
		if err != nil {
			return nil, err
		}
		e.Metadata = b
	}

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Create(&e); res.Error != nil {
		// the application, provider and host triple is unique, so a conflict means a concurrent writer won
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

func (r *UpdateDbRepo) UpdateState(ctx context.Context, id string, state string) (*model.Update, error) {
	if id == "" || state == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.Update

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

func (r *UpdateDbRepo) Update(ctx context.Context, id string, version string, metadata interface{}) (*model.Update, error) {
	if id == "" || version == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.Update

	if e, err = r.Find(ctx, id); err != nil {
		return nil, err
	}

	if metadata != nil {
		var b []byte
		if b, err = json.Marshal(metadata); err != nil {
			return nil, err
		}
		e.Metadata = b
	}

	e.Version = version
	e.ReportedAt = time.Now()

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Model(e).Select("version", "metadata", "reported_at").Updates(e); res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return e, nil
}

// UpdateReportedAt writes the column alone, without hooks, so updated_at keeps the time of the last actual change
func (r *UpdateDbRepo) UpdateReportedAt(ctx context.Context, id string, reportedAt time.Time) error {
	if id == "" {
		return service_error.ErrValidationNotBlank
	}

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Model(&model.Update{}).Where("id = ?", id).UpdateColumn("reported_at", reportedAt); res.Error != nil {
		return service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return service_error.ErrResourceNotFound
	}

	return nil
}

func (r *UpdateDbRepo) Delete(ctx context.Context, id string) (int64, error) {
	if id == "" {
		return 0, service_error.ErrValidationNotBlank
	}

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Delete(&model.Update{}, "id = ?", id); res.Error != nil {
		return 0, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	return res.RowsAffected, nil
}

func (r *UpdateDbRepo) Paginate(ctx context.Context, page int, pageSize int, orderBy string, order string, searchTerm string, searchIn string, state ...string) ([]*model.Update, error) {
	if page == 0 {
		return nil, service_error.ErrValidationPageGreaterZero
	}
	if pageSize <= 0 {
		return nil, service_error.ErrValidationPageSizeGreaterZero
	}

	offset := (page - 1) * pageSize

	var e []*model.Update

	if orderBy == "" {
		orderBy = "updated_at"
	}
	if order == "" {
		order = "desc"
	}

	if res := r.db.WithContext(ctx).Scopes(allGetUpdateCriterion(searchTerm, searchIn, state)).Order(orderBy + " " + order).Offset(offset).Limit(pageSize).Find(&e); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return e, nil
}

func (r *UpdateDbRepo) Count(ctx context.Context, searchTerm string, searchIn string, state ...string) (int64, error) {
	var c int64

	if res := r.db.WithContext(ctx).Model(&model.Update{}).Scopes(allGetUpdateCriterion(searchTerm, searchIn, state)).Count(&c); res.Error != nil {
		return 0, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return c, nil
}

func criterionUpdateSearch(searchTerm string, searchIn string) func(db *gorm.DB) *gorm.DB {
	if searchTerm == "" || searchIn == "" {
		return func(db *gorm.DB) *gorm.DB {
			return db
		}
	}
	switch searchIn {
	case "host":
		return func(db *gorm.DB) *gorm.DB {
			return db.Where("host LIKE ?", "%"+searchTerm+"%")
		}
	case "provider":
		return func(db *gorm.DB) *gorm.DB {
			return db.Where("provider LIKE ?", "%"+searchTerm+"%")
		}
	case "version":
		return func(db *gorm.DB) *gorm.DB {
			return db.Where("version LIKE ?", "%"+searchTerm+"%")
		}
	default:
		return func(db *gorm.DB) *gorm.DB {
			return db.Where("application LIKE ?", "%"+searchTerm+"%")
		}
	}
}

func criterionUpdateState(states []string) func(db *gorm.DB) *gorm.DB {
	if len(states) > 0 {
		return func(db *gorm.DB) *gorm.DB {
			return db.Where("state IN (?)", states)
		}
	}
	return func(db *gorm.DB) *gorm.DB {
		return db
	}
}

func allGetUpdateCriterion(searchTerm string, searchIn string, states []string) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Scopes(criterionUpdateSearch(searchTerm, searchIn), criterionUpdateState(states))
	}
}
