package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// a client that hangs up must not cancel the queries its request already started
func TestMiddlewareDetachCancel(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var handlerErr error
	r := gin.New()
	r.GET("/", middlewareDetachCancel(), func(c *gin.Context) {
		handlerErr = c.Request.Context().Err()
		c.Status(http.StatusNoContent)
	})

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil))

	if handlerErr != nil {
		t.Errorf("request context error = %v, want nil", handlerErr)
	}
}
