# go-wiki

A small Go wiki: list pages, view, edit, and save text in PostgreSQL. OpenTelemetry traces export over OTLP HTTP; the Helm chart wires that by default.

It complements the other apps: simpler than the Laravel stack, but stateful unlike optionplot. How it is built: [ARCHITECTURE.md](ARCHITECTURE.md).

## Tests

Go runs in a container. The laptop needs Docker, not Go.

```bash
cd apps/go-wiki
docker run --rm -v "$PWD:/src" -w /src golang:1.26 sh -c 'gofmt -l .; go vet ./... && go test -race ./...'
```

`gofmt -l .` should print nothing.

## Kind

The Helm chart in `deploy/kind/chart` is normal Kubernetes (web Deployment and Service, PostgreSQL with a PVC, optional in-chart OpenTelemetry Collector). It is not Kind-only: the same chart should run on EKS, GKE, AKS, and Kind. The folder name only marks the path we use for local installs in this repo.

`deploy/kind/install.sh` builds the image, tags it with `VERSION` plus part of the image ID, loads it into a Kind cluster, and installs release `go-wiki` in namespace `go-wiki`. The script uses kubectl context `kind-<cluster>`. Set `KIND_CLUSTER` to the Kind cluster **name** (for example `tiho-test`), not the context string `kind-tiho-test`.

`deploy/kind/uninstall.sh` removes that Helm release. PVCs and other chart objects go with it. Set `DELETE_NAMESPACE=1` if you also want the `go-wiki` namespace deleted.

On the cluster the app uses PostgreSQL only. The chart creates a Secret with `DATABASE_URL`. Without that variable the process falls back to `.txt` files under `DATA_DIR`, which is useful for local `go run` and unit tests, not for the chart.

CI publishes the image to `ghcr.io/tycho-1/go-wiki`: a commit tag for every change on `main`, and the version when you push the tag `go-wiki/v<VERSION>`. The Kind script still builds locally.

The chart default database password is for Kind only. The chart lives with the app until a shared chart exists in [helm-charts](https://github.com/Tycho-1/helm-charts).

```bash
cd apps/go-wiki
./deploy/kind/install.sh
# when more than one Kind cluster is running:
# KIND_CLUSTER=tiho-test ./deploy/kind/install.sh
# KIND_CLUSTER=tiho-test ./deploy/kind/uninstall.sh
# KIND_CLUSTER=tiho-test DELETE_NAMESPACE=1 ./deploy/kind/uninstall.sh
kubectl --context kind-<cluster> -n go-wiki port-forward svc/go-wiki 8083:8080
kubectl --context kind-<cluster> -n go-wiki get deploy,pod
helm --kube-context kind-<cluster> -n go-wiki list
```

Then open http://127.0.0.1:8083/ in the browser. Port 8083 keeps 8080–8082 free for the other apps.

The image has no shell or curl. Chart probes call `GET /healthz` over HTTP. From the host after port-forward:

```bash
curl -s http://127.0.0.1:8083/healthz
```

Inside the image, run the binary with `-healthcheck` to dial `/healthz` on the listen address (default `:8080`).

## Observability

The chart enables OpenTelemetry and deploys an in-namespace collector (OTLP HTTP on port 4318, debug exporter for Kind). The app sends HTTP, handler, and Postgres spans to that collector.

```bash
kubectl --context kind-<cluster> -n go-wiki logs deploy/go-wiki-otel-collector -f
```

For a shared cluster collector, set `opentelemetry.exporterEndpoint` in Helm and set `opentelemetry.collector.enabled` to false. Details: [docs/OTEL.md](docs/OTEL.md).