# How go-wiki works

## One web process

The binary serves HTML on port 8080:

| Path | What it does |
|---|---|
| `GET /` | Lists saved pages. |
| `GET /new`, `POST /new` | Create a page name, then edit. |
| `GET /view/Title` | Shows a page. Missing pages redirect to edit. |
| `GET /edit/Title` | Edit form. |
| `POST /save/Title` | Saves body text, then redirects to view. |
| `GET /static/…` | CSS from the embedded filesystem. |
| `GET /healthz` | `ok` when the process is up. With PostgreSQL, a failed DB ping returns 503. |

Page titles are alphanumeric only so paths stay safe.

## Storage

| Mode | When | Where data lives |
|---|---|---|
| PostgreSQL | `DATABASE_URL` set (cluster default) | `pages` table, created on startup |
| Files | no `DATABASE_URL` | `DATA_DIR/*.txt`, default `.` |

The chart mounts nothing for page data because PostgreSQL holds it. On startup the process retries Postgres for up to 30 seconds so Kind can start the database first.

## Code

| Path | Role |
|---|---|
| `main.go` | Embedded templates and static files, mux, OTEL wrapper, `/healthz`, graceful shutdown. |
| `internal/wiki/` | Page model, file and Postgres stores, HTTP handlers. |
| `internal/telemetry/` | OTLP HTTP tracer setup; no-op when the endpoint is unset. |
| `docs/OTEL.md` | Span map, chart defaults, and how to use your own collector. |

## Image

The build stage compiles a static binary. The final image is `scratch` with that binary only, running as user 65532. Templates and static files are embedded with `go:embed`.

## Chart

`deploy/kind/chart` adds PostgreSQL when `postgresql.enabled` is true: a PVC, a Deployment, a Service, and a Secret with `DATABASE_URL`. The web Deployment waits for Postgres in an init container (`pg_isready`), and the app retries `ConnectPostgres` for up to 30 seconds. Probes are HTTP `GET /healthz`.

The web Service selects pods labeled `app.kubernetes.io/component: web` so it does not include the PostgreSQL or OpenTelemetry Collector Deployments in the same release.

When `opentelemetry.enabled` is true, the chart sets standard `OTEL_*` variables on the app. With `opentelemetry.collector.enabled`, it also runs an OpenTelemetry Collector that receives OTLP and logs traces through the debug exporter (enough to verify Kind installs). The objects are generic Kubernetes; local install is `deploy/kind/install.sh` with a loaded local image, and removal is `deploy/kind/uninstall.sh`.

## Tests

Unit tests cover file-store round-trips and title validation. CI does not start PostgreSQL; handler tests use the default file store.