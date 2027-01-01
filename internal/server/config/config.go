package config

import (
	"context"
	"crypto/x509"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	golog "log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"git.myservermanager.com/varakh/upda/internal/server/auth"
	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"git.myservermanager.com/varakh/upda/internal/validate"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	migratepostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/sethvargo/go-envconfig/v2"
	zerologgorm "github.com/skynet2/zerolog-gorm"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const (
	EnvSecret = "SECRET"

	corsOriginAll = "*"

	// only accepted by a browser on a cookie which is Secure, has Path=/ and carries no Domain
	cookieHostPrefix = "__Host-"

	postgresSslModeVerifyCa   = "verify-ca"
	postgresSslModeVerifyFull = "verify-full"
)

// corsOriginRegex mirrors the pattern gin-contrib/cors uses to recognise a regular expression origin
var corsOriginRegex = regexp.MustCompile(`^/(.+)/[gimuy]?$`)

//go:embed migrations_postgres/*.sql
var migrationPostgresFS embed.FS

type Logging struct {
	Encoding              constant.ConfigLogEncoding    `env:"LOGGING_ENCODING,default=console"                   validate:"required,oneof=json console"`
	EncodingColorize      bool                          `env:"LOGGING_ENCODING_COLORIZE,default=false"`
	EncodingErrorKey      string                        `env:"LOGGING_ENCODING_ERROR_KEY,default=error"           validate:"required"`
	EncodingFileKey       string                        `env:"LOGGING_ENCODING_FILE_KEY,default=file"             validate:"required"`
	EncodingFuncKey       string                        `env:"LOGGING_ENCODING_FUNC_KEY,default=func"             validate:"required"`
	EncodingLevelKey      string                        `env:"LOGGING_ENCODING_LEVEL_KEY,default=level"           validate:"required"`
	EncodingMessageKey    string                        `env:"LOGGING_ENCODING_MESSAGE_KEY,default=msg"           validate:"required"`
	EncodingStacktraceKey string                        `env:"LOGGING_ENCODING_STACKTRACE_KEY,default=stacktrace" validate:"required"`
	EncodingTimeEncoder   constant.ConfigLogTimeEncoder `env:"LOGGING_ENCODING_TIME_ENCODER,default=rfc3339"      validate:"required,oneof=epoch epochmillis epochnanos iso8601 rfc3339 rfc3339nano"`
	EncodingTimeKey       string                        `env:"LOGGING_ENCODING_TIME_KEY,default=ts"               validate:"required"`
	Level                 string                        `env:"LOGGING_LEVEL,default=info"                         validate:"required,oneof=trace debug info warn error fatal panic disabled"`
	LevelRequests         string                        `env:"LOGGING_LEVEL_REQUESTS,default=disabled"            validate:"required,oneof=trace debug info warn error fatal panic disabled"`
}

type App struct {
	TimeZone    string `env:"TZ,default=Etc/UTC"        validate:"required"`
	Development bool   `env:"DEVELOPMENT,default=false"`
}

type Secret struct {
	Secret string `env:"SECRET,required" validate:"required"`
}

type Server struct {
	Port              int           `env:"SERVER_PORT,default=8080"               validate:"gte=1"`
	Listen            string        `env:"SERVER_LISTEN,default=127.0.0.1"`
	BasePath          string        `env:"SERVER_BASE_PATH,default=/"             validate:"required"`
	TlsEnabled        bool          `env:"SERVER_TLS_ENABLED,default=false"`
	TlsCertPath       string        `env:"SERVER_TLS_CERT_PATH"`
	TlsKeyPath        string        `env:"SERVER_TLS_KEY_PATH"`
	Timeout           time.Duration `env:"SERVER_TIMEOUT,default=10s"             validate:"gte=0"`
	ReadHeaderTimeout time.Duration `env:"SERVER_READ_HEADER_TIMEOUT,default=30s" validate:"gte=0"`
	TrustedProxies    []string      `env:"SERVER_TRUSTED_PROXIES"`
}

type Cors struct {
	AllowCredentials bool     `env:"CORS_ALLOW_CREDENTIALS,default=true"`
	AllowOrigins     []string `env:"CORS_ALLOW_ORIGINS,default=*"`
	AllowMethods     []string `env:"CORS_ALLOW_METHODS,default=HEAD,GET,POST,PUT,PATCH,DELETE,OPTIONS"`
	AllowHeaders     []string `env:"CORS_ALLOW_HEADERS,default=Authorization,Content-Type"`
	ExposeHeaders    []string `env:"CORS_EXPOSE_HEADERS,default=*"`
}

type Database struct {
	Type                  constant.ConfigDatabaseType `env:"DB_TYPE,default=postgres"                 validate:"required,oneof=postgres"`
	MigrationEnabled      bool                        `env:"DB_MIGRATION_ENABLED,default=true"`
	PostgresHost          string                      `env:"DB_POSTGRES_HOST,default=localhost"       validate:"required_if=Type postgres"`
	PostgresPort          int                         `env:"DB_POSTGRES_PORT,default=5432"            validate:"required_if=Type postgres"`
	PostgresName          string                      `env:"DB_POSTGRES_NAME"                         validate:"required_if=Type postgres"`
	PostgresTimeZone      string                      `env:"DB_POSTGRES_TZ,default=Etc/UTC"           validate:"required_if=Type postgres"`
	PostgresUser          string                      `env:"DB_POSTGRES_USER"                         validate:"required_if=Type postgres"`
	PostgresPassword      string                      `env:"DB_POSTGRES_PASSWORD"                     validate:"required_if=Type postgres"`
	PostgresSslMode       string                      `env:"DB_POSTGRES_SSL_MODE,default=prefer"      validate:"required_if=Type postgres,oneof=disable allow prefer require verify-ca verify-full"`
	PostgresSslRootCert   string                      `env:"DB_POSTGRES_SSL_ROOT_CERT"`
	PostgresSlowThreshold time.Duration               `env:"DB_POSTGRES_SLOW_THRESHOLD,default=500ms" validate:"gte=0"`
}

type Webinterface struct {
	Enabled       bool   `env:"WEB_INTERFACE_ENABLED,default=true"`
	ApiUrl        string `env:"WEB_INTERFACE_API_URL,default=http://localhost:8080/api/" validate:"required_if=Enabled true"`
	Title         string `env:"WEB_INTERFACE_TITLE,default=upda"                         validate:"required_if=Enabled true"`
	FooterEnabled bool   `env:"WEB_INTERFACE_FOOTER_ENABLED,default=true"`
}

type WebinterfaceCacheControl struct {
	Enabled              bool           `env:"WEB_INTERFACE_CC_ENABLED,default=true"`
	MustRevalidate       bool           `env:"WEB_INTERFACE_CC_MUST_REVALIDATE,default=true"`
	NoCache              bool           `env:"WEB_INTERFACE_CC_NO_CACHE,default=false"`
	NoStore              bool           `env:"WEB_INTERFACE_CC_NO_STORE,default=false"`
	NoTransform          bool           `env:"WEB_INTERFACE_CC_NO_TRANSFORM,default=false"`
	Public               bool           `env:"WEB_INTERFACE_CC_PUBLIC,default=true"`
	Private              bool           `env:"WEB_INTERFACE_CC_PRIVATE,default=false"`
	ProxyRevalidate      bool           `env:"WEB_INTERFACE_CC_PROXY_REVALIDATE,default=true"`
	MaxAge               *time.Duration `env:"WEB_INTERFACE_CC_MAX_AGE,noinit,default=48h"`
	SMaxAge              *time.Duration `env:"WEB_INTERFACE_CC_SMAX_AGE,noinit"`
	Immutable            bool           `env:"WEB_INTERFACE_CC_IMMUTABLE,default=false"`
	StaleWhileRevalidate *time.Duration `env:"WEB_INTERFACE_CC_STALE_WHILE_REVALIDATE,noinit"`
	StaleIfError         *time.Duration `env:"WEB_INTERFACE_CC_STALE_IF_ERROR,noinit"`
}

// defaultCspValue is the CSP directive string applied when WEB_INTERFACE_SH_CSP_ENABLED is true
// and WEB_INTERFACE_SH_CSP_VALUE is not overridden. Suitable for a single-origin Vite/React SPA.
const defaultCspValue = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; font-src 'self'; object-src 'none'; frame-ancestors 'none'; frame-src 'self'"

// defaultCsp lets the web interface reach the identity provider, which it talks to directly with AUTH_TYPE=oidc:
// discovery and token requests need connect-src, silent renew without a refresh token an iframe
func defaultCsp(c *Auth) string {
	issuer, err := url.Parse(c.OidcIssuerUrl)
	if c.Type != constant.ConfigAuthTypeOidc || err != nil || issuer.Host == "" {
		return defaultCspValue
	}

	origin := issuer.Scheme + "://" + issuer.Host
	return strings.NewReplacer(
		"connect-src 'self'", "connect-src 'self' "+origin,
		"frame-src 'self'", "frame-src 'self' "+origin,
	).Replace(defaultCspValue)
}

type WebinterfaceSecurityHeaders struct {
	CspEnabled            bool          `env:"WEB_INTERFACE_SH_CSP_ENABLED,default=false"`
	CspValue              string        `env:"WEB_INTERFACE_SH_CSP_VALUE"`
	HstsEnabled           bool          `env:"WEB_INTERFACE_SH_HSTS_ENABLED,default=false"`
	HstsMaxAge            time.Duration `env:"WEB_INTERFACE_SH_HSTS_MAX_AGE,default=8760h"`
	HstsIncludeSubDomains bool          `env:"WEB_INTERFACE_SH_HSTS_INCLUDE_SUB_DOMAINS,default=false"`
	HstsPreload           bool          `env:"WEB_INTERFACE_SH_HSTS_PRELOAD,default=false"`
}

type Auth struct {
	Type                   constant.ConfigAuthType            `env:"AUTH_TYPE,default=session"                            validate:"required,oneof=session oidc"`
	SessionSecret          string                             `env:"AUTH_SESSION_SECRET"                                  validate:"required_if=Type session"`
	SessionProvider        constant.ConfigAuthSessionProvider `env:"AUTH_SESSION_PROVIDER,default=single"                 validate:"required_if=Type session,oneof=single credentials"`
	SessionUser            string                             `env:"AUTH_SESSION_USER"                                    validate:"required_if=Type session SessionProvider single"`
	SessionPassword        string                             `env:"AUTH_SESSION_PASSWORD"                                validate:"required_if=Type session SessionProvider single"`
	SessionCredentials     map[string]string                  `env:"AUTH_SESSION_CREDENTIALS,separator=|,delimiter=;"     validate:"required_if=Type session SessionProvider credentials,dive,keys,required,endkeys,required"`
	SessionCleanupEnabled  bool                               `env:"AUTH_SESSION_CLEANUP_ENABLED,default=true"`
	LoginLimitEnabled      bool                               `env:"AUTH_LOGIN_LIMIT_ENABLED,default=true"`
	LoginMaxFailures       int                                `env:"AUTH_LOGIN_MAX_FAILURES,default=5"                    validate:"required_if=LoginLimitEnabled true,gte=1"`
	LoginFailureWindow     time.Duration                      `env:"AUTH_LOGIN_FAILURE_WINDOW,default=1m"                 validate:"required_if=LoginLimitEnabled true,gt=0"`
	LoginMaxClients        int                                `env:"AUTH_LOGIN_MAX_CLIENTS,default=10000"                 validate:"required_if=LoginLimitEnabled true,gte=1"`
	SessionCleanupInterval time.Duration                      `env:"AUTH_SESSION_CLEANUP_INTERVAL,default=1h"             validate:"required_if=Type session,gte=0"`
	SessionCookieMaxAge    time.Duration                      `env:"AUTH_SESSION_COOKIE_MAX_AGE,default=8h"               validate:"required_if=Type session"`
	SessionCookieName      string                             `env:"AUTH_SESSION_COOKIE_NAME,default=__Host-UPDA_SESSION" validate:"required_if=Type session"`
	// if set to non-blank, subdomains send it
	SessionCookieDomain *string `env:"AUTH_SESSION_COOKIE_DOMAIN"`
	// cookie's scope (/ meaning when browser adds it automatically)
	SessionCookiePath string `env:"AUTH_SESSION_COOKIE_PATH,default=/" validate:"required_if=Type session"`
	// true means JavaScript cannot access it (recommended)
	SessionCookieHttpOnly bool `env:"AUTH_SESSION_COOKIE_HTTP_ONLY,default=true"`
	// true means SSL is required, otherwise cookie is not sent
	SessionCookieSecure bool `env:"AUTH_SESSION_COOKIE_SECURE,default=true"`
	// force mode when browser stores (recommended is strict)
	SessionCookieSameSite     constant.ConfigAuthSessionSameSite `env:"AUTH_SESSION_COOKIE_SAME_SITE,default=strict" validate:"required_if=Type session,oneof=lax strict"`
	SessionCookieSameSiteMode http.SameSite

	OidcIssuerUrl string `env:"AUTH_OIDC_ISSUER_URL" validate:"required_if=Type oidc,omitempty,url"`
	OidcClientId  string `env:"AUTH_OIDC_CLIENT_ID"  validate:"required_if=Type oidc"`
	// expected in the aud claim of access tokens, falls back to AUTH_OIDC_CLIENT_ID
	OidcAudience      string `env:"AUTH_OIDC_AUDIENCE"`
	OidcScopes        string `env:"AUTH_OIDC_SCOPES,default=openid profile email"       validate:"required_if=Type oidc"`
	OidcUsernameClaim string `env:"AUTH_OIDC_USERNAME_CLAIM,default=preferred_username" validate:"required_if=Type oidc"`
	// a dotted path is followed into nested claims, e.g. resource_access.upda.roles
	OidcRolesClaim   string `env:"AUTH_OIDC_ROLES_CLAIM,default=groups"          validate:"required_if=Type oidc"`
	OidcRoleViewer   string `env:"AUTH_OIDC_ROLE_VIEWER,default=upda-viewer"     validate:"required_if=Type oidc"`
	OidcRoleOperator string `env:"AUTH_OIDC_ROLE_OPERATOR,default=upda-operator" validate:"required_if=Type oidc"`
	OidcRoleAdmin    string `env:"AUTH_OIDC_ROLE_ADMIN,default=upda-admin"       validate:"required_if=Type oidc"`
}

type Task struct {
	EventCleanStaleEnabled  bool          `env:"TASK_EVENT_CLEAN_STALE_ENABLED,default=false"`
	EventCleanStaleInterval time.Duration `env:"TASK_EVENT_CLEAN_STALE_INTERVAL,default=8h"   validate:"required_if=EventCleanStaleEnabled true,gt=0"`
	EventCleanStaleMaxAge   time.Duration `env:"TASK_EVENT_CLEAN_STALE_MAX_AGE,default=2190h" validate:"required_if=EventCleanStaleEnabled true,gt=0"`

	UpdateCleanStaleEnabled  bool          `env:"TASK_UPDATE_CLEAN_STALE_ENABLED,default=false"`
	UpdateCleanStaleInterval time.Duration `env:"TASK_UPDATE_CLEAN_STALE_INTERVAL,default=8h"   validate:"required_if=UpdateCleanStaleEnabled true,gt=0"`
	UpdateCleanStaleMaxAge   time.Duration `env:"TASK_UPDATE_CLEAN_STALE_MAX_AGE,default=720h"  validate:"required_if=UpdateCleanStaleEnabled true,gt=0"`

	ActionsEnqueueEnabled   bool          `env:"TASK_ACTIONS_ENQUEUE_ENABLED,default=true"`
	ActionsEnqueueInterval  time.Duration `env:"TASK_ACTIONS_ENQUEUE_INTERVAL,default=10s" validate:"required_if=ActionsEnqueueEnabled true,gt=0"`
	ActionsEnqueueBatchSize int           `env:"TASK_ACTIONS_ENQUEUE_BATCH_SIZE,default=1" validate:"required_if=ActionsEnqueueEnabled true,numeric,gte=1"`

	ActionsInvokeEnabled    bool          `env:"TASK_ACTIONS_INVOKE_ENABLED,default=true"`
	ActionsInvokeInterval   time.Duration `env:"TASK_ACTIONS_INVOKE_INTERVAL,default=10s"  validate:"required_if=ActionsInvokeEnabled true,gt=0"`
	ActionsInvokeBatchSize  int           `env:"TASK_ACTIONS_INVOKE_BATCH_SIZE,default=1"  validate:"required_if=ActionsInvokeEnabled true,numeric,gte=1"`
	ActionsInvokeMaxRetries int           `env:"TASK_ACTIONS_INVOKE_MAX_RETRIES,default=3" validate:"required_if=ActionsInvokeEnabled true,numeric,gte=1"`

	ActionsCleanStaleEnabled  bool          `env:"TASK_ACTIONS_CLEAN_STALE_ENABLED,default=true"`
	ActionsCleanStaleInterval time.Duration `env:"TASK_ACTIONS_CLEAN_STALE_INTERVAL,default=12h" validate:"required_if=ActionsCleanStaleEnabled true,gt=0"`
	ActionsCleanStaleMaxAge   time.Duration `env:"TASK_ACTIONS_CLEAN_STALE_MAX_AGE,default=720h" validate:"required_if=ActionsCleanStaleEnabled true,gt=0"`
}

type Lock struct {
	RedisEnabled        bool          `env:"LOCK_REDIS_ENABLED,default=false"`
	RedisHost           string        `env:"LOCK_REDIS_HOST,default=localhost"        validate:"required_if=RedisEnabled true"`
	RedisPort           int           `env:"LOCK_REDIS_PORT,default=6379"             validate:"required_if=RedisEnabled true,numeric,gte=1"`
	RedisDbName         int           `env:"LOCK_REDIS_DB_NAME,default=0"             validate:"numeric,gte=0"`
	RedisUsername       string        `env:"LOCK_REDIS_USERNAME"`
	RedisPassword       string        `env:"LOCK_REDIS_PASSWORD"`
	RedisTlsEnabled     bool          `env:"LOCK_REDIS_TLS_ENABLED,default=false"`
	RedisTlsRootCert    string        `env:"LOCK_REDIS_TLS_ROOT_CERT"`
	RedisTaskTries      int           `env:"LOCK_REDIS_TASK_LOCK_TRIES,default=1"     validate:"required_if=RedisEnabled true,numeric,gte=1"`
	RedisTaskLockAtMost time.Duration `env:"LOCK_REDIS_TASK_LOCK_AT_MOST,default=30s" validate:"required_if=RedisEnabled true,gte=0"`
	RedisTaskRetryDelay time.Duration `env:"LOCK_REDIS_TASK_RETRY_DELAY,default=5s"   validate:"required_if=RedisEnabled true,gte=0"`
}

type Webhook struct {
	TokenLength int   `env:"WEBHOOKS_TOKEN_LENGTH,default=32"       validate:"required,numeric,gte=4"`
	MaxBodySize int64 `env:"WEBHOOKS_MAX_BODY_SIZE,default=1048576" validate:"required,gte=1"`
}

type Mcp struct {
	Enabled bool `env:"MCP_ENABLED,default=false"`
}

type Prometheus struct {
	Enabled           bool          `env:"PROMETHEUS_ENABLED,default=false"`
	Port              int           `env:"PROMETHEUS_PORT,default=9090"               validate:"required_if=Enabled true,gte=1"`
	Listen            string        `env:"PROMETHEUS_LISTEN,default=127.0.0.1"`
	ReadHeaderTimeout time.Duration `env:"PROMETHEUS_READ_HEADER_TIMEOUT,default=30s" validate:"gte=0"`
}

type Configuration struct {
	App                         *App
	Auth                        *Auth
	Cors                        *Cors
	Database                    *Database
	Lock                        *Lock
	Logging                     *Logging
	Mcp                         *Mcp
	Prometheus                  *Prometheus
	Secret                      *Secret
	Server                      *Server
	Task                        *Task
	Webhook                     *Webhook
	Webinterface                *Webinterface
	WebinterfaceCacheControl    *WebinterfaceCacheControl
	WebinterfaceSecurityHeaders *WebinterfaceSecurityHeaders
}

func LoadFromEnvironment(ctx context.Context) (*Configuration, *gorm.DB) {
	var err error

	// bootstrap logging (configured independently and required before any other action)
	var lc Logging
	if err = envconfig.Process(ctx, &lc); err != nil {
		golog.Fatalf("Cannot load logging configuration from environment. Reason: %v", err)
	}
	if err = validate.ValidOrError(lc); err != nil {
		golog.Fatalf("Cannot validate logging configuration. Reason: %s", err)
	}

	configureLogger(&lc)

	// load configuration and validate from environment
	var c Configuration
	if err = envconfig.Process(ctx, &c); err != nil {
		log.Fatal().Err(err).Msg("Cannot load configuration from environment")
	}
	if err = validate.ValidOrError(c); err != nil {
		log.Fatal().Err(err).Msg("Cannot validate configuration")
	}

	if err = validateSecret(c.Secret); err != nil {
		log.Fatal().Err(err).Msg("Cannot validate secret configuration")
	}

	if err = validateServer(c.Server); err != nil {
		log.Fatal().Err(err).Msg("Cannot validate server configuration")
	}

	if c.Prometheus.Enabled && c.Prometheus.Port == c.Server.Port {
		log.Fatal().Msgf("PROMETHEUS_PORT must differ from SERVER_PORT, both are %d", c.Server.Port)
	}

	if err = validateCors(c.Cors); err != nil {
		log.Fatal().Err(err).Msg("Cannot validate CORS configuration")
	}

	if err = validateAuth(c.Auth); err != nil {
		log.Fatal().Err(err).Msg("Cannot validate authentication configuration")
	}

	if err = validateDatabase(c.Database); err != nil {
		log.Fatal().Err(err).Msg("Cannot validate database configuration")
	}

	if err = validateLock(c.Lock); err != nil {
		log.Fatal().Err(err).Msg("Cannot validate lock configuration")
	}

	var db *gorm.DB
	var migrationDriver database.Driver
	var migrationDatabaseName string
	var migrationFS source.Driver

	log.Info().Msgf("Using database type '%s'", c.Database.Type)

	if constant.ConfigDatabaseTypePostgres == c.Database.Type {
		migrationDatabaseName = c.Database.PostgresName

		dsn := postgresDsn(c.Database)

		gormLog := zerologgorm.NewLogger(
			zerologgorm.WithDefaultLogLevel(zerolog.DebugLevel),
			zerologgorm.WithSlowThreshold(c.Database.PostgresSlowThreshold),
			zerologgorm.WithLogParams(),
			zerologgorm.WithIgnoreNotFoundError(),
		)

		if db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: gormLog, TranslateError: true}); err != nil {
			log.Fatal().Err(err).Msg("Could not setup database")
		}

		var sqlDb *sql.DB
		if sqlDb, err = db.DB(); err != nil {
			log.Fatal().Err(err).Msg("Could not retrieve database")
		}

		if err = sqlDb.PingContext(ctx); err != nil {
			log.Fatal().Err(err).Msg("Could not connect to database")
		}

		if migrationDriver, err = migratepostgres.WithInstance(sqlDb, &migratepostgres.Config{}); err != nil {
			log.Fatal().Err(err).Msg("Could not create migration driver")
		}

		if migrationFS, err = iofs.New(migrationPostgresFS, "migrations_postgres"); err != nil {
			log.Fatal().Err(err).Msg("Could not create migration source")
		}
	}

	if db == nil {
		log.Fatal().Msg("Could not setup database")
	}

	if !c.Database.MigrationEnabled {
		log.Warn().Msg("Database schema migration is disabled and not executed automatically. Make sure to run them manually, otherwise the application might misbehave. You can safely ignore this warning if application is started in high availability mode and you're sure necessary database schema already exists.")
	} else {
		var migrator *migrate.Migrate
		if migrator, err = migrate.NewWithInstance("iofs", migrationFS, migrationDatabaseName, migrationDriver); err != nil {
			log.Fatal().Err(err).Msg("Could not create database migration instance")
		}

		var migrationVersion uint
		var migrationVersionDirty bool
		if migrationVersion, migrationVersionDirty, err = migrator.Version(); err != nil {
			if errors.Is(err, migrate.ErrNilVersion) {
				log.Info().Msg("Database migration schema is uninitialized")
			} else {
				log.Fatal().Err(err).Msg("Could not retrieve database migration version")
			}
		} else {
			log.Info().Msgf("Previous database migration version is '%d' (dirty '%v')", migrationVersion, migrationVersionDirty)
		}

		log.Info().Msg("Applying necessary database migration steps...")
		if err = migrator.Up(); err != nil {
			if errors.Is(err, migrate.ErrNoChange) {
				log.Info().Msg("No database schema changes detected")
			} else {
				log.Fatal().Err(err).Msg("Could not migrate database schema")
			}
		}

		log.Info().Msg("Applied all necessary database migration steps successfully")
	}

	// custom defaults and validation
	c.Auth.SessionCookieSameSiteMode = convertSessionCookieSameSite(c.Auth.SessionCookieSameSite)

	if c.WebinterfaceSecurityHeaders.CspValue == "" {
		c.WebinterfaceSecurityHeaders.CspValue = defaultCsp(c.Auth)
	}

	log.Info().Msgf("Configuration: App %+v", c.App)
	log.Info().Msg("Configuration: Auth ***REDACTED***")
	log.Info().Msgf("Configuration: Cors %+v", c.Cors)
	log.Info().Msg("Configuration: Database ***REDACTED***")
	log.Info().Msg("Configuration: Lock ***REDACTED***")
	log.Info().Msgf("Configuration: Logging %+v", lc)
	log.Info().Msgf("Configuration: Mcp %+v", c.Mcp)
	log.Info().Msgf("Configuration: Prometheus %+v", c.Prometheus)
	log.Info().Msg("Configuration: Secret ***REDACTED***")
	log.Info().Msgf("Configuration: Server %+v", c.Server)
	log.Info().Msgf("Configuration: Task %+v", c.Task)
	log.Info().Msgf("Configuration: Webhook %+v", c.Webhook)
	log.Info().Msgf("Configuration: Webinterface %+v", c.Webinterface)
	log.Info().Msgf("Configuration: WebinterfaceCacheControl %+v", c.WebinterfaceCacheControl)
	log.Info().Msgf("Configuration: WebinterfaceSecurityHeaders %+v", c.WebinterfaceSecurityHeaders)

	return &c, db
}

func validateServer(c *Server) error {
	if _, err := auth.ParseTrustedProxies(c.TrustedProxies); err != nil {
		return fmt.Errorf("SERVER_TRUSTED_PROXIES '%s' cannot be parsed: %w", strings.Join(c.TrustedProxies, ","), err)
	}

	return nil
}

func validateAuth(c *Auth) error {
	if !strings.HasPrefix(c.SessionCookieName, cookieHostPrefix) {
		return nil
	}

	if !c.SessionCookieSecure {
		return fmt.Errorf("a session cookie named with the '%s' prefix requires AUTH_SESSION_COOKIE_SECURE=true", cookieHostPrefix)
	}

	if c.SessionCookiePath != "/" {
		return fmt.Errorf("a session cookie named with the '%s' prefix requires AUTH_SESSION_COOKIE_PATH=/", cookieHostPrefix)
	}

	if c.SessionCookieDomain != nil && *c.SessionCookieDomain != "" {
		return fmt.Errorf("a session cookie named with the '%s' prefix cannot be combined with AUTH_SESSION_COOKIE_DOMAIN", cookieHostPrefix)
	}

	return nil
}

func validateCertificateFile(env string, path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("%s %q cannot be read: %w", env, path, err)
	}
	if info.IsDir() {
		return fmt.Errorf("%s %q is a directory, expected a PEM encoded certificate file", env, path)
	}

	raw, err := os.ReadFile(path) //nolint:gosec // the path is operator configuration
	if err != nil {
		return fmt.Errorf("%s %q cannot be read: %w", env, path, err)
	}
	if !x509.NewCertPool().AppendCertsFromPEM(raw) {
		return fmt.Errorf("%s %q carries no PEM encoded certificate", env, path)
	}

	return nil
}

// validateSecret fails at startup on a key AES cannot use, instead of on the first encrypted write
func validateSecret(c *Secret) error {
	switch len(c.Secret) {
	case 16, 24, 32:
		return nil
	default:
		return fmt.Errorf("%s must be 16, 24 or 32 bytes long, got %d", EnvSecret, len(c.Secret))
	}
}

func validateLock(c *Lock) error {
	if c.RedisTlsRootCert == "" {
		return nil
	}

	if !c.RedisTlsEnabled {
		return errors.New("LOCK_REDIS_TLS_ROOT_CERT is only consulted with LOCK_REDIS_TLS_ENABLED=true")
	}

	return validateCertificateFile("LOCK_REDIS_TLS_ROOT_CERT", c.RedisTlsRootCert)
}

func validateDatabase(c *Database) error {
	if constant.ConfigDatabaseTypePostgres != c.Type {
		return nil
	}

	// the time zone is the one DSN value which cannot be quoted, and the driver resolves it with LoadLocation
	if _, err := time.LoadLocation(c.PostgresTimeZone); err != nil {
		return fmt.Errorf("DB_POSTGRES_TZ %q is not a known time zone: %w", c.PostgresTimeZone, err)
	}

	if c.PostgresSslRootCert == "" {
		return nil
	}

	if c.PostgresSslMode != postgresSslModeVerifyCa && c.PostgresSslMode != postgresSslModeVerifyFull {
		return fmt.Errorf("DB_POSTGRES_SSL_ROOT_CERT is only consulted with DB_POSTGRES_SSL_MODE %q or %q, not %q", postgresSslModeVerifyCa, postgresSslModeVerifyFull, c.PostgresSslMode)
	}

	return validateCertificateFile("DB_POSTGRES_SSL_ROOT_CERT", c.PostgresSslRootCert)
}

func quotePostgresDsnValue(value string) string {
	escaped := strings.ReplaceAll(value, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `'`, `\'`)

	return `'` + escaped + `'`
}

func postgresDsn(c *Database) string {
	settings := []string{
		"host=" + quotePostgresDsnValue(c.PostgresHost),
		"port=" + strconv.Itoa(c.PostgresPort),
		"user=" + quotePostgresDsnValue(c.PostgresUser),
		"password=" + quotePostgresDsnValue(c.PostgresPassword),
		"dbname=" + quotePostgresDsnValue(c.PostgresName),
		"sslmode=" + quotePostgresDsnValue(c.PostgresSslMode),
	}

	if c.PostgresSslRootCert != "" {
		settings = append(settings, "sslrootcert="+quotePostgresDsnValue(c.PostgresSslRootCert))
	}

	return strings.Join(append(settings, "TimeZone="+c.PostgresTimeZone), " ")
}

func validateCors(c *Cors) error {
	if len(c.AllowOrigins) == 0 {
		return errors.New("CORS_ALLOW_ORIGINS has to list at least one origin")
	}

	for _, origin := range c.AllowOrigins {
		if origin == corsOriginAll {
			if len(c.AllowOrigins) > 1 {
				return fmt.Errorf("'%s' in CORS_ALLOW_ORIGINS allows every origin and cannot be combined with other entries", corsOriginAll)
			}
			continue
		}

		if strings.Contains(origin, corsOriginAll) {
			return fmt.Errorf("origin '%s' in CORS_ALLOW_ORIGINS matches nothing because wildcard origins are not supported, list every origin in full", origin)
		}

		if corsOriginRegex.MatchString(origin) {
			return fmt.Errorf("origin '%s' in CORS_ALLOW_ORIGINS is a regular expression and is matched unanchored, so it also matches any origin merely containing it, list every origin in full", origin)
		}

		if !strings.HasPrefix(origin, "http://") && !strings.HasPrefix(origin, "https://") {
			return fmt.Errorf("origin '%s' in CORS_ALLOW_ORIGINS carries no scheme, every entry has to start with 'http://' or 'https://'", origin)
		}
	}

	return nil
}

func configureLogger(cfg *Logging) {
	var level zerolog.Level
	var err error
	if level, err = zerolog.ParseLevel(cfg.Level); err != nil {
		golog.Fatalf("Cannot parse logging level: %v", err)
	}
	zerolog.SetGlobalLevel(level)

	zerolog.CallerFieldName = cfg.EncodingFuncKey
	zerolog.ErrorFieldName = cfg.EncodingErrorKey
	zerolog.ErrorStackFieldName = cfg.EncodingStacktraceKey
	zerolog.LevelFieldName = cfg.EncodingLevelKey
	zerolog.MessageFieldName = cfg.EncodingMessageKey
	zerolog.TimestampFieldName = cfg.EncodingTimeKey

	var timeEncoders = map[constant.ConfigLogTimeEncoder]string{
		constant.ConfigLogTimeEncoderEpoch:       zerolog.TimeFormatUnix,
		constant.ConfigLogTimeEncoderEpochmillis: zerolog.TimeFormatUnixMs,
		constant.ConfigLogTimeEncoderEpochnanos:  zerolog.TimeFormatUnixNano,
		constant.ConfigLogTimeEncoderIso8601:     "2006-01-02T15:04:05-0700",
		constant.ConfigLogTimeEncoderRfc3339:     time.RFC3339,
		constant.ConfigLogTimeEncoderRfc3339nano: time.RFC3339Nano,
	}
	if enc, ok := timeEncoders[cfg.EncodingTimeEncoder]; ok {
		zerolog.TimeFieldFormat = enc
	}

	if constant.ConfigLogEncodingJson == cfg.Encoding {
		log.Logger = zerolog.New(os.Stdout).With().Timestamp().Caller().Logger()
	} else {
		log.Logger = zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: zerolog.TimeFieldFormat, NoColor: !cfg.EncodingColorize}).With().Timestamp().Caller().Logger()
	}

	// log.Ctx on a context without a logger is disabled otherwise and drops the line
	zerolog.DefaultContextLogger = &log.Logger
}

func convertSessionCookieSameSite(site constant.ConfigAuthSessionSameSite) http.SameSite {
	switch site {
	case constant.ConfigAuthSessionSameSiteLax:
		return http.SameSiteLaxMode
	case constant.ConfigAuthSessionSameSiteStrict:
		return http.SameSiteStrictMode
	default:
		return http.SameSiteDefaultMode
	}
}
