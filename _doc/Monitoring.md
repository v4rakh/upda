# Monitoring

_upda_ exposes managed _updates_ as [prometheus](https://prometheus.io) metrics, so that you can easily build a
dashboard in [Grafana](https://grafana.com), or even attach alerts to pending updates
via [alertmanager](https://prometheus.io/docs/alerting/latest/alertmanager/).

To enable prometheus exporters of _upda_, please visit the [Configuration](./Configuration.md) section.

When `PROMETHEUS_ENABLED` is set to `true`, default metrics about memory utilization, but also custom metrics specific
to _upda_ are exposed under the `PROMETHEUS_METRICS_PATH` endpoint.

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

A Prometheus scrape configuration might look like the following if `PROMETHEUS_SECURE_TOKEN_ENABLED` is set to `true`.

```yaml
scrape_configs:
  - job_name: 'upda'
    static_configs:
      - targets: ['<ip address of upda>:8080']
    bearer_token: 'VALUE_OF_PROMETHEUS_SECURE_TOKEN'
```

Prometheus can also be spawned independently of the main application server by setting `PROMETHEUS_PORT` to a different
port than `SERVER_PORT`.

There are two type of [Grafana](https://grafana.com) dashboards:

* [upda specific with custom metrics and](./grafana/upda.json)
* [general Go resource and HTTP request/response](./grafana/go_ginprom.json)

> Instead of importing the dashboard directly with Grafana, create a new Dashboard from scratch, directly go into
> Settings and inside the JSON Model, replace all contents with the contents of either of the above files. This keeps
> the generic "datasource" selection.
