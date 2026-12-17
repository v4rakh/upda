package repository

import (
	"context"

	"git.myservermanager.com/varakh/upda/internal/server/dto"
	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"gorm.io/gorm"
)

type UpdateStateDefinitionRepository interface {
	FindAll(ctx context.Context) ([]*model.UpdateStateDefinition, error)
	Find(ctx context.Context, id string) (*model.UpdateStateDefinition, error)
	FindByName(ctx context.Context, name string) (*model.UpdateStateDefinition, error)
	FindInitial(ctx context.Context) (*model.UpdateStateDefinition, error)
	ExistsByName(ctx context.Context, name string) (bool, error)
	MaxSortOrder(ctx context.Context) (int, error)
	Create(ctx context.Context, name string, label string, color string, icon string, description *string, isInitial bool, skipOnNewVersion bool, sortOrder int) (*model.UpdateStateDefinition, error)
	Update(ctx context.Context, id string, name string, label string, color string, icon string, description *string, isInitial bool, skipOnNewVersion bool, sortOrder int) (*model.UpdateStateDefinition, error)
	Reorder(ctx context.Context, items []dto.UpdateStateReorderItem) error
	Delete(ctx context.Context, id string) (int64, error)
}

type UpdateStateDefinitionDbRepo struct {
	db *gorm.DB
}

func NewUpdateStateDefinitionDbRepo(db *gorm.DB) *UpdateStateDefinitionDbRepo {
	return &UpdateStateDefinitionDbRepo{
		db: db,
	}
}

func (r *UpdateStateDefinitionDbRepo) FindAll(ctx context.Context) ([]*model.UpdateStateDefinition, error) {
	var e []*model.UpdateStateDefinition
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Order("sort_order asc, name asc").Find(&e); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return e, nil
}

func (r *UpdateStateDefinitionDbRepo) Find(ctx context.Context, id string) (*model.UpdateStateDefinition, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e model.UpdateStateDefinition
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Find(&e, "id = ?", id); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return &e, nil
}

func (r *UpdateStateDefinitionDbRepo) FindByName(ctx context.Context, name string) (*model.UpdateStateDefinition, error) {
	if name == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e model.UpdateStateDefinition
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Find(&e, "name = ?", name); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return &e, nil
}

func (r *UpdateStateDefinitionDbRepo) FindInitial(ctx context.Context) (*model.UpdateStateDefinition, error) {
	var e model.UpdateStateDefinition
	var res *gorm.DB

	if res = r.db.WithContext(ctx).Find(&e, "is_initial = ?", true); res.Error != nil {
		return nil, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, service_error.ErrResourceNotFound
	}

	return &e, nil
}

func (r *UpdateStateDefinitionDbRepo) ExistsByName(ctx context.Context, name string) (bool, error) {
	if name == "" {
		return false, service_error.ErrValidationNotBlank
	}

	var count int64
	if res := r.db.WithContext(ctx).Model(&model.UpdateStateDefinition{}).Where("name = ?", name).Count(&count); res.Error != nil {
		return false, service_error.NewServiceDatabaseError(ctx, res.Error)
	}

	return count > 0, nil
}

func (r *UpdateStateDefinitionDbRepo) Create(ctx context.Context, name string, label string, color string, icon string, description *string, isInitial bool, skipOnNewVersion bool, sortOrder int) (*model.UpdateStateDefinition, error) {
	if name == "" || label == "" || color == "" || icon == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	e := &model.UpdateStateDefinition{
		Name:             name,
		Label:            label,
		Color:            color,
		Icon:             icon,
		Description:      description,
		IsInitial:        isInitial,
		SkipOnNewVersion: skipOnNewVersion,
		SortOrder:        sortOrder,
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if isInitial {
			if err := clearInitial(tx); err != nil {
				return err
			}
		}

		res := tx.Create(&e)
		if res.Error != nil {
			return service_error.NewServiceDatabaseError(ctx, res.Error)
		}
		if res.RowsAffected == 0 {
			return service_error.ErrDatabaseRowsExpected
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return e, nil
}

func (r *UpdateStateDefinitionDbRepo) Update(ctx context.Context, id string, name string, label string, color string, icon string, description *string, isInitial bool, skipOnNewVersion bool, sortOrder int) (*model.UpdateStateDefinition, error) {
	if id == "" || name == "" || label == "" || color == "" || icon == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.UpdateStateDefinition

	if e, err = r.Find(ctx, id); err != nil {
		return nil, err
	}

	e.Name = name
	e.Label = label
	e.Color = color
	e.Icon = icon
	e.Description = description
	e.IsInitial = isInitial
	e.SkipOnNewVersion = skipOnNewVersion
	e.SortOrder = sortOrder

	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if isInitial {
			if err := clearInitial(tx); err != nil {
				return err
			}
		}

		res := tx.Model(e).Select("name", "label", "color", "icon", "description", "is_initial", "skip_on_new_version", "sort_order").Updates(e)
		if res.Error != nil {
			return service_error.NewServiceDatabaseError(ctx, res.Error)
		}
		if res.RowsAffected == 0 {
			return service_error.ErrResourceNotFound
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return e, nil
}

func (r *UpdateStateDefinitionDbRepo) Delete(ctx context.Context, id string) (int64, error) {
	if id == "" {
		return 0, service_error.ErrValidationNotBlank
	}

	var res *gorm.DB
	if res = r.db.WithContext(ctx).Delete(&model.UpdateStateDefinition{}, "id = ?", id); res.Error != nil {
		return 0, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	return res.RowsAffected, nil
}

// clearInitial unsets the initial flag of every state. It runs in the transaction that writes the new initial state,
// so a failed write never leaves new updates without an initial state
func clearInitial(tx *gorm.DB) error {
	if res := tx.Model(&model.UpdateStateDefinition{}).Where("is_initial = ?", true).Update("is_initial", false); res.Error != nil {
		return service_error.NewServiceDatabaseError(tx.Statement.Context, res.Error)
	}
	return nil
}

func (r *UpdateStateDefinitionDbRepo) MaxSortOrder(ctx context.Context) (int, error) {
	var maxSortOrder *int
	if res := r.db.WithContext(ctx).Model(&model.UpdateStateDefinition{}).Select("MAX(sort_order)").Scan(&maxSortOrder); res.Error != nil {
		return 0, service_error.NewServiceDatabaseError(ctx, res.Error)
	}
	if maxSortOrder == nil {
		return -1, nil
	}
	return *maxSortOrder, nil
}

func (r *UpdateStateDefinitionDbRepo) Reorder(ctx context.Context, items []dto.UpdateStateReorderItem) error {
	if len(items) == 0 {
		return nil
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			if res := tx.Model(&model.UpdateStateDefinition{}).Where("id = ?", item.ID).Update("sort_order", item.SortOrder); res.Error != nil {
				return service_error.NewServiceDatabaseError(ctx, res.Error)
			}
		}
		return nil
	})
}
