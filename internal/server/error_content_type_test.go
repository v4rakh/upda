package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.myservermanager.com/varakh/upda/api"
	"git.myservermanager.com/varakh/upda/internal/server/handler"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// an error body went out as text/plain, so clients that go by the content type, such as the CLI, lost its message
func TestErrorAnswersAsJson(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middlewareAppName(), middlewareErrorTransformer())
	r.GET("/", func(c *gin.Context) {
		handler.AbortWithError(c, handler.ToHttpStatus(service_error.ErrResourceNotFound), service_error.ErrResourceNotFound)
	})

	// a real server and a header set before, as in production: net/http then keeps the headers as they were sent
	srv := httptest.NewServer(r)
	defer srv.Close()
	res, err := srv.Client().Get(srv.URL)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	require.Equal(t, http.StatusNotFound, res.StatusCode)
	require.Contains(t, res.Header.Get(api.HeaderContentType), api.HeaderContentTypeApplicationJson)
	var body api.ErrorResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&body))
	require.NotEmpty(t, body.Message)
}
