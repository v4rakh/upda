package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.myservermanager.com/varakh/upda/api"
	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"git.myservermanager.com/varakh/upda/internal/server/service"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type fakeWebhookRepo struct {
	repository.WebhookRepository
	webhook *model.Webhook
}

func (r *fakeWebhookRepo) Find(_ context.Context, id string) (*model.Webhook, error) {
	if r.webhook.ID.String() != id {
		return nil, service_error.ErrResourceNotFound
	}
	return r.webhook, nil
}

// the body used to be validated before the token, so an invalid body answered 400 for a known id and 403 otherwise
func TestWebhookInvocationChecksTokenBeforeBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	webhook := &model.Webhook{ID: uuid.New(), Token: "right", Type: constant.WebhookTypeGeneric.String()}
	ws := service.NewWebhookService(&fakeWebhookRepo{webhook: webhook}, nil)
	h := NewWebhookInvocationHandler(service.NewWebhookInvocationService(ws, nil, nil))

	r := gin.New()
	r.POST("/webhooks/:id", h.Execute)

	for _, id := range []string{webhook.ID.String(), uuid.NewString()} {
		req := httptest.NewRequest(http.MethodPost, "/webhooks/"+id, strings.NewReader("{}"))
		req.Header.Set(api.HeaderWebhookToken, "wrong")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Errorf("id %s with wrong token: status %d, want %d", id, rec.Code, http.StatusForbidden)
		}
	}
}
