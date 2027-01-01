# OpenTelemetry in go-wiki

Traces export when `OTEL_EXPORTER_OTLP_ENDPOINT` is set. The Helm chart sets that by default and can run an OpenTelemetry Collector in the release namespace.

## What you get

| Layer | Instrumentation |
|---|---|
| HTTP | `otelhttp` root span (method, route, status) |
| Handlers | Spans `wiki.index`, `wiki.view`, `wiki.edit`, `wiki.save`, `wiki.new`, with `page.title` where relevant |
| PostgreSQL | Spans `db.LoadPage`, `db.Save`, `db.ListPages` under the request trace |

## Kubernetes (chart defaults)

With `opentelemetry.enabled: true` the app receives:

- `OTEL_SERVICE_NAME=gowiki` (from `opentelemetry.serviceName`)
- `OTEL_EXPORTER_OTLP_ENDPOINT=http://<fullname>-otel-collector:4318` when the bundled collector is on (`go-wiki-otel-collector` with the default `fullnameOverride`)
- `OTEL_EXPORTER_OTLP_INSECURE=true` when `opentelemetry.exporterInsecure` is true

When `opentelemetry.collector.enabled: true`, the chart also deploys the collector with an OTLP receiver and a **debug** exporter. On Kind, read traces from the collector pod:

```bash
kubectl --context kind-<cluster> -n go-wiki logs deploy/go-wiki-otel-collector -f
```

Use the wiki in the browser, then look for span names such as `wiki.view` and `db.LoadPage`.

## Your own collector (EKS, GKE, AKS)

Point the app at the platform collector and turn off the bundled one:

```yaml
opentelemetry:
  enabled: true
  exporterEndpoint: http://otel-collector.observability.svc:4318
  exporterInsecure: true
  collector:
    enabled: false
```

## Local and CI

Without `OTEL_EXPORTER_OTLP_ENDPOINT`, the SDK uses a no-op provider. Tests do not need a collector.