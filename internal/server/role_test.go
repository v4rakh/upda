package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"git.myservermanager.com/varakh/upda/internal/server/auth"
	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"github.com/gin-gonic/gin"
)

func TestMiddlewareRequireRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name    string
		profile *auth.Profile
		want    int
	}{
		{"no profile", nil, http.StatusForbidden},
		{"no role", &auth.Profile{Subject: "s"}, http.StatusForbidden},
		{"lower role", &auth.Profile{Subject: "s", Roles: auth.RolesUpTo(constant.RoleViewer)}, http.StatusForbidden},
		{"exact role", &auth.Profile{Subject: "s", Roles: auth.RolesUpTo(constant.RoleOperator)}, http.StatusNoContent},
		{"higher role", &auth.Profile{Subject: "s", Roles: auth.RolesUpTo(constant.RoleAdmin)}, http.StatusNoContent},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			r.Use(middlewareErrorTransformer())
			r.Use(func(c *gin.Context) {
				if tt.profile != nil {
					c.Set(auth.RouteContext, tt.profile)
				}
			})
			r.GET("/", middlewareRequireRole(constant.RoleOperator), func(c *gin.Context) { c.Status(http.StatusNoContent) })

			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

			if w.Code != tt.want {
				t.Errorf("status = %d, want %d", w.Code, tt.want)
			}
		})
	}
}

func TestRolesUpTo(t *testing.T) {
	if got := auth.RolesUpTo(constant.RoleAdmin); len(got) != 3 {
		t.Errorf("admin roles = %v, want all three", got)
	}
	if got := auth.RolesUpTo(constant.Role("unknown")); len(got) != 0 {
		t.Errorf("unknown roles = %v, want none", got)
	}
}
