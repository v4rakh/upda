# Monitoring

_upda_ exposes [Prometheus](https://prometheus.io) metrics about itself: memory, garbage collection and goroutines of
the Go runtime, and the requests to its API with their status and duration. To be notified about updates, use
[actions](./Usage.md#actions) instead.

When `PROMETHEUS_ENABLED` is set to `true`, the metrics are exposed under `/metrics` on a server of their own, listening
on `PROMETHEUS_PORT` (default `9090`), see [Configuration](./Configuration.md). It is not protected, so it only listens
on `127.0.0.1` unless `PROMETHEUS_LISTEN` says otherwise (`0.0.0.0` in the container image). Keep the port off public
networks, e.g., don't route an ingress or reverse proxy to it.

A Prometheus scrape configuration might look like the following.

```yaml
scrape_configs:
  - job_name: 'upda'
    static_configs:
      - targets: ['<ip address of upda>:9090']
```

There is a [Grafana](https://grafana.com) [dashboard](./grafana/go_ginprom.json) for these metrics.

> Instead of importing the dashboard directly with Grafana, create a new Dashboard from scratch, directly go into
> Settings and inside the JSON Model, replace all contents with the contents of the above file. This keeps the generic
> "datasource" selection.

## Tracing

Once `OTEL_EXPORTER_OTLP_ENDPOINT` or `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` is set, _upda_ sends
[OpenTelemetry](https://opentelemetry.io) traces over OTLP/HTTP to it. Without either, nothing is exported. Any OTLP
receiver works: Jaeger, Grafana Tempo or an OpenTelemetry Collector.

* Every API request is a trace, below it every database query with its SQL. Query variables are left out, because
  they carry user data such as webhook payloads. A request continues the trace of a `traceparent` header it receives.
* Every action invocation is a trace, its queries and, for _yafe_ actions, the call to _yafe_ below it. A yafe that
  traces too continues the trace.
* A failed request, query or invocation is marked as error and carries the error message. A request turned down
  with a service error, such as a 404 for a missing update, counts as failed too.
* Every log line of a traced request or action invocation carries a `trace_id` to look the trace up by.

Health checks, metric scrapes, the web interface's files and the polling of the background tasks are not traced.

A minimal Jaeger for trying it out:

```shell
docker run --rm -p 16686:16686 -p 4318:4318 jaegertracing/jaeger:latest
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318 upda server serve
```

The traces then show up under the _upda_ service at `http://localhost:16686`.
