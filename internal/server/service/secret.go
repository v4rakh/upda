//nolint:dupl
package service

import (
	"context"
	"errors"

	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/rs/zerolog/log"
)

type SecretService struct {
	repo repository.SecretRepository
}

func NewSecretService(r repository.SecretRepository) *SecretService {
	return &SecretService{
		repo: r,
	}
}

func (s *SecretService) Get(ctx context.Context, id string) (*model.Secret, error) {
	if id == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	return s.repo.FindById(ctx, id)
}

func (s *SecretService) GetValueByKey(ctx context.Context, key string) (string, error) {
	if key == "" {
		return "", service_error.ErrValidationNotBlank
	}

	var err error
	var e *model.Secret

	if e, err = s.repo.FindByKey(ctx, key); err != nil {
		return "", err
	}

	return e.Value, nil
}

func (s *SecretService) GetAll(ctx context.Context) ([]*model.Secret, error) {
	return s.repo.FindAll(ctx)
}

func (s *SecretService) Insert(ctx context.Context, key string, value string) (*model.Secret, error) {
	if key == "" || value == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.Secret
	var err error

	_, err = s.repo.FindByKey(ctx, key)

	if err != nil && !errors.Is(err, service_error.ErrResourceNotFound) {
		return nil, err
	} else if err != nil && errors.Is(err, service_error.ErrResourceNotFound) {
		if e, err = s.repo.Create(ctx, key, value); err != nil {
			return nil, err
		}
		log.Ctx(ctx).Info().Msgf("Created secret '%s'", e.Key)
	} else {
		return nil, service_error.ErrResourceConflict
	}

	return e, err
}

func (s *SecretService) UpdateValue(ctx context.Context, id string, value string) (*model.Secret, error) {
	if id == "" || value == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	var e *model.Secret
	var err error

	if _, err = s.Get(ctx, id); err != nil {
		return nil, err
	}

	if e, err = s.repo.Update(ctx, id, value); err != nil {
		return nil, err
	}

	log.Ctx(ctx).Info().Msgf("Modified secret '%v'", id)
	return e, nil
}

func (s *SecretService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return service_error.ErrValidationNotBlank
	}

	var err error
	if _, err = s.Get(ctx, id); err != nil {
		return err
	}

	if _, err = s.repo.Delete(ctx, id); err != nil {
		return err
	}

	log.Ctx(ctx).Info().Msgf("Deleted secret '%v'", id)
	return nil
}
