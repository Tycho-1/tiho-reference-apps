# How documents-app-laravel works

This page explains the design of this app and the reasons behind it. Start commands are in [README.md](README.md). A tour of the folders and the Laravel ideas behind them is in [docs/laravel-notes.md](docs/laravel-notes.md).

## What the app does

An advisor stores a document. The HTTP request writes the row and returns. Indexing happens afterwards. If the document has a future publish time, a clock publishes it later. Old published documents are archived. An edit writes the new title and body, then sends the same index job again.

```text
received  →  scheduled  →  published  →  archived
    ↓
  failed
```

| Status | Meaning |
|---|---|
| `received` | Saved. The index job has not finished. |
| `scheduled` | Indexed. `publish_at` is still in the future. |
| `published` | Visible as done. Set by the job, or later by the scheduler. |
| `archived` | Published longer ago than `DOCUMENT_RETENTION_DAYS`. |
| `failed` | The index job gave up after its retries. |

The browser shows that status. That is the point of the UI: you can see work that did not happen inside the click.

## Processes

One image, four kinds of work. The Helm chart and Compose run the same split.

| Process | Command | Role |
|---|---|---|
| Web | Nginx + PHP-FPM | Blade pages and JSON |
| Worker | `php artisan queue:work` | Runs `IndexDocument` |
| Scheduler | `php artisan schedule:run` every minute | Starts due Artisan commands |
| Migrate | `php artisan migrate --force` | Creates or updates tables |

PostgreSQL holds documents. Redis holds the queue, the cache, and the session. On Kind the scheduler is a CronJob. In Compose it is `schedule:work`, which stays alive and runs the same schedule.

```text
Browser / API client
        │
        ▼
   Nginx → PHP-FPM ── StoreDocument / UpdateDocument ──► Redis queue
        │                                                    │
        ▼                                                    ▼
   PostgreSQL ◄──────────── Indexer ◄──────────────── queue worker
        ▲
        │
   schedule:run: publish-due, requeue-stale, archive-expired
```

## One write path

The browser and the API have separate controllers and share the form requests and the actions in `app/Documents`. HTTP decides the shape of the response. `StoreDocument` and `UpdateDocument` decide what saving means.

An edit clears the index fields and sets the status back to `received`, because the excerpt and word count belong to the old body. An edited archived document is therefore published again. `PUT` replaces the document, so a missing `publish_at` clears it. `PATCH` changes only the fields it sends.

## Database and queue

- **The job carries the id, not the model.** The worker reads the current row.
- **The job is dispatched after the commit.** Otherwise a fast worker could look for a row that is not committed yet.
- **`Indexer` and `UpdateDocument` lock the row.** Without the lock, an edit during indexing keeps the new body with the old excerpt, and the job of that edit is skipped because the row already says `published`.
- **Indexing twice is harmless.** The indexer skips a row that is no longer `received`.
- **A lost job is dispatched again.** PostgreSQL and Redis do not share a transaction. If Redis is down just after the commit, or loses its data, the row stays `received` without a job. `documents:requeue-stale` finds rows that waited longer than `DOCUMENT_REQUEUE_AFTER_MINUTES`.

`IndexDocument` tries three times, five seconds apart, with a timeout of 30 seconds. After the last try the document becomes `failed`. The job timeout is shorter than the worker timeout (60), and that is shorter than the queue's `retry_after` (90), so a running job is not handed out twice.

## Schedule

`routes/console.php` is the only schedule. The cluster has one cron entry.

| Command | When | What it does |
|---|---|---|
| `documents:publish-due` | every minute | Publishes `scheduled` rows whose `publish_at` has passed |
| `documents:requeue-stale` | every five minutes | Dispatches the index job again for rows that stayed `received` |
| `documents:archive-expired` | daily at 02:00 UTC | Archives published rows older than `DOCUMENT_RETENTION_DAYS` |

`withoutOverlapping()` and `onOneServer()` use locks in the shared cache, which is why the cache is Redis. Each lock has a short lifetime. The default is a day, so a killed pod would stop the command until the next day.

## Time

The database and the API use UTC. The browser form and the pages use `DOCUMENT_TIMEZONE`, by default `Europe/Amsterdam`. A `publish_at` with an offset is converted to UTC. Without an offset, the form means desk time and the API means UTC. The conversion is in `StoreDocumentRequest::documentData()`, because Eloquent would drop the offset without an error.

## Configuration

| Name | Default | Used by |
|---|---|---|
| `DOCUMENT_RETENTION_DAYS` | 30 | `Archiver` |
| `DOCUMENT_TIMEZONE` | `Europe/Amsterdam` | Browser form and pages |
| `DOCUMENT_REQUEUE_AFTER_MINUTES` | 10 | `Requeuer` |
| `QUEUE_CONNECTION` | `redis` when deployed, `sync` in tests | With `sync`, the job runs inside the request |
| `CACHE_STORE`, `SESSION_DRIVER` | `redis` when deployed | Scheduler locks, rate limit, sessions shared by web pods |
| `APP_MAINTENANCE_STORE` | `redis` in the chart values | Laravel's own default is `database` |

## Kind

The chart is [`laravel` 0.1.1](https://github.com/Tycho-1/helm-charts). It creates the web and worker Deployments, the scheduler CronJob, and the migrate Job. It does not install PostgreSQL or Redis: `deploy/kind/cnpg/` has the CloudNativePG `Cluster`, and `deploy/kind/data.yaml` has Redis.

`install.sh` tags the image with `VERSION` and part of the image ID. New code gets a new tag, so Kubernetes replaces the pods.

## Tests

Tests run on SQLite by default, and CI runs them on PostgreSQL as well. `IndexingLockTest` needs PostgreSQL, because SQLite has no row locks.

## What this app leaves out

There is no login, so anyone who can reach the app can read and change every document. The API has a rate limit, but that is not access control. **Do not expose this app to the internet.**

There is also no file upload, no outbound HTTP call, and no domain events. The app spends its complexity on the split between request, queue, and scheduler.
