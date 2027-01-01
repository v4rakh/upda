package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"git.myservermanager.com/varakh/upda/internal/server/auth"
	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/handler"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// routeRoles lists every protected route under the least role it needs. A new route fails the test until it is
// listed here, so its role is a decision rather than whichever group it was added to
var routeRoles = map[constant.Role][]string{
	constant.RoleViewer: {
		"GET /updates", "GET /updates/:id",
		"GET /events", "GET /events/:id",
		"GET /filter-presets/:type",
		"GET /comments/:updateId",
		"GET /update-state-definitions", "GET /update-state-definitions/:id",
		"GET /update-state-transitions", "GET /update-state-transitions/from/:stateId",
		"GET /api-keys", "POST /api-keys", "DELETE /api-keys/:id",
	},
	constant.RoleOperator: {
		"PATCH /updates/:id/state", "DELETE /updates", "DELETE /updates/:id",
		"DELETE /events/:id",
		"POST /filter-presets", "DELETE /filter-presets/:id",
		"POST /comments/:updateId", "PATCH /comments/:id/content", "DELETE /comments/:id",
	},
	constant.RoleAdmin: {
		"GET /webhooks", "POST /webhooks", "GET /webhooks/:id", "PATCH /webhooks/:id/label",
		"PATCH /webhooks/:id/ignore-host", "PATCH /webhooks/:id/ignore-host-replacement", "DELETE /webhooks/:id",
		"GET /secrets", "GET /secrets/:id", "POST /secrets", "PATCH /secrets/:id/value", "DELETE /secrets/:id",
		"GET /constants", "GET /constants/:id", "POST /constants", "PATCH /constants/:id/value", "DELETE /constants/:id",
		"GET /actions", "POST /actions", "GET /actions/:id", "PATCH /actions/:id/label",
		"PATCH /actions/:id/match-event", "PATCH /actions/:id/match-host", "PATCH /actions/:id/match-application",
		"PATCH /actions/:id/match-provider", "PATCH /actions/:id/payload", "PATCH /actions/:id/enabled",
		"DELETE /actions/:id", "POST /actions/:id/test",
		"GET /action-invocations", "GET /action-invocations/:id", "DELETE /action-invocations/:id",
		"POST /update-state-definitions", "PUT /update-state-definitions/:id", "DELETE /update-state-definitions/:id",
		"PATCH /update-state-definitions/reorder",
		"POST /update-state-transitions", "DELETE /update-state-transitions/:id",
	},
}

// the session provider grants every role, so the end-to-end tests never meet a lower one
func TestProtectedRouteRoles(t *testing.T) {
	gin.SetMode(gin.TestMode)

	newRouter := func(roles []constant.Role) *gin.Engine {
		r := gin.New()
		// the handlers have no services, so a request the role lets through panics or fails validation, never 403
		r.Use(gin.RecoveryWithWriter(io.Discard), middlewareErrorTransformer(), func(c *gin.Context) {
			c.Set(auth.RouteContext, &auth.Profile{Subject: "s", Roles: roles})
		})
		registerProtectedRoutes(r.Group(""), protectedHandlers{apiKey: &handler.ApiKeyHandler{}})
		return r
	}

	var listed []string
	for _, routes := range routeRoles {
		listed = append(listed, routes...)
	}
	var registered []string
	for _, route := range newRouter(nil).Routes() {
		registered = append(registered, route.Method+" "+route.Path)
	}
	require.ElementsMatch(t, listed, registered, "registered routes differ from routeRoles")

	for _, role := range constant.RoleValues() {
		router := newRouter(auth.RolesUpTo(role))

		for required, routes := range routeRoles {
			allowed := slices.Contains(auth.RolesUpTo(role), required)

			for _, route := range routes {
				method, path, _ := strings.Cut(route, " ")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, httptest.NewRequest(method, strings.ReplaceAll(path, ":", ""), nil))

				if allowed {
					assert.NotEqualf(t, http.StatusForbidden, w.Code, "%s refused for %s", route, role)
				} else {
					assert.Equalf(t, http.StatusForbidden, w.Code, "%s allowed for %s", route, role)
				}
			}
		}
	}
}

func TestApiKeyRoutesNeedMcp(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	registerProtectedRoutes(r.Group(""), protectedHandlers{})

	for _, route := range r.Routes() {
		assert.NotContains(t, route.Path, "/api-keys")
	}
}
