package e2e

import (
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"git.myservermanager.com/varakh/upda/api"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/protobuf/proto"
)

// otlpReceiver stands in for Jaeger: it keeps every span the binary exports over OTLP/HTTP
type otlpReceiver struct {
	*httptest.Server
	mu    sync.Mutex
	spans []*tracepb.Span
}

func newOTLPReceiver(t *testing.T) *otlpReceiver {
	r := &otlpReceiver{}
	r.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		b, err := io.ReadAll(req.Body)
		var export collectortrace.ExportTraceServiceRequest
		if err == nil {
			err = proto.Unmarshal(b, &export)
		}
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		r.mu.Lock()
		for _, rs := range export.GetResourceSpans() {
			for _, ss := range rs.GetScopeSpans() {
				r.spans = append(r.spans, ss.GetSpans()...)
			}
		}
		r.mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(r.Close)

	return r
}

// await waits for a span the match accepts and returns it with the other spans of its trace
func (r *otlpReceiver) await(t *testing.T, match func(*tracepb.Span) bool) (*tracepb.Span, []*tracepb.Span) {
	t.Helper()

	var found *tracepb.Span
	var trace []*tracepb.Span
	require.Eventually(t, func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		for _, s := range r.spans {
			if match(s) {
				found = s
			}
		}
		if found == nil {
			return false
		}
		trace = trace[:0]
		for _, s := range r.spans {
			if string(s.GetTraceId()) == string(found.GetTraceId()) {
				trace = append(trace, s)
			}
		}
		return true
	}, e2eEventually, 100*time.Millisecond, "no matching span was exported")

	return found, trace
}

func spanAttribute(s *tracepb.Span, key string) string {
	for _, a := range s.GetAttributes() {
		if a.GetKey() == key {
			return a.GetValue().GetStringValue()
		}
	}
	return ""
}

func (env *e2eEnv) testTracing(t *testing.T) {
	alice := env.login(t, "alice")

	t.Run("a failed request continues the caller's trace down to its queries", func(t *testing.T) {
		traceID := strings.ReplaceAll(uuid.NewString(), "-", "")
		missing := uuid.NewString()

		status, _ := alice.request(t, http.MethodGet, "/updates/"+missing, nil, map[string]string{
			"traceparent": "00-" + traceID + "-00f067aa0ba902b7-01",
		})
		require.Equal(t, http.StatusNotFound, status)

		server, trace := env.traces.await(t, func(s *tracepb.Span) bool {
			return hex.EncodeToString(s.GetTraceId()) == traceID && s.GetKind() == tracepb.Span_SPAN_KIND_SERVER
		})
		assert.Equal(t, "GET /api/v1/updates/:id", server.GetName())
		assert.Equal(t, tracepb.Status_STATUS_CODE_ERROR, server.GetStatus().GetCode())

		var queries int
		for _, s := range trace {
			if s.GetKind() != tracepb.Span_SPAN_KIND_CLIENT {
				continue
			}
			queries++
			assert.Equal(t, server.GetSpanId(), s.GetParentSpanId(), "a query must hang below its request")
			assert.NotContains(t, spanAttribute(s, "db.query.text"), missing, "query variables carry user data")
		}
		assert.Positive(t, queries, "the request's query was not traced")
	})

	t.Run("a failing action invocation is an error span", func(t *testing.T) {
		app := "e2e-tracing"
		created := "update_created"
		action := call[api.ActionResponse](t, alice, http.MethodPost, "/actions", api.CreateActionRequest{
			Label: app, Type: "shoutrrr", MatchEvent: &created, MatchApplication: &app, Enabled: true,
			// nothing listens on port 1
			Payload: map[string]any{"urls": []string{"generic://127.0.0.1:1/?disabletls=yes"}, "body": "unreachable"},
		}, http.StatusOK)

		w := env.createWebhook(t, alice, app, "generic", false)
		env.ingestGeneric(t, w, app, "1.0.0")

		invocation, _ := env.traces.await(t, func(s *tracepb.Span) bool {
			return s.GetName() == "action invocation" && spanAttribute(s, "upda.action.id") == action.ID
		})
		assert.Equal(t, tracepb.Status_STATUS_CODE_ERROR, invocation.GetStatus().GetCode())
		assert.Equal(t, "shoutrrr", spanAttribute(invocation, "upda.action.type"))
		// the error line of the invocation leads to its trace
		assert.Eventually(t, func() bool {
			return strings.Contains(env.logs(), hex.EncodeToString(invocation.GetTraceId()))
		}, 5*time.Second, 50*time.Millisecond)
	})

	t.Run("polling queries start no trace", env.testPollingStartsNoTrace)
	t.Run("probes and session calls start no trace", env.testUntracedRoutes)
}

// the action tasks poll every 500ms here, a trace per poll would bury the requests
func (env *e2eEnv) testPollingStartsNoTrace(t *testing.T) {
	env.traces.mu.Lock()
	defer env.traces.mu.Unlock()

	require.NotEmpty(t, env.traces.spans)
	for _, s := range env.traces.spans {
		if s.GetKind() == tracepb.Span_SPAN_KIND_CLIENT && len(s.GetParentSpanId()) == 0 {
			t.Errorf("query %q started a trace of its own", spanAttribute(s, "db.query.text"))
		}
	}
}

// the readiness check and the earlier session tests called every one of these routes
func (env *e2eEnv) testUntracedRoutes(t *testing.T) {
	env.traces.mu.Lock()
	defer env.traces.mu.Unlock()

	for _, s := range env.traces.spans {
		if s.GetKind() != tracepb.Span_SPAN_KIND_SERVER {
			continue
		}
		for _, route := range []string{"/health", "/info", "/login", "/logout", "/profile"} {
			if strings.HasSuffix(s.GetName(), "/api/v1"+route) {
				t.Errorf("request %q started a trace", s.GetName())
			}
		}
	}
}
