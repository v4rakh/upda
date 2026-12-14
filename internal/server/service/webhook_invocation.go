package service

import (
	"crypto/subtle"
	"errors"
	"strings"

	"git.myservermanager.com/varakh/upda/api"
	"git.myservermanager.com/varakh/upda/internal/server/config"
	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
)

type WebhookInvocationService struct {
	updateService  *UpdateService
	webhookService *WebhookService
	webhookConfig  *config.Webhook
}

func NewWebhookInvocationService(w *WebhookService, u *UpdateService, c *config.Webhook) *WebhookInvocationService {
	return &WebhookInvocationService{
		updateService:  u,
		webhookService: w,
		webhookConfig:  c,
	}
}

func (s *WebhookInvocationService) ExecuteGeneric(id string, token string, req api.WebhookGenericRequest) error {
	e, err := s.authorize(id, token)
	if err != nil {
		return err
	}

	host := req.Host
	if e.IgnoreHost {
		host = e.IgnoreHostReplacement
	}

	var provider string
	if req.Provider == "" {
		provider = e.Label
	} else {
		provider = req.Provider
	}

	if _, err = s.updateService.Upsert(req.Application, provider, host, req.Version, req); err != nil {
		return err
	}

	return nil
}

func (s *WebhookInvocationService) ExecuteDiun(id string, token string, req api.WebhookDiunRequest) error {
	e, err := s.authorize(id, token)
	if err != nil {
		return err
	}

	host := req.Hostname
	if e.IgnoreHost {
		host = e.IgnoreHostReplacement
	}

	app, version := splitImage(req.Image)
	if version == "" {
		version = req.Digest
	}
	provider := e.Label

	if _, err = s.updateService.Upsert(app, provider, host, version, req); err != nil {
		return err
	}

	return nil
}

// splitImage splits an image reference into name and tag. A colon before the last slash belongs to a
// registry port, so "localhost:5000/app" has no tag.
func splitImage(image string) (string, string) {
	i := strings.LastIndex(image, ":")
	if i <= strings.LastIndex(image, "/") {
		return image, ""
	}

	return image[:i], image[i+1:]
}

// authorize answers an unknown webhook and a wrong token alike, so a caller cannot probe which ids exist
func (s *WebhookInvocationService) authorize(id string, token string) (*model.Webhook, error) {
	if id == "" || token == "" {
		return nil, service_error.ErrValidationNotBlank
	}

	e, err := s.webhookService.Get(id)
	if errors.Is(err, service_error.ErrResourceNotFound) {
		return nil, service_error.ErrResourceAccessDenied
	}
	if err != nil {
		return nil, err
	}

	if subtle.ConstantTimeCompare([]byte(e.Token), []byte(token)) != 1 {
		return nil, service_error.ErrResourceAccessDenied
	}

	return e, nil
}
