# How optionplot works

## One process

The binary serves everything on port 8080:

| Path | What it does |
|---|---|
| `GET /` | The page. The templates are compiled into the binary. |
| `GET /style.css`, `GET /app.js` | The stylesheet and the script, also compiled in. |
| `GET` or `POST /api/quote` | Prices, parity, and every plot series for one set of inputs. |
| `GET /healthz` | `ok`. The probes of the chart and the Compose health check use it. |

The browser sends the five inputs to `/api/quote` and draws the answer as SVG. The server keeps no state, so any number of replicas give the same answer.

## Code

| Path | Role |
|---|---|
| `main.go` | Routes, input parsing, timeouts, and shutdown. |
| `internal/bs/` | The formulas, validation, and the plot series. |
| `internal/render/` | Parses `templates/` and writes the page. |
| `static/app.js` | Calls the API and draws the charts. It loads nothing from the internet. |

Invalid input gets a `400` with an error message. The limits are in `Params.Validate()`.

## Image

The build stage compiles a static binary. The final image is `FROM scratch`: only that binary, running as user 65532. There is no shell, so the Compose health check runs `/optionplot -healthcheck`, which asks the local server for `/healthz`.

The server sets read, write, and idle timeouts. On `SIGTERM` it finishes the requests that are running and exits within 10 seconds.

## Chart

`deploy/kind/chart` is a Deployment and a Service. The pod runs as non-root with a read-only root filesystem and no capabilities. The probes call `/healthz`.

## Tests

`internal/bs` tests the formulas against known values, put-call parity, the limits at zero volatility, and the Greeks against finite differences. The tests in `main_test.go` call the routes.
