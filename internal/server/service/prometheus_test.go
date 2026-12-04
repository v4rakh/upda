package service

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.myservermanager.com/varakh/upda/internal/server/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestHostHeaderDoesNotCreateMetrics(t *testing.T) {
	e := gin.New()
	s := NewPrometheusService(e, &config.Prometheus{Enabled: true, BasePath: "/", Path: "/metrics"})
	e.Use(s.GetProm().Instrument())
	e.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })

	for i := range 10 {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		req.Host = fmt.Sprintf("host%d", i)
		e.ServeHTTP(httptest.NewRecorder(), req)
	}

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, 1, strings.Count(rec.Body.String(), "\nrequests_total{"))
}
