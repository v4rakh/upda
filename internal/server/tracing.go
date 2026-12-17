package server

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"git.myservermanager.com/varakh/upda/internal/meta"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/gorm"
)

// initTracing exports spans over OTLP/HTTP, configured through the standard OTEL_EXPORTER_OTLP_* and
// OTEL_RESOURCE_ATTRIBUTES environment variables, and returns the function that flushes them on shutdown
func initTracing(ctx context.Context, db *gorm.DB) (func(context.Context) error, error) {
	exporter, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, err
	}

	// the environment comes last, so OTEL_SERVICE_NAME overrides the default name
	res, err := resource.New(ctx,
		resource.WithAttributes(semconv.ServiceName(meta.Name), semconv.ServiceVersion(meta.Version)),
		resource.WithTelemetrySDK(),
		resource.WithFromEnv(),
	)
	if err != nil {
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.ParentBased(noQueryRootSampler{})),
	)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		log.Warn().Err(err).Msg("Tracing failed")
	}))

	if err = registerQueryTracing(db); err != nil {
		return nil, err
	}

	return tp.Shutdown, nil
}

// registerQueryTracing spans every query. The SQL keeps its placeholders, because the variables carry
// user data such as webhook payloads
func registerQueryTracing(db *gorm.DB) error {
	tracer := otel.Tracer(meta.Name)
	start := func(op string) func(*gorm.DB) {
		return func(tx *gorm.DB) {
			tx.Statement.Context, _ = tracer.Start(tx.Statement.Context, "db "+op, trace.WithSpanKind(trace.SpanKindClient),
				trace.WithAttributes(semconv.DBSystemNamePostgreSQL, semconv.DBOperationName(op)))
		}
	}
	end := func(tx *gorm.DB) {
		span := trace.SpanFromContext(tx.Statement.Context)
		span.SetAttributes(semconv.DBQueryText(tx.Statement.SQL.String()))
		if tx.Error != nil && !errors.Is(tx.Error, gorm.ErrRecordNotFound) {
			span.RecordError(tx.Error)
			span.SetStatus(codes.Error, tx.Error.Error())
		}
		span.End()
	}

	cb := db.Callback()
	return errors.Join(
		cb.Create().Before("gorm:create").Register("tracing:before_create", start("create")),
		cb.Create().After("gorm:create").Register("tracing:after_create", end),
		cb.Query().Before("gorm:query").Register("tracing:before_query", start("query")),
		cb.Query().After("gorm:query").Register("tracing:after_query", end),
		cb.Update().Before("gorm:update").Register("tracing:before_update", start("update")),
		cb.Update().After("gorm:update").Register("tracing:after_update", end),
		cb.Delete().Before("gorm:delete").Register("tracing:before_delete", start("delete")),
		cb.Delete().After("gorm:delete").Register("tracing:after_delete", end),
		cb.Row().Before("gorm:row").Register("tracing:before_row", start("row")),
		cb.Row().After("gorm:row").Register("tracing:after_row", end),
		cb.Raw().Before("gorm:raw").Register("tracing:before_raw", start("raw")),
		cb.Raw().After("gorm:raw").Register("tracing:after_raw", end),
	)
}

// noQueryRootSampler drops a client span without a parent, so the queries of the polling tasks do not
// start a trace every few seconds; queries inside a request or an action invocation are kept
type noQueryRootSampler struct{}

func (noQueryRootSampler) ShouldSample(p sdktrace.SamplingParameters) sdktrace.SamplingResult {
	if p.Kind == trace.SpanKindClient {
		return sdktrace.SamplingResult{Decision: sdktrace.Drop, Tracestate: trace.SpanContextFromContext(p.ParentContext).TraceState()}
	}
	return sdktrace.AlwaysSample().ShouldSample(p)
}

func (noQueryRootSampler) Description() string {
	return "NoQueryRootSampler"
}

// untracedRoutes are polled or carry no work worth a trace
var untracedRoutes = map[string]bool{"/health": true, "/info": true, "/login": true, "/logout": true, "/profile": true}

// middlewareTracing spans the API requests; probes, session calls, metrics scrapes and static files would bury them
func middlewareTracing() gin.HandlerFunc {
	return otelgin.Middleware(meta.Name, otelgin.WithFilter(func(r *http.Request) bool {
		_, route, ok := strings.Cut(r.URL.Path, "/api/v1")
		return ok && !untracedRoutes[route]
	}))
}
