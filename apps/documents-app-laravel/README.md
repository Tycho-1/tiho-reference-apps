# documents-app-laravel

A small Laravel app that shows the split the [Laravel chart](https://github.com/Tycho-1/helm-charts) runs: one image, four kinds of work. The app stores documents. The project, image, and cluster names are `documents-app-laravel`.

The design and its reasons are in [ARCHITECTURE.md](ARCHITECTURE.md). If you are new to Laravel, [docs/laravel-notes.md](docs/laravel-notes.md) walks through the folders, a request, and the Artisan commands.

> There is no login. Anyone who can reach the app can read and change every document. Do not expose it to the internet.

This app is the first program in `tiho-reference-apps`. It adds the scheduler, and it is built so the Laravel chart can run it.

| Work | Code | Process |
|---|---|---|
| HTTP | Blade pages under `/`, plus `DocumentController` for JSON | Nginx + PHP-FPM |
| Queue | `IndexDocument` calls `Indexer` (word count, excerpt, publish or wait) | `php artisan queue:work` |
| Clock | `documents:publish-due` every minute, `documents:requeue-stale` every five minutes, `documents:archive-expired` daily at 02:00 UTC | `php artisan schedule:run` |
| Schema | `database/migrations` | `php artisan migrate --force` |

The browser UI is Dutch and uses a light-blue Documentendesk look with a square `tiho` mark. It is a learning example. Open `/` for the desk, `/documenten` for the list, `/documenten/nieuw` to store a piece, and `/documenten/{id}/bewerken` to edit one.

`POST /api/documents` with `{"title","body","publish_at"?}` stores a row as `received` and dispatches the job. `PUT /api/documents/{id}` with the same JSON replaces the row, sets it back to `received`, and dispatches the job again. `PATCH` does the same with only the fields you send. `GET /api/documents` lists documents without their body. The API allows 120 requests a minute per client address. With Redis, the request returns before indexing finishes. With `QUEUE_CONNECTION=sync` (the test suite), the job runs inside the request.

A `publish_at` without an offset is UTC on the API and Dutch time in the browser form. A future `publish_at` leaves the document `scheduled`. The every-minute command publishes it when the time has passed. A document with no `publish_at` is published by the job itself. `documents:archive-expired` archives published documents older than `DOCUMENT_RETENTION_DAYS`.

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

The lock test is skipped on SQLite. CI also runs the suite on PostgreSQL. `composer lint` in the same container runs Pint and Larastan.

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
| Cron | CronJob every minute, `schedule:run` | Laravel then runs the `documents:*` commands that are due |

The web pod only serves HTTP. The worker drains the queue. The CronJob starts the scheduler once a minute and exits. Details: [ARCHITECTURE.md](ARCHITECTURE.md).

## kind and the Laravel chart

The app is installed with the public Laravel chart from [Tycho-1/helm-charts](https://github.com/Tycho-1/helm-charts), version `laravel-0.1.1`. `deploy/kind/install.sh` pulls `tycho-1/laravel`. Set `CHART` to a local chart directory when you are changing the chart itself.

`deploy/kind/install.sh` builds the image, tags it with `VERSION` plus part of the image ID, loads it into a Kind cluster, starts Redis and a CloudNativePG cluster, and installs that chart as release `documents-app-laravel`. The chart does not install the database or Redis. Redis comes from `deploy/kind/data.yaml`. PostgreSQL comes from the CNPG `Cluster` in `deploy/kind/cnpg/`, the same split banking uses: operator on the platform, `Cluster` CR beside the app. The app connects to `documents-rw.cnpg-documents.svc.cluster.local`. Redis on Kind keeps data only for the life of that pod. CNPG keeps Postgres on a 1Gi volume.

The script talks to context `kind-<cluster>`. If `KIND_CLUSTER` is unset, it uses the cluster named `kind`, or the only running Kind cluster. If several clusters are running, set `KIND_CLUSTER`.

CI publishes the image to `ghcr.io/tycho-1/documents-app-laravel`: a commit tag for every change on `main`, and the version when you push the tag `documents-app-laravel/v<VERSION>`. The Kind script still builds locally so a laptop install does not need a registry login.

```bash
# Cluster already running (for example tiho-test). Kind creation lives outside this repo.
# CloudNativePG operator. Skip this if the cluster already has it, as tiho-test does.
helm repo add cnpg https://cloudnative-pg.github.io/charts
helm upgrade --install cnpg cnpg/cloudnative-pg --version 0.27.0 \
  --namespace cnpg-system --create-namespace --wait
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
