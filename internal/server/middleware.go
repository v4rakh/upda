package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"runtime/debug"
	"strings"

	"git.myservermanager.com/varakh/upda/api"
	"git.myservermanager.com/varakh/upda/internal/meta"
	"git.myservermanager.com/varakh/upda/internal/server/auth"
	"git.myservermanager.com/varakh/upda/internal/server/config"
	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/handler"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/gin-contrib/cors"
	ginstatic "github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	cachecontrol "go.eigsys.de/gin-cachecontrol/v2"
	"go.opentelemetry.io/otel/trace"
)

// middlewareLoginLimiter blocks a client which got too many logins wrong per process
func middlewareLoginLimiter(limiter *auth.LoginLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !limiter.Allow(c.Request) {
			log.Ctx(c.Request.Context()).Warn().Msgf("Too many login attempts for %s %s", c.Request.Method, c.Request.URL.Path)
			c.Header(api.HeaderContentType, api.HeaderContentTypeApplicationJson)
			c.AbortWithStatusJSON(http.StatusTooManyRequests,
				api.NewErrorResponseWithStatusAndMessage(service_error.ErrCodeTooManyRequests.String(), auth.ErrTooManyLogins.Error()))

			return
		}

		c.Next()

		// only a rejected credential counts, so working logins never use the budget up
		if c.Writer.Status() != http.StatusForbidden {
			limiter.Succeeded(c.Request)
		}
	}
}

// middlewareDetachCancel keeps a client disconnect from aborting the database writes of a request halfway
func middlewareDetachCancel() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request = c.Request.WithContext(context.WithoutCancel(c.Request.Context()))
		c.Next()
	}
}

// middlewareCors applies CORS configuration
func middlewareCors(c *config.Cors) gin.HandlerFunc {
	return cors.New(cors.Config{
		AllowOrigins:     c.AllowOrigins,
		AllowMethods:     c.AllowMethods,
		AllowHeaders:     c.AllowHeaders,
		AllowCredentials: c.AllowCredentials,
		ExposeHeaders:    c.ExposeHeaders,
	})
}

// middlewareLogging logs access
func middlewareLogging(lc *config.Logging) gin.HandlerFunc {
	var err error
	var logLevel zerolog.Level
	if logLevel, err = zerolog.ParseLevel(lc.LevelRequests); err != nil {
		logLevel = zerolog.Disabled
	}
	return func(c *gin.Context) {
		// log.Ctx on the request context then carries the trace ID, so an error line leads to its trace
		if sc := trace.SpanContextFromContext(c.Request.Context()); sc.IsValid() {
			l := log.With().Str("trace_id", sc.TraceID().String()).Logger()
			c.Request = c.Request.WithContext(l.WithContext(c.Request.Context()))
		}

		c.Next()
		log.Ctx(c.Request.Context()).WithLevel(logLevel).Msgf("Handled request %s %s: %d", c.Request.Method, c.Request.URL.Path, c.Writer.Status())
	}
}

// middlewarePanicRecoveryHandler recovers meta from panics, logs them and returns proper response
// logs the error and stack trace using zerolog.Logger, and returns a 500 response.
func middlewarePanicRecoveryHandler(lc *config.Logging) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				stackTrace := debug.Stack()
				panicErr := fmt.Errorf("%v", err)

				log.Ctx(c.Request.Context()).
					Error().
					Err(panicErr).
					Str(lc.EncodingStacktraceKey, string(stackTrace)).
					Msg("panic")

				c.Header(api.HeaderContentType, api.HeaderContentTypeApplicationJson)

				// this is a panic, thus treat this carefully as it may contain sensitive information
				c.AbortWithStatusJSON(http.StatusInternalServerError, api.NewErrorResponseWithStatusAndMessage(service_error.ErrCodeGeneral.String(), "panic"))
			}
		}()

		c.Next()
	}
}

// middlewareErrorTransformer transforms errors into proper responses (does not overwrite any given status)
func middlewareErrorTransformer() gin.HandlerFunc {
	return func(c *gin.Context) {
		// call next first, so this is the last in chain
		c.Next()

		if len(c.Errors) > 0 {
			// status -1 doesn't overwrite existing status code
			c.Header(api.HeaderContentType, api.HeaderContentTypeApplicationJson)

			// unknown/general errors can contain sensitive information, thus treat carefully
			if svcErr, ok := errors.AsType[*service_error.ServiceError](c.Errors.Last().Err); ok {
				errorBody := svcErr.Error()
				if svcErr.Status == service_error.ErrCodeGeneral {
					errorBody = svcErr.Status.String()

					log.Ctx(c.Request.Context()).
						Error().
						Err(svcErr).
						Msg("service error")
				}

				c.JSON(-1, api.NewErrorResponseWithStatusAndMessage(svcErr.Status.String(), errorBody))
				return
			}

			// this is an uncaught error, usually everything returns a service_error, thus treat this carefully as it may contain sensitive information
			log.Ctx(c.Request.Context()).
				Error().
				Err(c.Errors.Last().Err).
				Msg("internal server error")

			c.JSON(-1, api.NewErrorResponseWithStatusAndMessage(service_error.ErrCodeGeneral.String(), "internal server error"))
			return
		}
	}
}

// middlewareCacheControl applies cache control settings
func middlewareCacheControl(c *config.WebinterfaceCacheControl) gin.HandlerFunc {
	if !c.Enabled {
		return cachecontrol.New(cachecontrol.NoCachePreset)
	}

	return cachecontrol.New(
		cachecontrol.Config{
			MustRevalidate:       c.MustRevalidate,
			NoCache:              c.NoCache,
			NoStore:              c.NoStore,
			NoTransform:          c.NoTransform,
			Public:               c.Public,
			Private:              c.Private,
			ProxyRevalidate:      c.ProxyRevalidate,
			MaxAge:               c.MaxAge,
			SMaxAge:              c.SMaxAge,
			Immutable:            c.Immutable,
			StaleWhileRevalidate: c.StaleWhileRevalidate,
			StaleIfError:         c.StaleIfError,
		},
	)
}

// middlewareAppName adds custom HTTP header to each request
func middlewareAppName() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header(api.HeaderAppName, meta.Name)
		c.Next()
	}
}

// middlewareAppVersion adds custom HTTP header to each request
func middlewareAppVersion() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header(api.HeaderAppVersion, meta.Version)
		c.Next()
	}
}

// middlewareGlobalNotFound adds a global not found in the same style as the API responds
func middlewareGlobalNotFound() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusNotFound, api.NewErrorResponseWithStatusAndMessage(service_error.ErrCodeNotFound.String(), "page not found"))
	}
}

// middlewareGlobalMethodNotAllowed adds a global method not allowed in the same style as the API responds
func middlewareGlobalMethodNotAllowed() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusMethodNotAllowed, api.NewErrorResponseWithStatusAndMessage(service_error.ErrCodeMethodNotAllowed.String(), "method not allowed"))
	}
}

// middlewareRequireRole fails closed, so a request without a resolved profile is denied as well
func middlewareRequireRole(role constant.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		value, _ := c.Get(auth.RouteContext)
		profile, ok := value.(*auth.Profile)
		if !ok || profile == nil || !profile.HasRole(role) {
			c.Header(api.HeaderContentType, api.HeaderContentTypeApplicationJson)
			_ = c.AbortWithError(handler.ToHttpStatus(service_error.ErrResourceAccessDenied), service_error.ErrResourceAccessDenied)
			return
		}
		c.Next()
	}
}

// middlewareLimitBody rejects bodies above limit bytes before a handler reads them into memory. A chunked
// body has no length up front, so reading past the limit fails instead
func middlewareLimitBody(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > limit {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, api.NewErrorResponseWithStatusAndMessage(service_error.ErrCodeIllegalArgument.String(), "request body too large"))
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		c.Next()
	}
}

// middlewareEnforceJsonContentType enforces JSON content type
func middlewareEnforceJsonContentType() gin.HandlerFunc {
	return func(c *gin.Context) {
		mt, _, err := mime.ParseMediaType(c.GetHeader(api.HeaderContentType))
		if c.Request.Method != http.MethodOptions && (err != nil || mt != api.HeaderContentTypeApplicationJson) {
			c.AbortWithStatusJSON(http.StatusBadRequest, api.NewErrorResponseWithStatusAndMessage(service_error.ErrCodeIllegalArgument.String(), "content-type must be application/json"))
			return
		}
		c.Next()
	}
}

// middlewareFSRewrite rewrites a path to a static file system allowing to provide additional gin handlers to be applied on success
// A directory answers 404, because it opens fine but cannot be copied into the response
func middlewareFSRewrite(basePath string, fs ginstatic.ServeFileSystem, handlerFuncs ...*gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		p := c.Request.URL.Path
		if strings.HasPrefix(p, basePath) {
			relPath := strings.TrimPrefix(p, basePath)
			if relPath == "" || relPath == "/" {
				relPath = "/index.html"
			}
			relPath = strings.TrimPrefix(relPath, "/")

			var err error
			var f http.File
			if f, err = fs.Open(relPath); err != nil {
				c.Status(http.StatusNotFound)
				c.Abort()
				return
			}
			defer func(f http.File) {
				_ = f.Close()
			}(f)

			if st, statErr := f.Stat(); statErr != nil || st.IsDir() {
				c.Status(http.StatusNotFound)
				c.Abort()
				return
			}

			c.Status(http.StatusOK)
			c.Header(api.HeaderContentType, mime.TypeByExtension(filepath.Ext(relPath)))

			for _, h := range handlerFuncs {
				if h != nil {
					i := *h
					i(c)
				}
			}

			if _, err = io.Copy(c.Writer, f); err != nil {
				c.Status(http.StatusInternalServerError)
				c.Abort()
			}

			c.Abort()
			return
		}
		c.Next()
	}
}

// middlewareSecurityHeaders sets Content-Security-Policy and Strict-Transport-Security
// headers for the web interface when the respective options are enabled.
func middlewareSecurityHeaders(c *config.WebinterfaceSecurityHeaders) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		header := ctx.Writer.Header()
		if c.CspEnabled {
			header.Set(api.HeaderContentSecurityPolicy, c.CspValue)
		}
		if c.HstsEnabled {
			hstsValue := fmt.Sprintf("max-age=%d", int(c.HstsMaxAge.Seconds()))
			if c.HstsIncludeSubDomains {
				hstsValue += "; includeSubDomains"
			}
			if c.HstsPreload {
				hstsValue += "; preload"
			}
			header.Set(api.HeaderStrictTransportSecurity, hstsValue)
		}
	}
}

// middlewareRedirect redirects when not /
func middlewareRedirect(targetPath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		p := c.Request.URL.Path
		var t string
		if p == "" || p == "/" {
			t = targetPath
		} else {
			t = fmt.Sprintf("%s/%s", p, targetPath)
		}
		c.Redirect(http.StatusMovedPermanently, t)
		c.Abort()
	}
}
