# documents-app-laravel

A small Laravel app that shows the split the [Laravel chart](https://github.com/Tycho-1/helm-charts) runs: one image, four kinds of work. The app stores documents. The project, image, and cluster names are `documents-app-laravel`.

How the request, the queue, the scheduler, and the Laravel design fit together: [ARCHITECTURE.md](ARCHITECTURE.md). That file also walks through every folder, one saved document, middleware, Blade, and the Artisan commands that show what the running app is doing.

This app is the first program in `tiho-reference-apps`. It adds the scheduler, and it is built so the Laravel chart can run it.

| Work | Code | Process |
|---|---|---|
| HTTP | Blade pages under `/`, plus `DocumentController` for JSON | Nginx + PHP-FPM |
| Queue | `IndexDocument` calls `Indexer` (word count, excerpt, publish or wait) | `php artisan queue:work` |
| Clock | `documents:publish-due` every minute, `documents:archive-expired` daily at 02:00 | `php artisan schedule:run` |
| Schema | `database/migrations` | `php artisan migrate --force` |

The browser UI is Dutch and uses a light-blue Documentendesk look with a square `tiho` mark. It is a learning example. Open `/` for the desk, `/documenten` for the list, `/documenten/nieuw` to store a piece, and `/documenten/{id}/bewerken` to edit one.

`POST /api/documents` with `{"title","body","publish_at"?}` stores a row as `received` and dispatches the job. `PUT` or `PATCH /api/documents/{id}` with the same JSON updates the row, sets it back to `received`, and dispatches the job again. With Redis, the request returns before indexing finishes. With `QUEUE_CONNECTION=sync` (the test suite), the job runs inside the request.

A future `publish_at` leaves the document `scheduled`. The every-minute command publishes it when the time has passed. A document with no `publish_at` is published by the job itself. `documents:archive-expired` archives published documents older than `DOCUMENT_RETENTION_DAYS`.

The HTTP routes are controller classes, so `php artisan optimize` (the chart's init container) can cache them. `bootstrap/app.php` trusts the proxy, which is what the chart's Nginx needs for `X-Forwarded-*`.

## Tests

```bash
cd apps/documents-app-laravel
docker build -t documents-app-laravel-test -f docker/cli.Dockerfile .
docker run --rm -u "$(id -u):$(id -g)" -e HOME=/tmp -e COMPOSER_HOME=/tmp/composer \
  -v "$PWD:/app" -w /app documents-app-laravel-test composer install
docker run --rm -u "$(id -u):$(id -g)" -e HOME=/tmp \
  -v "$PWD:/app" -w /app documents-app-laravel-test php artisan test
```

## Compose

Same processes as the chart, on one machine. PostgreSQL and Redis are separate services. The `APP_KEY` in `docker-compose.yml` is for this local file only.

```bash
docker compose up --build
# Browser: http://localhost:8080
curl -s http://localhost:8080/up
curl -s -X POST http://localhost:8080/api/documents \
  -H 'Content-Type: application/json' -H 'Accept: application/json' \
  -d '{"title":"Policy","body":"Hello from compose"}'
curl -s -X PUT http://localhost:8080/api/documents/1 \
  -H 'Content-Type: application/json' -H 'Accept: application/json' \
  -d '{"title":"Policy","body":"Updated from compose"}'
```

A document with `publish_at` a minute ahead stays `scheduled` until the scheduler container runs `documents:publish-due`.

## Queues and cron on Kind

Yes: this Kind install runs both.

| Piece | What runs | Why it is there |
|---|---|---|
| Queue | Redis + worker Deployment `queue:work` | `IndexDocument` indexes after the HTTP request returns |
| Cron | CronJob every minute, `schedule:run` | Laravel then runs `documents:publish-due` and `documents:archive-expired` when they are due |

The web pod only serves HTTP. The worker drains the queue. The CronJob starts the scheduler once a minute and exits. Details: [ARCHITECTURE.md](ARCHITECTURE.md).

## kind and the Laravel chart

The app is installed with the public Laravel chart from [Tycho-1/helm-charts](https://github.com/Tycho-1/helm-charts), version `laravel-0.1.1`. `deploy/kind/install.sh` pulls `tycho-1/laravel`. Set `CHART` to a local chart directory when you are changing the chart itself.

`deploy/kind/install.sh` builds `documents-app-laravel:0.1.4`, loads it into a Kind cluster, starts Redis and a CloudNativePG cluster, and installs that chart as release `documents-app-laravel`. The chart does not install the database or Redis. Redis comes from `deploy/kind/data.yaml`. PostgreSQL comes from the CNPG `Cluster` in `deploy/kind/cnpg/`, the same split banking uses: operator on the platform, `Cluster` CR beside the app. The app connects to `documents-rw.cnpg-documents.svc.cluster.local`. Redis on Kind keeps data only for the life of that pod. CNPG keeps Postgres on a 1Gi volume.

The script talks to context `kind-<cluster>`. If `KIND_CLUSTER` is unset, it uses the cluster named `kind`, or the only running Kind cluster. If several clusters are running, set `KIND_CLUSTER`.

CI publishes the same image to `ghcr.io/tycho-1/documents-app-laravel` when `main` changes. The Kind script still builds locally so a laptop install does not need a registry login.

```bash
kind create cluster
# CloudNativePG must already be installed, as on tiho-test.
chmod +x deploy/kind/install.sh
./deploy/kind/install.sh
# when more than one Kind cluster is running:
# KIND_CLUSTER=tiho-test ./deploy/kind/install.sh
kubectl -n documents-app-laravel port-forward svc/documents-app-laravel 8080:80
kubectl -n documents-app-laravel get deploy,cronjob
kubectl -n cnpg-documents get cluster,svc
helm -n documents-app-laravel list
```

Then open http://127.0.0.1:8080 in the browser.

The chart's PHP-FPM pool stays off. This image already listens on port 9000 with `clear_env = no`. A second `[www]` pool would stop PHP-FPM from starting.

One web replica is enough on kind. The chart default is two. This app stores the document body in PostgreSQL, so a second web pod does not need a shared disk. Set `FILESYSTEM_DISK` to S3 before you serve uploads from more than one pod.
