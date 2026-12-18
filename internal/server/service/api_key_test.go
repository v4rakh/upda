package service

import (
	"testing"

	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/stretchr/testify/require"
)

// session users hold every role, so only this test sees a key asking for more than its owner holds
func TestCreateApiKeyRefusesRoleAboveOwner(t *testing.T) {
	_, _, err := NewApiKeyService(nil).Create(t.Context(), "u", "u", []constant.Role{constant.RoleViewer}, "l", constant.RoleAdmin, nil)

	require.ErrorIs(t, err, service_error.ErrResourceAccessDenied)
}
