# Monitoring

_upda_ exposes managed _updates_ as [prometheus](https://prometheus.io) metrics, so that you can easily build a
dashboard in [Grafana](https://grafana.com), or even attach alerts to pending updates
via [alertmanager](https://prometheus.io/docs/alerting/latest/alertmanager/).

To enable prometheus exporters of _upda_, please visit the [Configuration](./Configuration.md) section.

When `PROMETHEUS_ENABLED` is set to `true`, default metrics about memory utilization, but also custom metrics specific
to _upda_ are exposed under `/metrics` on a server of their own, listening on `PROMETHEUS_PORT` (default `9090`). It is
not protected, so it only listens on `127.0.0.1` unless `PROMETHEUS_LISTEN` says otherwise (`0.0.0.0` in the container
image). Keep the port off public networks, e.g., don't route an ingress or reverse proxy to it.

The custom metrics are gauges, refreshed every `PROMETHEUS_REFRESH_INTERVAL`:

| Metric                  | Labels  | Description                                            |
|:------------------------|:--------|:-------------------------------------------------------|
| `upda_updates_all`      | -       | Number of all updates                                  |
| `upda_updates_by_state` | `state` | Number of updates per state, `0` for unused states     |
| `upda_webhooks`         | -       | Number of webhooks                                     |
| `upda_events`           | -       | Number of events                                       |
| `upda_actions`          | -       | Number of actions                                      |

When the database cannot be read, the gauges keep their last values. For example, alert on pending updates with
`upda_updates_by_state{state="pending"} > 0`.

A Prometheus scrape configuration might look like the following.

```yaml
scrape_configs:
  - job_name: 'upda'
    static_configs:
      - targets: ['<ip address of upda>:9090']
```

There are two types of [Grafana](https://grafana.com) dashboards:

* [upda specific with custom metrics](./grafana/upda.json)
* [general Go resource and HTTP request/response](./grafana/go_ginprom.json)

> Instead of importing the dashboard directly with Grafana, create a new Dashboard from scratch, directly go into
> Settings and inside the JSON Model, replace all contents with the contents of either of the above files. This keeps
> the generic "datasource" selection.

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
