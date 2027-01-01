# observatory

A Scala and Spark climate map. It reads historical weather-station records, builds yearly temperature maps, and serves those maps in a browser.

It is the Spark counterpart of the other apps. One process generates the tiles and serves the page. How it is built: [ARCHITECTURE.md](ARCHITECTURE.md).

## Data

The weather files are not in git. Together they are about 2 GB:

| File | Role |
|---|---|
| `stations.csv` | Station id, coordinates |
| `1975.csv` … `2015.csv` | Daily temperatures per station for that year |

Put them in one directory on the laptop. Set `OBSERVATORY_DATA` to that path. The app reads from there; it does not download them for you.

| Where you run | How the files are used |
|---|---|
| **Tests** | Fixtures in `src/test/resources/` only. You do not need the full dataset. |
| **Compose** | `OBSERVATORY_DATA` on the host is mounted read-only at `/data` in the container. |
| **Kubernetes** | The chart mounts the data PVC at `/data` (read-only). Something outside the pod must put `stations.csv` and the year files on that volume first. On Kind, `deploy/kind/install.sh` does that from host `OBSERVATORY_DATA`. On EKS, GKE, AKS, or any other cluster, install the same chart and load the PVC your way. |

In the cluster image, data lives at `/data`. Generated tiles live under `OBSERVATORY_WORK` (default `/app/target`). Details: [ARCHITECTURE.md](ARCHITECTURE.md#data).

To generate only some years, pass them as arguments, for example `2015` or `2014 2015` in Compose `command:` or the container entrypoint.

## Tests

Java and sbt run in a container. The laptop needs Docker, not a JDK.

```bash
cd apps/observatory
docker run --rm -v "$PWD:/src" -w /src -v observatory-coursier:/root/.cache/coursier eclipse-temurin:21-jdk bash -c '
  export DEBIAN_FRONTEND=noninteractive
  apt-get update -qq && apt-get install -y -qq curl >/dev/null
  curl -fsSL -o /tmp/sbt.tgz https://github.com/sbt/sbt/releases/download/v1.10.11/sbt-1.10.11.tgz
  tar -xzf /tmp/sbt.tgz -C /usr/local
  /usr/local/sbt/bin/sbt -batch test
'
```

The Spark test reads the small fixtures in `src/test/resources/`, not the full year files.

## Compose

```bash
cd apps/observatory
export OBSERVATORY_DATA=/path/to/csv
docker compose up --build
# Browser: http://localhost:8082/interaction2.html
curl -s http://localhost:8082/healthz
curl -s http://localhost:8082/api/status
```

Port 8082 keeps 8080 free for the Laravel app and 8081 free for optionplot. The first start generates tiles. One year can take close to a minute, so all 41 years take a while. The page works from the start and `/api/status` shows the progress. Tiles already on the volume are kept.

## Kubernetes

The Helm chart in `deploy/kind/chart` is normal Kubernetes: a Deployment, a Service, and two PVCs. It is not Kind-only. The same manifests should run on any cluster that supports persistent volumes and can pull the image, including EKS, GKE, AKS, and Kind. The folder name only marks the path we use for local installs in this repo.

What you must provide on every cluster:

- An image the cluster can pull (for example `ghcr.io/tycho-1/observatory` after CI, or a local tag on Kind).
- About 2 GB of CSVs on the `observatory-data` volume, visible in the pod as `/data`.
- Enough CPU and memory for Spark (see `chart/values.yaml`; defaults request 4 Gi).

`deploy/kind/install.sh` is the Kind shortcut: it builds the image, loads it into the cluster, copies CSVs from host `OBSERVATORY_DATA` into the data PVC, and runs `helm upgrade --install`. For other clusters, install the chart with your own `kube-context` and fill the data PVC yourself (`kubectl cp`, a one-off Job, object storage sync, and so on). This repo does not ship a cloud-specific data loader yet.

CI publishes the image to `ghcr.io/tycho-1/observatory`: a commit tag for every change on `main`, and the version when you push the tag `observatory/v<VERSION>`. The Kind script still builds locally.

**Kind (local):**

```bash
export OBSERVATORY_DATA=/path/to/csv
cd apps/observatory
./deploy/kind/install.sh
# when more than one Kind cluster is running:
# KIND_CLUSTER=tiho-test ./deploy/kind/install.sh
kubectl --context kind-<cluster> -n observatory port-forward svc/observatory 8082:8080
kubectl --context kind-<cluster> -n observatory get deploy,pod
helm --kube-context kind-<cluster> -n observatory list
```

**Any other cluster (sketch):** after the data PVC exists and contains the CSVs,

```bash
helm upgrade --install observatory deploy/kind/chart \
  --kube-context <your-context> \
  --namespace observatory \
  --create-namespace \
  --values deploy/kind/values.yaml \
  --set image.repository=ghcr.io/tycho-1/observatory \
  --set-string image.tag=<sha-or-version>
```

The chart lives with the app until a shared chart for this shape of app exists in [helm-charts](https://github.com/Tycho-1/helm-charts).

Then open http://127.0.0.1:8082/interaction2.html in the browser.

The page uses Leaflet from this app. The street map underneath comes from OpenStreetMap, so the browser needs the internet for that layer.

## What moved, and what changed

The pipeline extracts station records, interpolates temperatures, averages years, cuts map tiles, and shows two layers. Temperatures run from 1975 to 2015. Deviations from the 1975–1989 normal run from 1990 to 2015.
