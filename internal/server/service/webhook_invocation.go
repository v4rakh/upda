package service

import (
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
	if id == "" || token == "" {
		return service_error.ErrValidationNotBlank
	}

	var e *model.Webhook
	var err error

	if e, err = s.webhookService.Get(id); err != nil {
		return service_error.ErrResourceNotFound
	}

	if e.Token != token {
		return service_error.ErrResourceAccessDenied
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
	if id == "" || token == "" {
		return service_error.ErrValidationNotBlank
	}

	var e *model.Webhook
	var err error

	if e, err = s.webhookService.Get(id); err != nil {
		return service_error.ErrResourceNotFound
	}

	if e.Token != token {
		return service_error.ErrResourceAccessDenied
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
