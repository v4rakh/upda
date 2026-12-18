package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"time"

	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/rs/zerolog/log"
)

const apiKeyPrefix = "upda_"

var errApiKeyExpired = service_error.NewServiceError(service_error.ErrCodeIllegalArgument, errors.New("expiry has to be in the future"))

type ApiKeyService struct {
	repo repository.ApiKeyRepository
}

func NewApiKeyService(r repository.ApiKeyRepository) *ApiKeyService {
	return &ApiKeyService{repo: r}
}

// GetAll lists the keys of ownerId, or every key if all is set
func (s *ApiKeyService) GetAll(ctx context.Context, ownerId string, all bool) ([]*model.ApiKey, error) {
	if all {
		return s.repo.FindAll(ctx)
	}
	return s.repo.FindAllByOwnerId(ctx, ownerId)
}

// Create returns the key itself only here, the database keeps its hash
func (s *ApiKeyService) Create(ctx context.Context, ownerId string, owner string, ownerRoles []constant.Role, label string, role constant.Role, expiresAt *time.Time) (*model.ApiKey, string, error) {
	if ownerId == "" || owner == "" || label == "" {
		return nil, "", service_error.ErrValidationNotBlank
	}
	if !role.IsValid() {
		return nil, "", service_error.ErrValidationNotEmpty
	}
	if !slices.Contains(ownerRoles, role) {
		return nil, "", service_error.ErrResourceAccessDenied
	}
	if expiresAt != nil && !expiresAt.After(time.Now()) {
		return nil, "", errApiKeyExpired
	}

	key := apiKeyPrefix + base64.RawURLEncoding.EncodeToString(randomBytes(32))

	e, err := s.repo.Create(ctx, label, hashApiKey(key), role.String(), ownerId, owner, expiresAt)
	if err != nil {
		return nil, "", err
	}

	log.Ctx(ctx).Info().Msgf("Created API key '%v' with role '%s'", e.ID, role)
	return e, key, nil
}

func (s *ApiKeyService) Delete(ctx context.Context, id string, ownerId string, isAdmin bool) error {
	if id == "" || ownerId == "" {
		return service_error.ErrValidationNotBlank
	}

	e, err := s.repo.FindById(ctx, id)
	if err != nil {
		return err
	}

	if e.OwnerID != ownerId && !isAdmin {
		return service_error.ErrResourceAccessDenied
	}

	if _, err = s.repo.Delete(ctx, e.ID.String()); err != nil {
		return err
	}

	log.Ctx(ctx).Info().Msgf("Deleted API key '%v'", id)
	return nil
}

// Authenticate answers service_error.ErrUnauthorized for a key which is unknown or expired
func (s *ApiKeyService) Authenticate(ctx context.Context, key string) (*model.ApiKey, error) {
	if !strings.HasPrefix(key, apiKeyPrefix) {
		return nil, service_error.ErrUnauthorized
	}

	e, err := s.repo.FindByKeyHash(ctx, hashApiKey(key))
	if errors.Is(err, service_error.ErrResourceNotFound) {
		return nil, service_error.ErrUnauthorized
	}
	if err != nil {
		return nil, err
	}

	if e.ExpiresAt != nil && !e.ExpiresAt.After(time.Now()) {
		return nil, service_error.ErrUnauthorized
	}

	return e, nil
}

// hashApiKey needs no salt or slow hash, a key carries 256 random bits
func hashApiKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	// crypto/rand.Read never fails, it crashes the program if the system cannot deliver randomness
	_, _ = rand.Read(b)
	return b
}
