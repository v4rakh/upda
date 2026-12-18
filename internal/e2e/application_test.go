package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"git.myservermanager.com/varakh/upda/api"
	"git.myservermanager.com/varakh/upda/internal/meta"
	"git.myservermanager.com/varakh/upda/internal/str"
	"github.com/moby/moby/api/types/network"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"io"
	"net/http"
	"os"
	"testing"
	"time"
)

const (
	envTestDir    = "TEST_DIR"
	envTestBinary = "TEST_BINARY"

	appHost = "localhost"

	appStartupReadyTimeout  = 10 * time.Second
	appStartupRetryInterval = 500 * time.Millisecond
	appStopTimeout          = 10 * time.Second

	containerStartupTimeout = 20 * time.Second
	containerLogTimeout     = 10 * time.Second

	postgresContainerName = "db"
	postgresPort          = "5432"
	postgresImage         = "postgres:17-alpine"
	postgresUser          = "upda"
	postgresPass          = "upda"
	postgresDb            = "upda"
)

func TestMain(m *testing.M) {
	_ = os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
	os.Exit(m.Run())
}

func createDatabaseContainer(ctx context.Context, t *testing.T) testcontainers.Container {
	t.Helper()

	req := testcontainers.ContainerRequest{
		Image:          postgresImage,
		ExposedPorts:   []string{postgresPort},
		LogConsumerCfg: newContainerVerboseLogConsumerConfig(postgresContainerName, containerLogTimeout),
		Env: map[string]string{
			"POSTGRES_USER":     postgresUser,
			"POSTGRES_PASSWORD": postgresPass,
			"POSTGRES_DB":       postgresDb,
		},
		WaitingFor: wait.ForAll(
			wait.ForLog("database system is ready to accept connections").WithStartupTimeout(containerStartupTimeout),
			// pgx is the driver the gorm import registers
			wait.ForSQL("5432/tcp", "pgx",
				func(host string, port network.Port) string {
					strippedPort := stripPortSuffix(port.Port())
					return fmt.Sprintf(
						"postgres://%s:%s@%s:%s/%s?sslmode=disable",
						postgresUser, postgresPass, host, strippedPort, postgresDb,
					)
				},
			).WithStartupTimeout(containerStartupTimeout),
		),
	}

	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("failed to start database container: %v", err)
	}

	return c
}

func TestApplication(t *testing.T) {
	ctx := context.Background()
	var err error

	// test prerequisites
	testBinaryPath := os.Getenv(envTestBinary)
	if testBinaryPath == "" {
		t.Skipf("'%s' environment not set", envTestBinary)
	}
	coverageDir := os.Getenv(envTestDir)
	if coverageDir == "" {
		t.Skipf("'%s' environment not set", envTestDir)
	}
	if _, err := os.Stat(testBinaryPath); os.IsNotExist(err) {
		t.Skipf("test binary not found at '%s'", testBinaryPath)
	}

	// setup prerequisites
	dbContainer := createDatabaseContainer(ctx, t)
	defer func() {
		if err := dbContainer.Terminate(ctx); err != nil {
			t.Fatalf("failed to terminate database container: %v", err)
		}
	}()
	dbMappedHost, err := dbContainer.Host(ctx)
	if err != nil {
		t.Fatalf("failed to get database container host: %v", err)
	}
	dbMappedPort, err := dbContainer.MappedPort(ctx, postgresPort)
	if err != nil {
		t.Fatalf("failed to get database container mapped port: %v", err)
	}
	t.Logf("Using database container '%s:%s'", dbMappedHost, dbMappedPort.Port())

	// setup actual application, with two users so that ownership rules can be exercised
	alicePass, _ := str.GenerateSecureRandomString(12)
	bobPass, _ := str.GenerateSecureRandomString(12)
	secret, _ := str.GenerateSecureRandomString(32)
	sessionSecret, _ := str.GenerateSecureRandomString(16)

	traces := newOTLPReceiver(t)

	appPort := randomUserPort()
	appURL := fmt.Sprintf("http://%s:%d", appHost, appPort)
	metricsPort := randomUserPort()
	for metricsPort == appPort {
		metricsPort = randomUserPort()
	}
	checkReadyFn := testAppHTTPReadyCheck(fmt.Sprintf("%s/api/v1/health", appURL), http.StatusOK)

	app := newTestBinaryApplication(
		meta.Name,
		testBinaryPath,
		[]string{
			fmt.Sprintf("GOCOVERDIR=%s", coverageDir),
			fmt.Sprintf("SERVER_PORT=%d", appPort),
			fmt.Sprintf("DB_POSTGRES_HOST=%s", dbMappedHost),
			fmt.Sprintf("DB_POSTGRES_PORT=%s", dbMappedPort.Port()),
			fmt.Sprintf("DB_POSTGRES_USER=%s", postgresUser),
			fmt.Sprintf("DB_POSTGRES_PASSWORD=%s", postgresPass),
			fmt.Sprintf("DB_POSTGRES_NAME=%s", postgresDb),
			"AUTH_SESSION_PROVIDER=credentials",
			fmt.Sprintf("AUTH_SESSION_CREDENTIALS=alice|%s;bob|%s", alicePass, bobPass),
			fmt.Sprintf("AUTH_SESSION_SECRET=%s", sessionSecret),
			fmt.Sprintf("SECRET=%s", secret),
			"WEB_INTERFACE_ENABLED=true",
			"MCP_ENABLED=true",
			fmt.Sprintf("WEB_INTERFACE_API_URL=%s/api/", appURL),
			"PROMETHEUS_ENABLED=true",
			fmt.Sprintf("PROMETHEUS_PORT=%d", metricsPort),
			"LOGGING_LEVEL=debug",
			"LOGGING_LEVEL_REQUESTS=debug",
			"LOGGING_ENCODING=console",
			fmt.Sprintf("OTEL_EXPORTER_OTLP_ENDPOINT=%s", traces.URL),
			"OTEL_BSP_SCHEDULE_DELAY=100",
			// the binary is built with -race: stop at the first race, and exit without the default one second delay
			"GORACE=halt_on_error=1 atexit_sleep_ms=0",
			// the action pipeline is polled, so short intervals keep the tests quick
			"TASK_ACTIONS_ENQUEUE_INTERVAL=500ms",
			"TASK_ACTIONS_INVOKE_INTERVAL=500ms",
			"TASK_ACTIONS_ENQUEUE_BATCH_SIZE=100",
			"TASK_ACTIONS_INVOKE_BATCH_SIZE=100",
			fmt.Sprintf("TASK_ACTIONS_INVOKE_MAX_RETRIES=%d", e2eMaxRetries),
		},
		checkReadyFn,
		"server",
		"serve",
	)
	if err = app.Start(appStartupReadyTimeout, appStartupRetryInterval, t); err != nil {
		t.Fatalf("failed to start application: %v", err)
	}
	defer func(app testAppSpawner) {
		if errStop := app.Stop(appStopTimeout); errStop != nil {
			t.Errorf("application did not stop cleanly: %v", errStop)
		}
	}(app)

	t.Run("info", func(t *testing.T) {
		resp, err := http.Get(fmt.Sprintf("%s/api/v1/info", appURL))
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		i := &api.InfoResponse{}
		require.NoError(t, json.Unmarshal(body, &api.DataResponse{Data: i}))

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, meta.Name, i.Name)
		assert.NotEmpty(t, i.TimeZone)
		assert.NotNil(t, i.Version)
	})

	t.Run("metrics on their own port", func(t *testing.T) {
		resp, err := http.Get(fmt.Sprintf("http://%s:%d/metrics", appHost, metricsPort))
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, string(body), "go_goroutines")
		// requests to the app are counted on the metrics server
		assert.Contains(t, string(body), `requests_total{`)
	})

	// read access to what the binary stored, for assertions the API cannot make
	db, err := gorm.Open(postgres.Open(fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		postgresUser, postgresPass, dbMappedHost, stripPortSuffix(dbMappedPort.Port()), postgresDb)), &gorm.Config{})
	require.NoError(t, err)

	runE2E(t, &e2eEnv{
		baseURL:     appURL,
		db:          db,
		users:       map[string]string{"alice": alicePass, "bob": bobPass},
		binary:      testBinaryPath,
		coverageDir: coverageDir,
		traces:      traces,
		logs:        app.Logs,
	})
}
