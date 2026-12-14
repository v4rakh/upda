package service

import (
	"testing"

	"git.myservermanager.com/varakh/upda/internal/server/model"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// jc21/nginx-proxy-manager:2 guards the old parser, which removed every copy of the tag and returned
// "jc1/nginx-proxy-manager"
func TestSplitImage(t *testing.T) {
	tests := []struct {
		image, app, version string
	}{
		{"nginx:1.27", "nginx", "1.27"},
		{"jc21/nginx-proxy-manager:2", "jc21/nginx-proxy-manager", "2"},
		{"localhost:5000/app:1.0", "localhost:5000/app", "1.0"},
		{"localhost:5000/app", "localhost:5000/app", ""},
		{"nginx", "nginx", ""},
	}

	for _, tt := range tests {
		t.Run(tt.image, func(t *testing.T) {
			if app, version := splitImage(tt.image); app != tt.app || version != tt.version {
				t.Errorf("splitImage(%q) = %q, %q, want %q, %q", tt.image, app, version, tt.app, tt.version)
			}
		})
	}
}

type fakeWebhookRepo struct {
	repository.WebhookRepository
	webhook *model.Webhook
}

func (r *fakeWebhookRepo) Find(id string) (*model.Webhook, error) {
	if r.webhook.ID.String() != id {
		return nil, service_error.ErrResourceNotFound
	}
	return r.webhook, nil
}

// an unknown id answered 404 and a wrong token 403, which told callers which webhook ids exist
func TestAuthorizeAnswersUnknownWebhookLikeWrongToken(t *testing.T) {
	webhook := &model.Webhook{ID: uuid.New(), Token: "right"}
	s := NewWebhookInvocationService(NewWebhookService(&fakeWebhookRepo{webhook: webhook}, nil), nil, nil)

	_, err := s.authorize(uuid.NewString(), "right")
	require.ErrorIs(t, err, service_error.ErrResourceAccessDenied)

	_, err = s.authorize(webhook.ID.String(), "wrong")
	require.ErrorIs(t, err, service_error.ErrResourceAccessDenied)

	got, err := s.authorize(webhook.ID.String(), "right")
	require.NoError(t, err)
	require.Equal(t, webhook, got)
}
