package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"slices"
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
	"github.com/gin-contrib/sessions"
	ginstatic "github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"github.com/wader/gormstore/v2"
	"go.uber.org/automaxprocs/maxprocs"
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

	// a forwarding header is only believed from an address named here, both by gin's ClientIP and by the
	// login limiter, which tells clients apart by the address the request really comes from
	trustedProxies, err := auth.ParseTrustedProxies(cfg.Server.TrustedProxies)
	if err != nil {
		log.Fatal().Err(err).Msg("Cannot parse SERVER_TRUSTED_PROXIES")
	}

	corsMiddleware := middlewareCors(cfg.Cors)
	loggingMiddleware := middlewareLogging(cfg.Logging)
	recoveryMiddleware := middlewarePanicRecoveryHandler(cfg.Logging)
	errorMiddleware := middlewareErrorTransformer()

	// routers init
	appRouter := s.newEngine(cfg.Server.TrustedProxies, loggingMiddleware, recoveryMiddleware, corsMiddleware, middlewareAppName(), middlewareAppVersion(), errorMiddleware)
	promRouter := s.newEngine(cfg.Server.TrustedProxies, loggingMiddleware, recoveryMiddleware, errorMiddleware)

	separatePromServer := cfg.Prometheus.Enabled && cfg.Prometheus.Port != cfg.Server.Port

	var prometheusService *service.PrometheusService
	if cfg.Prometheus.Enabled && separatePromServer {
		prometheusService = service.NewPrometheusService(promRouter, cfg.Prometheus)
		log.Info().Msg("Starting separate Prometheus server")
	} else if cfg.Prometheus.Enabled && !separatePromServer {
		prometheusService = service.NewPrometheusService(appRouter, cfg.Prometheus)
		log.Info().Msg("Starting embedded Prometheus server")
	}
	if cfg.Prometheus.Enabled {
		// always instrument tracking for the meta router
		appRouter.Use(prometheusService.GetProm().Instrument())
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

	// tasks init
	eventsCleanTask := service.NewEventsCleanTask(eventService, taskService, cfg.Task)
	if err = eventsCleanTask.Init(); err != nil {
		log.Fatal().Err(err).Msg("Task events clean initialization failed")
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
	prometheusTask := service.NewPrometheusTask(updateService, updateStateDefinitionService, eventService, webhookService, actionService, prometheusService, taskService, cfg.Prometheus)
	if err = prometheusTask.Init(); err != nil {
		log.Fatal().Err(err).Msg("Task prometheus task initialization failed")
	}

	taskService.Start()

	// handlers init
	updateHandler := handler.NewUpdateHandler(updateService, cfg.App)
	webhookHandler := handler.NewWebhookHandler(webhookService)
	webhookInvocationHandler := handler.NewWebhookInvocationHandler(webhookInvocationService, webhookService)
	eventHandler := handler.NewEventHandler(eventService)
	secretHandler := handler.NewSecretHandler(secretService)
	constantHandler := handler.NewConstantHandler(constantService)
	actionHandler := handler.NewActionHandler(actionService)
	actionInvocationHandler := handler.NewActionInvocationHandler(actionService, actionInvocationService)
	filterPresetHandler := handler.NewFilterPresetHandler(filterPresetService)
	commentHandler := handler.NewCommentHandler(updateService, commentService)
	updateStateDefinitionHandler := handler.NewUpdateStateDefinitionHandler(updateStateDefinitionService)
	updateStateTransitionHandler := handler.NewUpdateStateTransitionHandler(updateStateTransitionService)

	infoHandler := handler.NewInfoHandler(cfg.App)
	healthHandler := handler.NewHealthHandler()

	// in production, the web interface is served on SERVER_BASE_PATH, build with go flag -tags prod is required
	if cfg.Webinterface.Enabled && !cfg.App.Development {
		cacheControl := middlewareCacheControl(cfg.WebinterfaceCacheControl)
		securityHeaders := middlewareSecurityHeaders(cfg.WebinterfaceSecurityHeaders)
		webinterfaceHandler := handler.NewWebinterfaceHandler(cfg.Webinterface, cfg.Auth)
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

	apiPublicGroup.POST("/webhooks/:id", middlewareEnforceJsonContentType(), webhookInvocationHandler.Execute)

	apiProtectedGroup := appRouter.Group(cfg.Server.BasePath + "api/v1")

	// authentication provider
	if !slices.Contains(constant.ConfigAuthTypeValues(), cfg.Auth.Type) {
		log.Fatal().Msg("No valid auth type found")
	}

	var authProvider auth.Provider

	if constant.ConfigAuthTypeSession == cfg.Auth.Type {
		var validCredentials map[string]string
		if constant.ConfigAuthSessionProviderSingle == cfg.Auth.SessionProvider {
			validCredentials = map[string]string{cfg.Auth.SessionUser: cfg.Auth.SessionPassword}
		} else if constant.ConfigAuthSessionProviderCredentials == cfg.Auth.SessionProvider {
			validCredentials = cfg.Auth.SessionCredentials
		}

		authSessionCleanTask := service.NewAuthSessionCleanTask(cfg.Auth, taskService)

		sessionOptions := sessions.Options{
			MaxAge:   int(cfg.Auth.SessionCookieMaxAge.Seconds()),
			SameSite: cfg.Auth.SessionCookieSameSiteMode,
			Path:     cfg.Auth.SessionCookiePath,
			HttpOnly: cfg.Auth.SessionCookieHttpOnly,
			Secure:   cfg.Auth.SessionCookieSecure,
		}
		if cfg.Auth.SessionCookieDomain != nil {
			sessionOptions.Domain = *cfg.Auth.SessionCookieDomain
		}

		gormStoreOptions := gormstore.Options{
			TableName:       "sessions",
			SkipCreateTable: true,
		}

		sessionStore := sessiongormstore.New(db,
			sessiongormstore.WithKeyPairs([]byte(cfg.Auth.SessionSecret)),
			sessiongormstore.WithSessionOpts(sessionOptions),
			sessiongormstore.WithGormStoreOpts(gormStoreOptions),
			sessiongormstore.WithCleanupFunc(authSessionCleanTask.GetCleanupFn()),
		)

		authProvider = auth.NewSessionProvider(cfg.Auth.SessionCookieName, cfg.Auth.SessionCookiePath, sessionOptions, auth.NewStaticUserPasswordValidator(validCredentials), sessionStore)
	}

	// the login route answers to a static credential, so a client only gets so many of them wrong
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

	apiProtectedGroup.GET("/updates", updateHandler.Paginate)
	apiProtectedGroup.GET("/updates/:id", updateHandler.Get)
	apiProtectedGroup.PATCH("/updates/:id/state", middlewareEnforceJsonContentType(), updateHandler.UpdateState)
	apiProtectedGroup.DELETE("/updates/:id", updateHandler.Delete)

	apiProtectedGroup.GET("/webhooks", webhookHandler.Paginate)
	apiProtectedGroup.POST("/webhooks", middlewareEnforceJsonContentType(), webhookHandler.Create)
	apiProtectedGroup.GET("/webhooks/:id", webhookHandler.Get)
	apiProtectedGroup.PATCH("/webhooks/:id/label", middlewareEnforceJsonContentType(), webhookHandler.UpdateLabel)
	apiProtectedGroup.PATCH("/webhooks/:id/ignore-host", middlewareEnforceJsonContentType(), webhookHandler.UpdateIgnoreHost)
	apiProtectedGroup.PATCH("/webhooks/:id/ignore-host-replacement", middlewareEnforceJsonContentType(), webhookHandler.UpdateIgnoreHostReplacement)
	apiProtectedGroup.DELETE("/webhooks/:id", webhookHandler.Delete)

	apiProtectedGroup.GET("/events", eventHandler.Window)
	apiProtectedGroup.GET("/events/:id", eventHandler.Get)
	apiProtectedGroup.DELETE("/events/:id", eventHandler.Delete)

	apiProtectedGroup.GET("/secrets", secretHandler.GetAll)
	apiProtectedGroup.GET("/secrets/:id", secretHandler.Get)
	apiProtectedGroup.POST("/secrets", middlewareEnforceJsonContentType(), secretHandler.Create)
	apiProtectedGroup.PATCH("/secrets/:id/value", middlewareEnforceJsonContentType(), secretHandler.UpdateValue)
	apiProtectedGroup.DELETE("/secrets/:id", secretHandler.Delete)

	apiProtectedGroup.GET("/constants", constantHandler.GetAll)
	apiProtectedGroup.GET("/constants/:id", constantHandler.Get)
	apiProtectedGroup.POST("/constants", middlewareEnforceJsonContentType(), constantHandler.Create)
	apiProtectedGroup.PATCH("/constants/:id/value", middlewareEnforceJsonContentType(), constantHandler.UpdateValue)
	apiProtectedGroup.DELETE("/constants/:id", constantHandler.Delete)

	apiProtectedGroup.GET("/actions", actionHandler.Paginate)
	apiProtectedGroup.POST("/actions", middlewareEnforceJsonContentType(), actionHandler.Create)
	apiProtectedGroup.GET("/actions/:id", actionHandler.Get)
	apiProtectedGroup.PATCH("/actions/:id/label", middlewareEnforceJsonContentType(), actionHandler.UpdateLabel)
	apiProtectedGroup.PATCH("/actions/:id/match-event", middlewareEnforceJsonContentType(), actionHandler.UpdateMatchEvent)
	apiProtectedGroup.PATCH("/actions/:id/match-host", middlewareEnforceJsonContentType(), actionHandler.UpdateMatchHost)
	apiProtectedGroup.PATCH("/actions/:id/match-application", middlewareEnforceJsonContentType(), actionHandler.UpdateMatchApplication)
	apiProtectedGroup.PATCH("/actions/:id/match-provider", middlewareEnforceJsonContentType(), actionHandler.UpdateMatchProvider)
	apiProtectedGroup.PATCH("/actions/:id/payload", middlewareEnforceJsonContentType(), actionHandler.UpdatePayload)
	apiProtectedGroup.PATCH("/actions/:id/enabled", middlewareEnforceJsonContentType(), actionHandler.UpdateEnabled)
	apiProtectedGroup.DELETE("/actions/:id", actionHandler.Delete)
	apiProtectedGroup.POST("/actions/:id/test", middlewareEnforceJsonContentType(), actionInvocationHandler.Test)

	apiProtectedGroup.GET("/action-invocations", actionInvocationHandler.Paginate)
	apiProtectedGroup.GET("/action-invocations/:id", actionInvocationHandler.Get)
	apiProtectedGroup.DELETE("/action-invocations/:id", actionInvocationHandler.Delete)

	apiProtectedGroup.GET("/filter-presets/:type", filterPresetHandler.GetByType)
	apiProtectedGroup.POST("/filter-presets", middlewareEnforceJsonContentType(), filterPresetHandler.Create)
	apiProtectedGroup.DELETE("/filter-presets/:id", filterPresetHandler.Delete)

	apiProtectedGroup.GET("/comments/:updateId", commentHandler.GetAllByUpdateId)
	apiProtectedGroup.POST("/comments/:updateId", middlewareEnforceJsonContentType(), commentHandler.Create)
	apiProtectedGroup.PATCH("/comments/:id/content", middlewareEnforceJsonContentType(), commentHandler.UpdateContent)
	apiProtectedGroup.DELETE("/comments/:id", commentHandler.Delete)

	apiProtectedGroup.GET("/update-state-definitions", updateStateDefinitionHandler.GetAll)
	apiProtectedGroup.GET("/update-state-definitions/:id", updateStateDefinitionHandler.Get)
	apiProtectedGroup.POST("/update-state-definitions", middlewareEnforceJsonContentType(), updateStateDefinitionHandler.Create)
	apiProtectedGroup.PUT("/update-state-definitions/:id", middlewareEnforceJsonContentType(), updateStateDefinitionHandler.Update)
	apiProtectedGroup.DELETE("/update-state-definitions/:id", updateStateDefinitionHandler.Delete)
	apiProtectedGroup.PATCH("/update-state-definitions/reorder", middlewareEnforceJsonContentType(), updateStateDefinitionHandler.Reorder)

	apiProtectedGroup.GET("/update-state-transitions", updateStateTransitionHandler.GetAll)
	apiProtectedGroup.GET("/update-state-transitions/from/:stateId", updateStateTransitionHandler.GetByFromStateId)
	apiProtectedGroup.POST("/update-state-transitions", middlewareEnforceJsonContentType(), updateStateTransitionHandler.Create)
	apiProtectedGroup.DELETE("/update-state-transitions/:id", updateStateTransitionHandler.Delete)

	// start servers (run in separate goroutines)
	appSrv := s.newServer(appRouter, fmt.Sprintf("%s:%d", cfg.Server.Listen, cfg.Server.Port), cfg.Server.ReadHeaderTimeout)
	prometheusSrv := s.newServer(promRouter, fmt.Sprintf("%s:%d", cfg.Prometheus.Listen, cfg.Prometheus.Port), cfg.Prometheus.ReadHeaderTimeout)

	s.startServer(appSrv, cfg.Server)

	if separatePromServer {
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

	// gin trusts every proxy by default, which makes a forwarding header enough to pose as any client.
	// Nothing is trusted unless the operator names it, so ClientIP falls back to the peer address.
	if err := r.SetTrustedProxies(trustedProxies); err != nil {
		log.Fatal().Err(err).Msg("Could not apply SERVER_TRUSTED_PROXIES")
	}

	for _, m := range middleware {
		r.Use(m)
	}

	r.NoMethod(middlewareGlobalMethodNotAllowed())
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

		// the throttle comes first, so a flood is refused before a body is read, and the route mints a
		// credential, so it carries the same content-type gate as every other body-consuming route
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
