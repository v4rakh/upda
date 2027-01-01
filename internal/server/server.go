package server

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"git.myservermanager.com/varakh/upda/api"
	"git.myservermanager.com/varakh/upda/internal/meta"
	"git.myservermanager.com/varakh/upda/internal/server/auth"
	"git.myservermanager.com/varakh/upda/internal/server/auth/sessiongormstore"
	"git.myservermanager.com/varakh/upda/internal/server/config"
	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/server/handler"
	"git.myservermanager.com/varakh/upda/internal/server/repository"
	"git.myservermanager.com/varakh/upda/internal/server/service"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-contrib/sessions"
	ginstatic "github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"github.com/wader/gormstore/v2"
	"go.uber.org/automaxprocs/maxprocs"
	"gorm.io/gorm"
)

type Server struct{}

func New() *Server {
	return &Server{}
}

func (s *Server) Start(ctx context.Context) {
	var err error

	// configuration init
	cfg, db := config.LoadFromEnvironment(ctx)

	log.Info().Msgf("Starting %s %s", meta.Name, meta.Version)

	// adhere to GOMAXPROCS, but silence default output
	_, _ = maxprocs.Set(maxprocs.Logger(nil))
	log.Debug().Msgf("GOMAXPROCS '%d'", runtime.GOMAXPROCS(0))

	// set gin mode derived
	if cfg.App.Development {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	trustedProxies, err := auth.ParseTrustedProxies(cfg.Server.TrustedProxies)
	if err != nil {
		log.Fatal().Err(err).Msg("Cannot parse SERVER_TRUSTED_PROXIES")
	}

	corsMiddleware := middlewareCors(cfg.Cors)
	loggingMiddleware := middlewareLogging(cfg.Logging)
	recoveryMiddleware := middlewarePanicRecoveryHandler(cfg.Logging)
	errorMiddleware := middlewareErrorTransformer()

	// tracing is on once an OTLP endpoint is set, nothing is exported otherwise
	tracingEnabled := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != "" || os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT") != ""
	shutdownTracing := func(context.Context) error { return nil }
	if tracingEnabled {
		if shutdownTracing, err = initTracing(ctx, db); err != nil {
			log.Fatal().Err(err).Msg("Cannot initialize tracing")
		}
		log.Info().Msg("Tracing enabled, exporting spans over OTLP/HTTP")
	}

	// routers init, the span comes first so every later middleware logs with its trace ID
	appMiddleware := []gin.HandlerFunc{middlewareDetachCancel(), loggingMiddleware, recoveryMiddleware, corsMiddleware, middlewareAppName(), middlewareAppVersion(), errorMiddleware}
	if tracingEnabled {
		appMiddleware = append([]gin.HandlerFunc{middlewareTracing()}, appMiddleware...)
	}
	appRouter := s.newEngine(cfg.Server.TrustedProxies, appMiddleware...)
	promRouter := s.newEngine(cfg.Server.TrustedProxies, loggingMiddleware, recoveryMiddleware, errorMiddleware)

	if cfg.Prometheus.Enabled {
		// metrics are only served on their own server, so an ingress for the app does not expose them
		appRouter.Use(newPrometheus(promRouter).Instrument())
	}

	// repositories init
	updateRepo := repository.NewUpdateDbRepo(db)
	webhookRepo := repository.NewWebhookDbRepo(db)
	eventRepo := repository.NewEventDbRepo(db)
	secretRepo := repository.NewSecretDbRepo(db)
	constantRepo := repository.NewConstantDbRepo(db)
	actionRepo := repository.NewActionDbRepo(db)
	actionInvocationRepo := repository.NewActionInvocationDbRepo(db)
	filterPresetRepo := repository.NewFilterPresetDbRepo(db)
	commentRepo := repository.NewCommentDbRepo(db)
	updateStateDefinitionRepo := repository.NewUpdateStateDefinitionDbRepo(db)
	updateStateTransitionRepo := repository.NewUpdateStateTransitionDbRepo(db)
	apiKeyRepo := repository.NewApiKeyDbRepo(db)

	// services init
	var taskService *service.TaskService
	if taskService, err = service.NewTaskService(cfg.App, cfg.Lock); err != nil {
		log.Fatal().Err(err).Msg("Task service creation failed")
	}

	updateStateDefinitionService := service.NewUpdateStateDefinitionService(updateStateDefinitionRepo, updateRepo)
	updateStateTransitionService := service.NewUpdateStateTransitionService(updateStateTransitionRepo, updateStateDefinitionRepo)
	eventService := service.NewEventService(eventRepo, updateStateDefinitionService)
	updateService := service.NewUpdateService(updateRepo, eventService, updateStateDefinitionService, updateStateTransitionService)
	webhookService := service.NewWebhookService(webhookRepo, cfg.Webhook)
	webhookInvocationService := service.NewWebhookInvocationService(webhookService, updateService, cfg.Webhook)
	secretService := service.NewSecretService(secretRepo)
	constantService := service.NewConstantService(constantRepo)
	actionService := service.NewActionService(actionRepo, eventService)
	actionInvocationService := service.NewActionInvocationService(actionInvocationRepo, actionService, eventService, secretService, constantService)
	filterPresetService := service.NewFilterPresetService(filterPresetRepo)
	commentService := service.NewCommentService(commentRepo, eventService)
	apiKeyService := service.NewApiKeyService(apiKeyRepo)

	// tasks init
	eventsCleanTask := service.NewEventsCleanTask(eventService, taskService, cfg.Task)
	if err = eventsCleanTask.Init(); err != nil {
		log.Fatal().Err(err).Msg("Task events clean initialization failed")
	}
	updatesCleanTask := service.NewUpdatesCleanTask(updateService, taskService, cfg.Task)
	if err = updatesCleanTask.Init(); err != nil {
		log.Fatal().Err(err).Msg("Task updates clean initialization failed")
	}
	actionsCleanTask := service.NewActionsCleanTask(actionInvocationService, taskService, cfg.Task)
	if err = actionsCleanTask.Init(); err != nil {
		log.Fatal().Err(err).Msg("Task actions clean initialization failed")
	}
	actionsEnqueueTask := service.NewActionsEnqueueTask(actionInvocationService, taskService, cfg.Task)
	if err = actionsEnqueueTask.Init(); err != nil {
		log.Fatal().Err(err).Msg("Task actions enqueue initialization failed")
	}
	actionsInvokeTask := service.NewActionsInvokeTask(actionInvocationService, taskService, cfg.Task)
	if err = actionsInvokeTask.Init(); err != nil {
		log.Fatal().Err(err).Msg("Task actions invoke initialization failed")
	}

	taskService.Start()

	// handlers init
	updateHandler := handler.NewUpdateHandler(updateService, cfg.App)
	webhookHandler := handler.NewWebhookHandler(webhookService)
	webhookInvocationHandler := handler.NewWebhookInvocationHandler(webhookInvocationService)
	eventHandler := handler.NewEventHandler(eventService)
	secretHandler := handler.NewSecretHandler(secretService)
	constantHandler := handler.NewConstantHandler(constantService)
	actionHandler := handler.NewActionHandler(actionService)
	actionInvocationHandler := handler.NewActionInvocationHandler(actionService, actionInvocationService)
	filterPresetHandler := handler.NewFilterPresetHandler(filterPresetService)
	commentHandler := handler.NewCommentHandler(updateService, commentService)
	updateStateDefinitionHandler := handler.NewUpdateStateDefinitionHandler(updateStateDefinitionService)
	updateStateTransitionHandler := handler.NewUpdateStateTransitionHandler(updateStateTransitionService)
	// only MCP accepts API keys, without it they would be credentials nothing takes
	var apiKeyHandler *handler.ApiKeyHandler
	if cfg.Mcp.Enabled {
		apiKeyHandler = handler.NewApiKeyHandler(apiKeyService)
	}

	infoHandler := handler.NewInfoHandler(cfg.App)
	healthHandler := handler.NewHealthHandler()

	// in production, the web interface is served on SERVER_BASE_PATH, build with go flag -tags prod is required
	if cfg.Webinterface.Enabled && !cfg.App.Development {
		cacheControl := middlewareCacheControl(cfg.WebinterfaceCacheControl)
		securityHeaders := middlewareSecurityHeaders(cfg.WebinterfaceSecurityHeaders)
		webinterfaceHandler := handler.NewWebinterfaceHandler(cfg.Webinterface, cfg.Auth, cfg.Mcp)
		appRouter.GET(cfg.Server.BasePath+"ui/conf/runtime-config.js", cacheControl, securityHeaders, webinterfaceHandler.GetConfig)

		targetFSPath := "web/build"
		var webinterfaceFolderFS ginstatic.ServeFileSystem
		if webinterfaceFolderFS, err = ginstatic.EmbedFolder(webinterfaceFS, targetFSPath); err != nil {
			log.Fatal().Err(err).Msg("Cannot serve webinterface folder")
		}

		appRouter.GET(cfg.Server.BasePath, middlewareRedirect("ui/"))
		if cfg.Server.BasePath != "/" {
			appRouter.GET("", middlewareRedirect(cfg.Server.BasePath+"ui/"))
		}
		appRouter.Use(middlewareFSRewrite(cfg.Server.BasePath+"ui", webinterfaceFolderFS, &cacheControl, &securityHeaders))
	}

	apiPublicGroup := appRouter.Group(cfg.Server.BasePath + "/api/v1")
	apiPublicGroup.GET("/health", healthHandler.Show)
	apiPublicGroup.GET("/info", infoHandler.Show)

	apiPublicGroup.POST("/webhooks/:id", middlewareLimitBody(cfg.Webhook.MaxBodySize), middlewareEnforceJsonContentType(), webhookInvocationHandler.Execute)

	apiProtectedGroup := appRouter.Group(cfg.Server.BasePath + "api/v1")

	authProvider := newAuthProvider(cfg.Auth, db, taskService)

	var loginMiddleware []gin.HandlerFunc
	if cfg.Auth.LoginLimitEnabled {
		limits := auth.LoginLimits{
			MaxFailures:    cfg.Auth.LoginMaxFailures,
			Window:         cfg.Auth.LoginFailureWindow,
			MaxClients:     cfg.Auth.LoginMaxClients,
			TrustedProxies: trustedProxies,
		}
		if err = limits.Validate(); err != nil {
			log.Fatal().Err(err).Msg("Cannot validate login limits")
		}

		log.Info().Msgf("Limiting logins to %d failures per %s per client", limits.MaxFailures, limits.Window)
		loginMiddleware = append(loginMiddleware, middlewareLoginLimiter(auth.NewLoginLimiter(limits)))
	}

	s.applyAuthProvider(authProvider, apiPublicGroup, apiProtectedGroup, loginMiddleware...)

	registerProtectedRoutes(apiProtectedGroup, protectedHandlers{
		update:                updateHandler,
		webhook:               webhookHandler,
		event:                 eventHandler,
		secret:                secretHandler,
		constant:              constantHandler,
		action:                actionHandler,
		actionInvocation:      actionInvocationHandler,
		filterPreset:          filterPresetHandler,
		comment:               commentHandler,
		updateStateDefinition: updateStateDefinitionHandler,
		updateStateTransition: updateStateTransitionHandler,
		apiKey:                apiKeyHandler,
	})

	if cfg.Mcp.Enabled {
		mcpHandler := handler.NewMcpHandler(apiKeyService, updateService, eventService, commentService, updateStateDefinitionService, updateStateTransitionService)
		// outside the protected group: an API key authenticates here, the same with session and OIDC
		appRouter.POST(cfg.Server.BasePath+"api/v1/mcp", mcpHandler.Serve)
		log.Info().Msg("Serving MCP")
	}

	// start servers (run in separate goroutines)
	appSrv := s.newServer(appRouter, fmt.Sprintf("%s:%d", cfg.Server.Listen, cfg.Server.Port), cfg.Server.ReadHeaderTimeout)
	prometheusSrv := s.newServer(promRouter, fmt.Sprintf("%s:%d", cfg.Prometheus.Listen, cfg.Prometheus.Port), cfg.Prometheus.ReadHeaderTimeout)

	s.startServer(appSrv, cfg.Server)

	if cfg.Prometheus.Enabled {
		s.startServer(prometheusSrv, cfg.Server)
	}

	// gracefully handle shut down
	// Wait for interrupt signal to gracefully shut down the server with
	// a timeout of x seconds.
	quit := make(chan os.Signal, 1)
	// kill (no param) default send syscall.SIGTERM
	// kill -2 is syscall.SIGINT
	// kill -9 is syscall. SIGKILL but cannot be caught, thus no need to add
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down...")

	timeoutCtx, timeoutCancel := context.WithTimeout(ctx, cfg.Server.Timeout)
	defer timeoutCancel()

	shutdownDone := make(chan struct{})
	go func() {
		taskService.Stop()
		s.stopServer(ctx, appSrv)
		s.stopServer(ctx, prometheusSrv)
		if err := shutdownTracing(timeoutCtx); err != nil {
			log.Warn().Err(err).Msg("Could not flush traces")
		}
		close(shutdownDone)
	}()

	select {
	case <-shutdownDone:
		log.Info().Msg("Exited")
	case <-timeoutCtx.Done():
		log.Info().Msgf("Shutdown timeout of '%v' expired, exiting forcefully...", cfg.Server.Timeout)
		os.Exit(1)
	}
}

func (s *Server) newServer(r *gin.Engine, address string, readHeaderTimeout time.Duration) *http.Server {
	if r == nil || address == "" {
		log.Fatal().Msg("Failed to create server, engine or address is nil")
		return nil
	}

	return &http.Server{
		Addr:              address,
		Handler:           r,
		ReadHeaderTimeout: readHeaderTimeout,
	}
}

func (s *Server) startServer(h *http.Server, cfg *config.Server) {
	go func() {
		var e error
		log.Info().Msgf("Server listening on '%s'", h.Addr)

		if cfg.TlsEnabled {
			e = h.ListenAndServeTLS(cfg.TlsCertPath, cfg.TlsKeyPath)
		} else {
			e = h.ListenAndServe()
		}

		if e != nil && !errors.Is(e, http.ErrServerClosed) {
			log.Fatal().Err(e).Msg("Server cannot be started")
		}
	}()
}

func (s *Server) stopServer(ctx context.Context, h *http.Server) {
	if h == nil {
		return
	}

	if err := h.Shutdown(ctx); err != nil {
		log.Fatal().Err(err).Msg("Shutdown failed, exited directly")
	}

	log.Info().Msgf("Shutdown for '%s' complete", h.Addr)
}

func (s *Server) newEngine(trustedProxies []string, middleware ...gin.HandlerFunc) *gin.Engine {
	r := gin.New()

	// gin trusts every proxy by default, which makes a forwarding header enough to pose as any client
	if err := r.SetTrustedProxies(trustedProxies); err != nil {
		log.Fatal().Err(err).Msg("Could not apply SERVER_TRUSTED_PROXIES")
	}

	for _, m := range middleware {
		r.Use(m)
	}

	r.NoMethod(middlewareGlobalMethodNotAllowed())
	r.HandleMethodNotAllowed = true
	r.NoRoute(middlewareGlobalNotFound())

	return r
}

func (s *Server) applyAuthProvider(p auth.Provider, public *gin.RouterGroup, protected *gin.RouterGroup, loginMiddleware ...gin.HandlerFunc) {
	s.applyGroupMiddleware(public, p.PublicMiddleware()...)
	s.applyGroupMiddleware(protected, p.ProtectedMiddleware()...)

	protected.Use(func(c *gin.Context) {
		pass := p.IsAuthenticated(c)

		if !pass {
			c.Header(api.HeaderContentType, api.HeaderContentTypeApplicationJson)
			_ = c.AbortWithError(handler.ToHttpStatus(service_error.ErrUnauthorized), service_error.ErrUnauthorized)
			return
		}

		c.Next()
	})

	if p.Config().HasLoginRoute {
		loginHandler := func(c *gin.Context) {
			var loginErr error
			var loginHttpStatus int

			if loginHttpStatus, loginErr = p.Login(c); loginErr != nil {
				httpErr := service_error.NewServiceErrorHttp(loginHttpStatus, loginErr)
				c.Header(api.HeaderContentType, api.HeaderContentTypeApplicationJson)
				_ = c.AbortWithError(handler.ToHttpStatus(httpErr), httpErr)
				return
			}

			c.Header(api.HeaderContentType, api.HeaderContentTypeApplicationJson)
			c.Status(loginHttpStatus)
		}

		// the limiter comes first, so a flood is refused before a body is read
		handlers := make([]gin.HandlerFunc, 0, len(loginMiddleware)+2)
		handlers = append(handlers, loginMiddleware...)
		handlers = append(handlers, middlewareEnforceJsonContentType(), loginHandler)

		public.Handle(p.Config().LoginMethod, p.Config().LoginPath, handlers...)
	}
	if p.Config().HasLogoutRoute {
		protected.Handle(p.Config().LogoutMethod, p.Config().LogoutPath, func(c *gin.Context) {
			var logoutErr error
			var logoutHttpStatus int

			if logoutHttpStatus, logoutErr = p.Logout(c); logoutErr != nil {
				httpErr := service_error.NewServiceErrorHttp(logoutHttpStatus, logoutErr)
				c.Header(api.HeaderContentType, api.HeaderContentTypeApplicationJson)
				_ = c.AbortWithError(handler.ToHttpStatus(httpErr), httpErr)
				return
			}

			c.Header(api.HeaderContentType, api.HeaderContentTypeApplicationJson)
			c.Status(logoutHttpStatus)
		})
	}
	if p.Config().HasProfileRoute {
		protected.Handle(p.Config().ProfileMethod, p.Config().ProfilePath, func(c *gin.Context) {
			var profile *auth.Profile
			var profileError error
			var profileHttpStatus int
			if profile, profileHttpStatus, profileError = p.Profile(c); profileError != nil {
				httpErr := service_error.NewServiceErrorHttp(profileHttpStatus, profileError)
				_ = c.AbortWithError(handler.ToHttpStatus(httpErr), httpErr)
				return
			}

			c.Header(api.HeaderContentType, api.HeaderContentTypeApplicationJson)
			c.JSON(profileHttpStatus, api.NewDataResponseWithPayload(profile))
		})
	}

	protected.Use(func(c *gin.Context) {
		var err error
		var profile *auth.Profile

		if profile, err = p.RouteContext(c); err != nil {
			log.Warn().Msg("Cannot pass route context")
		} else {
			c.Set(auth.RouteContext, profile)
		}

		c.Next()
	})
}

func (s *Server) applyGroupMiddleware(g *gin.RouterGroup, middleware ...gin.HandlerFunc) {
	for _, m := range middleware {
		g.Use(m)
	}
}

// newAuthProvider builds the provider of cfg.Type, both kinds need setup the other must not run
func newAuthProvider(cfg *config.Auth, db *gorm.DB, taskService *service.TaskService) auth.Provider {
	switch cfg.Type {
	case constant.ConfigAuthTypeSession:
		var validCredentials map[string]string
		if constant.ConfigAuthSessionProviderSingle == cfg.SessionProvider {
			validCredentials = map[string]string{cfg.SessionUser: cfg.SessionPassword}
		} else if constant.ConfigAuthSessionProviderCredentials == cfg.SessionProvider {
			validCredentials = cfg.SessionCredentials
		}

		authSessionCleanTask := service.NewAuthSessionCleanTask(cfg, taskService)

		sessionOptions := sessions.Options{
			MaxAge:   int(cfg.SessionCookieMaxAge.Seconds()),
			SameSite: cfg.SessionCookieSameSiteMode,
			Path:     cfg.SessionCookiePath,
			HttpOnly: cfg.SessionCookieHttpOnly,
			Secure:   cfg.SessionCookieSecure,
		}
		if cfg.SessionCookieDomain != nil {
			sessionOptions.Domain = *cfg.SessionCookieDomain
		}

		gormStoreOptions := gormstore.Options{
			TableName:       "sessions",
			SkipCreateTable: true,
		}

		sessionStore := sessiongormstore.New(db,
			sessiongormstore.WithKeyPairs([]byte(cfg.SessionSecret)),
			sessiongormstore.WithSessionOpts(sessionOptions),
			sessiongormstore.WithGormStoreOpts(gormStoreOptions),
			sessiongormstore.WithCleanupFunc(authSessionCleanTask.GetCleanupFn()),
		)

		return auth.NewSessionProvider(cfg.SessionCookieName, cfg.SessionCookiePath, sessionOptions, auth.NewStaticUserPasswordValidator(validCredentials), sessionStore)
	case constant.ConfigAuthTypeOidc:
		// the key set is fetched lazily with this context, so it must outlive startup
		oidcProvider, err := oidc.NewProvider(context.Background(), cfg.OidcIssuerUrl)
		if err != nil {
			log.Fatal().Err(err).Msg("Cannot discover OpenID Connect issuer")
		}

		return auth.NewOidcProvider(
			oidcProvider.Verifier(&oidc.Config{ClientID: cmp.Or(cfg.OidcAudience, cfg.OidcClientId)}),
			cfg.OidcUsernameClaim,
			cfg.OidcRolesClaim,
			auth.OidcRoleValues{
				constant.RoleViewer:   cfg.OidcRoleViewer,
				constant.RoleOperator: cfg.OidcRoleOperator,
				constant.RoleAdmin:    cfg.OidcRoleAdmin,
			})
	default:
		log.Fatal().Msgf("No provider for auth type %s", cfg.Type)
		return nil
	}
}

// protectedHandlers are the handlers behind authentication
type protectedHandlers struct {
	update                *handler.UpdateHandler
	webhook               *handler.WebhookHandler
	event                 *handler.EventHandler
	secret                *handler.SecretHandler
	constant              *handler.ConstantHandler
	action                *handler.ActionHandler
	actionInvocation      *handler.ActionInvocationHandler
	filterPreset          *handler.FilterPresetHandler
	comment               *handler.CommentHandler
	updateStateDefinition *handler.UpdateStateDefinitionHandler
	updateStateTransition *handler.UpdateStateTransitionHandler
	apiKey                *handler.ApiKeyHandler
}

// registerProtectedRoutes puts every protected route on the group of the least role it needs
func registerProtectedRoutes(protected *gin.RouterGroup, h protectedHandlers) {
	viewer := protected.Group("", middlewareRequireRole(constant.RoleViewer))
	operator := protected.Group("", middlewareRequireRole(constant.RoleOperator))
	admin := protected.Group("", middlewareRequireRole(constant.RoleAdmin))

	viewer.GET("/updates", h.update.Paginate)
	viewer.GET("/updates/:id", h.update.Get)
	operator.PATCH("/updates/:id/state", middlewareEnforceJsonContentType(), h.update.UpdateState)
	operator.DELETE("/updates", h.update.DeleteBy)
	operator.DELETE("/updates/:id", h.update.Delete)

	admin.GET("/webhooks", h.webhook.Paginate)
	admin.POST("/webhooks", middlewareEnforceJsonContentType(), h.webhook.Create)
	admin.GET("/webhooks/:id", h.webhook.Get)
	admin.PATCH("/webhooks/:id/label", middlewareEnforceJsonContentType(), h.webhook.UpdateLabel)
	admin.PATCH("/webhooks/:id/ignore-host", middlewareEnforceJsonContentType(), h.webhook.UpdateIgnoreHost)
	admin.PATCH("/webhooks/:id/ignore-host-replacement", middlewareEnforceJsonContentType(), h.webhook.UpdateIgnoreHostReplacement)
	admin.DELETE("/webhooks/:id", h.webhook.Delete)

	viewer.GET("/events", h.event.Window)
	viewer.GET("/events/:id", h.event.Get)
	operator.DELETE("/events/:id", h.event.Delete)

	admin.GET("/secrets", h.secret.GetAll)
	admin.GET("/secrets/:id", h.secret.Get)
	admin.POST("/secrets", middlewareEnforceJsonContentType(), h.secret.Create)
	admin.PATCH("/secrets/:id/value", middlewareEnforceJsonContentType(), h.secret.UpdateValue)
	admin.DELETE("/secrets/:id", h.secret.Delete)

	admin.GET("/constants", h.constant.GetAll)
	admin.GET("/constants/:id", h.constant.Get)
	admin.POST("/constants", middlewareEnforceJsonContentType(), h.constant.Create)
	admin.PATCH("/constants/:id/value", middlewareEnforceJsonContentType(), h.constant.UpdateValue)
	admin.DELETE("/constants/:id", h.constant.Delete)

	admin.GET("/actions", h.action.Paginate)
	admin.POST("/actions", middlewareEnforceJsonContentType(), h.action.Create)
	admin.GET("/actions/:id", h.action.Get)
	admin.PATCH("/actions/:id/label", middlewareEnforceJsonContentType(), h.action.UpdateLabel)
	admin.PATCH("/actions/:id/match-event", middlewareEnforceJsonContentType(), h.action.UpdateMatchEvent)
	admin.PATCH("/actions/:id/match-host", middlewareEnforceJsonContentType(), h.action.UpdateMatchHost)
	admin.PATCH("/actions/:id/match-application", middlewareEnforceJsonContentType(), h.action.UpdateMatchApplication)
	admin.PATCH("/actions/:id/match-provider", middlewareEnforceJsonContentType(), h.action.UpdateMatchProvider)
	admin.PATCH("/actions/:id/payload", middlewareEnforceJsonContentType(), h.action.UpdatePayload)
	admin.PATCH("/actions/:id/enabled", middlewareEnforceJsonContentType(), h.action.UpdateEnabled)
	admin.DELETE("/actions/:id", h.action.Delete)
	admin.POST("/actions/:id/test", middlewareEnforceJsonContentType(), h.actionInvocation.Test)

	admin.GET("/action-invocations", h.actionInvocation.Paginate)
	admin.GET("/action-invocations/:id", h.actionInvocation.Get)
	admin.DELETE("/action-invocations/:id", h.actionInvocation.Delete)

	viewer.GET("/filter-presets/:type", h.filterPreset.GetByType)
	operator.POST("/filter-presets", middlewareEnforceJsonContentType(), h.filterPreset.Create)
	operator.DELETE("/filter-presets/:id", h.filterPreset.Delete)

	viewer.GET("/comments/:updateId", h.comment.GetAllByUpdateId)
	operator.POST("/comments/:updateId", middlewareEnforceJsonContentType(), h.comment.Create)
	operator.PATCH("/comments/:id/content", middlewareEnforceJsonContentType(), h.comment.UpdateContent)
	operator.DELETE("/comments/:id", h.comment.Delete)

	viewer.GET("/update-state-definitions", h.updateStateDefinition.GetAll)
	viewer.GET("/update-state-definitions/:id", h.updateStateDefinition.Get)
	admin.POST("/update-state-definitions", middlewareEnforceJsonContentType(), h.updateStateDefinition.Create)
	admin.PUT("/update-state-definitions/:id", middlewareEnforceJsonContentType(), h.updateStateDefinition.Update)
	admin.DELETE("/update-state-definitions/:id", h.updateStateDefinition.Delete)
	admin.PATCH("/update-state-definitions/reorder", middlewareEnforceJsonContentType(), h.updateStateDefinition.Reorder)

	viewer.GET("/update-state-transitions", h.updateStateTransition.GetAll)
	viewer.GET("/update-state-transitions/from/:stateId", h.updateStateTransition.GetByFromStateId)
	admin.POST("/update-state-transitions", middlewareEnforceJsonContentType(), h.updateStateTransition.Create)
	admin.DELETE("/update-state-transitions/:id", h.updateStateTransition.Delete)

	if h.apiKey != nil {
		viewer.GET("/api-keys", h.apiKey.GetAll)
		viewer.POST("/api-keys", middlewareEnforceJsonContentType(), h.apiKey.Create)
		viewer.DELETE("/api-keys/:id", h.apiKey.Delete)
	}
}
