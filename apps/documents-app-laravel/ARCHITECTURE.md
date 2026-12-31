# How documents-app-laravel works

This is a reference Laravel app. The official Laravel behaviour is in the [Laravel 13 docs](https://laravel.com/docs/13.x). This page explains the design of **this** app, and which Laravel ideas that design is showing.

Read it with the code open. Start commands stay in [README.md](README.md).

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

## The main architecture

One codebase, four processes. The Helm chart and Compose both run this split.

| Process | Command | Laravel role |
|---|---|---|
| Web | Nginx + PHP-FPM | HTTP: Blade pages and JSON |
| Worker | `php artisan queue:work` | Runs `IndexDocument` |
| Scheduler | `php artisan schedule:run` every minute | Starts due Artisan commands |
| Migrate | `php artisan migrate --force` | Creates or updates tables |

PostgreSQL holds documents. Redis holds the queue, the cache, and the session. The web process does not index. The worker does not serve pages. The scheduler does not stay in a loop inside the web pod: the cluster starts `schedule:run` once a minute, and that process exits.

```text
Browser / API client
        │
        ▼
   Nginx → PHP-FPM          Redis queue
        │                      │
        │  StoreDocument       │
        ├─────────────────────►│
        │  HTTP response       ▼
        │                 queue worker
        │                 Indexer
        ▼                      │
   PostgreSQL ◄────────────────┘
        ▲
        │
   schedule:run
   publish-due / archive-expired
```

## Queues, cron, and the Helm chart

Queues and scheduled work are in this setup. HTTP stays short, a worker does the slow job, and a clock runs the timed commands.

### Queue

Saving or editing a document dispatches `IndexDocument`. On Kind and in Compose, `QUEUE_CONNECTION=redis`, so the job is stored in Redis and the request returns. A separate worker process runs:

```bash
php artisan queue:work redis --sleep=3 --tries=3 --timeout=60 --max-time=3600 --memory=128
```

The chart starts that worker as Deployment `documents-app-laravel-worker-default`. The web pod does not run `queue:work`. If a new document stays `received`, the worker is the first place to look.

`ShouldQueue` on `IndexDocument` is what puts the job on Redis. `afterCommit()` waits until the database transaction is committed, so the worker cannot load an id that is not stored yet.

### Cron

Kubernetes does not run the two Artisan commands itself. The chart creates CronJob `documents-app-laravel-scheduler` with schedule `* * * * *`. Every minute that Job starts a short pod:

```bash
php artisan schedule:run
```

Laravel then reads `routes/console.php` and runs whatever is due:

| Command | When | What it does |
|---|---|---|
| `documents:publish-due` | every minute | Publishes `scheduled` rows whose `publish_at` has passed |
| `documents:archive-expired` | daily at 02:00 | Archives published rows older than `DOCUMENT_RETENTION_DAYS` |

That is the Laravel rule: one cron entry, and the schedule in the app decides the rest. `withoutOverlapping()` and `onOneServer()` use the Redis cache so two ticks do not publish the same rows twice.

Compose uses `php artisan schedule:work` instead. That process stays alive and calls the same schedule. Kind uses the CronJob, because that is how the chart runs a cluster.

### Helm chart

The Kind install uses the Laravel chart from [Tycho-1/helm-charts](https://github.com/Tycho-1/helm-charts), chart version `laravel-0.1.1`. `deploy/kind/install.sh` installs the public chart `tycho-1/laravel`. A local chart checkout can still be passed with `CHART=/path/to/charts/laravel`.

The release name, namespace, and Service are `documents-app-laravel`.

The chart creates the Laravel processes: web Deployment (Nginx + PHP-FPM), worker Deployment, scheduler CronJob, and a migrate Job. It does **not** install PostgreSQL or Redis. `deploy/kind/cnpg/` starts a CloudNativePG `Cluster` in `cnpg-documents`, `deploy/kind/data.yaml` starts Redis in the app namespace, and `deploy/kind/values.yaml` points `DB_HOST` at `documents-rw.cnpg-documents.svc.cluster.local` and `REDIS_HOST` at Redis.

Useful checks on the running release:

```bash
helm -n documents-app-laravel list
kubectl -n documents-app-laravel get deploy,cronjob,job
kubectl -n documents-app-laravel get cronjob documents-app-laravel-scheduler
```

## What to learn about Laravel in general

These are the framework ideas this app is built on. They show up in most Laravel services, not only here.

1. **A request has a path through the framework.** `public/index.php` boots the app. `bootstrap/app.php` loads routes and middleware. A route picks a controller. The controller returns HTML, a redirect, or JSON.
2. **The service container builds objects for you.** A controller method can ask for `StoreDocumentRequest` and `StoreDocument`. Laravel constructs them and passes them in. You do not `new` the request.
3. **Validation sits in a form request**, not as a pile of `if` statements in the controller. Invalid input never reaches the store action.
4. **Eloquent is the table as an object.** `Document::query()->create(...)` inserts a row. `$document->status` is a PHP enum because the model casts that column.
5. **Slow or retryable work is a job.** The job class implements `ShouldQueue`. A worker process runs `handle()`. The HTTP request only dispatches it.
6. **Time-based work is the scheduler.** `routes/console.php` says *when*. An Artisan command says *what*. Cron, or a Kubernetes CronJob, only calls `schedule:run`.
7. **Config comes from the environment.** `config/documents.php` reads `DOCUMENT_RETENTION_DAYS`. Code calls `config('documents.retention_days')`, not `env()`, so `php artisan optimize` can cache config.
8. **A feature test boots the real app** against an empty database and asserts the HTTP result and the row.

## Folder structure

Laravel apps share the same skeleton. Once you know these folders, a new Laravel project is readable. Paths below are relative to `apps/documents-app-laravel/`.

```text
documents-app-laravel/
  app/                 your PHP
  bootstrap/           starts the framework
  config/              settings, filled from the environment
  database/            schema, factories, seeders
  public/              the only directory the web server exposes
  resources/           Blade templates and unused Vite sources
  routes/              URLs and the schedule
  storage/             logs, compiled views, local files
  tests/               PHPUnit
  docker/              PHP-FPM, php.ini, Nginx for Compose
  deploy/kind/         Kind install of the Laravel chart, Redis, and CNPG
  vendor/              Composer packages, including Laravel itself
  artisan              CLI entry
  composer.json        PHP dependencies
  Dockerfile           the image the chart runs
```

### `app/` — the application

This is the code you write. Composer autoloads `App\` from here.

| Path | Role in this app |
|---|---|
| `app/Http/Controllers/` | HTTP adapters. `HomeController`, `DocumentPageController`, `DocumentController`. `Controller.php` is the empty base class. |
| `app/Http/Requests/StoreDocumentRequest.php` | Validation and the empty `publish_at` rule. Used by both store actions. |
| `app/Http/Requests/UpdateDocumentRequest.php` | Same rules as store. Used by both update actions. |
| `app/Http/Resources/DocumentResource.php` | JSON shape for the API. |
| `app/Documents/` | Application actions: `StoreDocument`, `UpdateDocument`, `Indexer`, `Publisher`, `Archiver`. Controllers, the job, and the commands call these. Laravel does not require this folder name. It is this app’s place for “what the desk does.” |
| `app/Jobs/IndexDocument.php` | Queued job. Stores the document id, retries, marks failure. |
| `app/Console/Commands/` | Artisan commands `documents:publish-due` and `documents:archive-expired`. Laravel discovers commands in this directory. |
| `app/Models/Document.php` | Eloquent model for the `documents` table. |
| `app/Enums/DocumentStatus.php` | The five status values. |
| `app/Providers/AppServiceProvider.php` | Place to register container bindings. Empty here: Laravel already resolves the concrete classes the controllers and jobs ask for. |
| `app/Models/User.php` | Laravel skeleton. This app has no login. |

A typical Laravel request touches `Http`. A typical background path touches `Jobs` or `Console`. This app adds `Documents` so those paths share one implementation.

### `bootstrap/` — starting Laravel

| Path | Role |
|---|---|
| `bootstrap/app.php` | Creates the application: web routes, API routes, console schedule, `/up`, proxy trust, JSON errors. |
| `bootstrap/providers.php` | Lists service providers. Only `AppServiceProvider`. |
| `bootstrap/cache/` | `php artisan optimize` writes compiled config, routes, and package lists here. The chart mounts this directory writable, because the image root is read-only. |

`public/index.php` handles HTTP. `artisan` handles CLI. Both load `bootstrap/app.php`.

### `routes/` — what can be called

| File | Loaded as | Contents |
|---|---|---|
| `routes/web.php` | Browser | `/`, `/documenten`, form POST, edit form, PUT, document page. Session and CSRF apply. |
| `routes/api.php` | JSON | `/api/documents`, including `PUT` and `PATCH` to update one row. Laravel adds the `/api` prefix. |
| `routes/console.php` | Schedule | The two scheduled commands. This is Laravel 11+ style: the schedule lives in a routes file, not in a kernel class. |

`php artisan route:list` prints the HTTP routes. `php artisan schedule:list` prints the schedule.

### `config/` — settings

Each file returns an array. Application code calls `config('queue.default')` or `config('documents.retention_days')`.

| File | Why it is here |
|---|---|
| `config/documents.php` | This app’s retention days. |
| `config/app.php` | Name, env, debug, URL, key, locale. |
| `config/database.php` | PostgreSQL, SQLite, Redis connections. |
| `config/queue.php` | Queue driver. Default in this file is `database`; `.env` and the chart set `redis`. |
| `config/cache.php` | Cache driver. Scheduler locks use this store. |
| `config/session.php` | Session driver. The browser form needs a session for CSRF. |
| `config/logging.php` | Log channel. The chart sets `stderr`. |
| `config/filesystems.php` | Disks. This app stores the body in PostgreSQL, not on disk. |
| `config/auth.php`, `mail.php`, `services.php` | Skeleton defaults. Unused by the desk. |

### `database/` — schema and test data

| Path | Role |
|---|---|
| `database/migrations/2026_12_16_000000_create_documents_table.php` | The documents table and its indexes. |
| `database/migrations/0001_01_01_000000_create_users_table.php` | Skeleton users, password resets, sessions. |
| `database/migrations/0001_01_01_000001_create_cache_table.php` | Skeleton cache tables, used only if the cache driver is `database`. |
| `database/migrations/0001_01_01_000002_create_jobs_table.php` | Skeleton jobs tables, used only if the queue driver is `database`. |
| `database/factories/DocumentFactory.php` | Test rows, including `published()` and `scheduled()`. |
| `database/factories/UserFactory.php` | Skeleton. |
| `database/seeders/DatabaseSeeder.php` | `php artisan db:seed`. Not used by the desk or the chart. |

`migrate` records which files have run in the `migrations` table. The chart runs `migrate --force` because production refuses an interactive prompt.

### `resources/` — what the browser renders

| Path | Role |
|---|---|
| `resources/views/layouts/desk.blade.php` | Shared HTML shell: header, footer, stylesheet. |
| `resources/views/home.blade.php` | Home page. |
| `resources/views/documents/index.blade.php` | Document list. |
| `resources/views/documents/create.blade.php` | New-document page. Includes the shared form. |
| `resources/views/documents/edit.blade.php` | Edit page. Same form, with `@method('PUT')`. |
| `resources/views/documents/form.blade.php` | Shared fields: `@csrf`, `old()`, `@error`. |
| `resources/views/documents/show.blade.php` | One document. Refreshes while status is `received`. |
| `resources/views/documents/pager.blade.php` | Previous / next links for the paginator. |
| `resources/views/welcome.blade.php` | Laravel’s default welcome page. No route uses it. |
| `resources/css/app.css`, `resources/js/app.js` | Vite sources from the skeleton. The desk stylesheet is `public/css/desk.css`, so the image does not run `npm run build`. |

Blade compiles to PHP under `storage/framework/views`. You edit the `.blade.php` files, not the compiled copies.

### `public/` — the web root

Nginx `root` is this directory. A URL such as `/css/desk.css` is a file here. Anything else goes to `index.php`.

| Path | Role |
|---|---|
| `public/index.php` | Front controller. Every Laravel HTTP request starts here. |
| `public/css/desk.css` | The desk styles. |
| `public/favicon.ico`, `robots.txt`, `.htaccess` | Static leftovers. The chart serves this app with Nginx, not Apache. |

PHP files under `app/` are not downloadable, because they sit outside `public/`.

### `storage/` — writable runtime files

| Path | Role |
|---|---|
| `storage/logs/` | `laravel.log` when the log channel is a file. The chart logs to stderr instead. |
| `storage/framework/views/` | Compiled Blade. |
| `storage/framework/cache/` | File cache, if that driver is on. |
| `storage/framework/sessions/` | File sessions, if that driver is on. |
| `storage/app/` | Local uploaded files. Unused here. |
| `storage/framework/maintenance.php` | Created by `php artisan down`. `public/index.php` checks for it. |

The chart mounts `storage/framework`, `storage/logs`, `storage/app`, `bootstrap/cache`, and `/tmp` as writable volumes.

### `tests/` — checks

| Path | Role |
|---|---|
| `tests/Feature/` | HTTP and Artisan tests against the booted app. |
| `tests/Unit/ExampleTest.php` | Skeleton unit test. |
| `tests/TestCase.php` | Base test case. |
| `tests/bootstrap.php` | Creates an empty `.env` if needed, then loads Composer. PHPUnit warned when `.env` was missing. |
| `phpunit.xml` | Test environment: SQLite memory, `sync` queue, array session and cache. |

### Files at the project root

| Path | Role |
|---|---|
| `artisan` | `php artisan migrate`, `queue:work`, `schedule:run`, `test`, `route:list`. |
| `composer.json` / `composer.lock` | PHP packages. The lock file pins versions. |
| `.env.example` | Names of environment variables. Copy to `.env` for local use. |
| `.env` | Local values. Gitignored. Kind uses chart values instead. |
| `package.json`, `vite.config.js` | Frontend toolchain from the skeleton. Unused by the current image. |
| `Dockerfile` | Builds the PHP-FPM image. Composer install happens in a first stage. |
| `docker/` | `php-fpm.conf` (TCP 9000, `clear_env = no`), `php.ini`, Compose `nginx.conf`. |
| `docker-compose.yml` | Same process split as the chart, on one machine. |
| `deploy/kind/` | CNPG cluster, Redis manifest, chart values, install script. |
| `.dockerignore` | Keeps tests, `.env`, and `vendor` out of the build context. The image runs `composer install` itself. |
| `vendor/` | Installed packages. Not edited. Recreated by Composer. |

### Folders Laravel does not require

`app/Documents`, `app/Enums`, `docker/`, and `deploy/` are this project’s choices. A smaller Laravel app can keep the write logic in the controller. The skeleton folders — `app/Http`, `routes`, `config`, `database`, `public`, `resources`, `storage`, `tests` — are the ones you will see in almost every Laravel app.

## Request lifecycle

### Boot

`public/index.php` is the only PHP file Nginx sends to PHP-FPM. It loads Composer and `bootstrap/app.php`.

`bootstrap/app.php` does four things that matter here:

- `web: routes/web.php` — browser routes, with session and CSRF
- `api: routes/api.php` — JSON routes, prefixed with `/api`
- `commands: routes/console.php` — the schedule
- `health: '/up'` — the chart readiness check

It also trusts `X-Forwarded-*` from the proxy, and it renders exceptions as JSON when the URL is under `/api` or the client asked for JSON.

### Two HTTP doors, one write path

The browser and the API do not share controllers. They share the write and the update.

| Door | Route | Controller | Result |
|---|---|---|---|
| Home | `GET /` | `HomeController` | Blade view |
| List | `GET /documenten` | `DocumentPageController@index` | Blade view |
| Form | `GET /documenten/nieuw` | `DocumentPageController@create` | Blade view |
| Save from the form | `POST /documenten` | `DocumentPageController@store` | Redirect to the document |
| Edit form | `GET /documenten/{document}/bewerken` | `DocumentPageController@edit` | Blade view |
| Save an edit | `PUT /documenten/{document}` | `DocumentPageController@update` | Redirect to the document |
| One document | `GET /documenten/{document}` | `DocumentPageController@show` | Blade view |
| API list | `GET /api/documents` | `DocumentController@index` | JSON |
| API save | `POST /api/documents` | `DocumentController@store` | JSON `201` |
| API show | `GET /api/documents/{document}` | `DocumentController@show` | JSON |
| API update | `PUT` or `PATCH /api/documents/{document}` | `DocumentController@update` | JSON |

`/documenten/nieuw` is registered **before** `/documenten/{document}`. Otherwise Laravel would treat `nieuw` as a document id.

Both store actions type-hint the same two classes:

```php
public function store(StoreDocumentRequest $request, StoreDocument $store)
{
    $document = $store($request->validated());
}
```

That is the design: HTTP decides the response shape. `StoreDocument` decides what “save a document” means. `UpdateDocument` does the same for an edit.

### Form request

`StoreDocumentRequest` is a Laravel form request. `UpdateDocumentRequest` extends it, so an edit uses the same rules. Before the controller runs, Laravel:

1. Calls `authorize()`. This app returns `true`. There is no login.
2. Calls `prepareForValidation()`. An empty `publish_at` from the HTML form becomes `null`.
3. Runs `rules()`: title and body required, body at most 20000 characters, `publish_at` a date or empty.
4. On failure, redirects the browser back with errors, or returns `422` JSON for the API.

`$request->validated()` is the cleaned input. The controller does not read raw `$request->all()`.

The HTML form also sends `@csrf`. Browser routes use the `web` middleware group, so a POST or PUT without a valid CSRF token is rejected. HTML forms cannot send PUT, so the edit form posts with `@method('PUT')`. Laravel reads that hidden field and treats the request as PUT. The JSON API does not use that browser session check.

### Route model binding

`show(Document $document)` does not load the row by hand. The route parameter `{document}` makes Laravel find `Document` by id. A missing id becomes a 404 before the controller runs.

### Blade and the API resource

`DocumentPageController` returns `view(...)`. The templates live in `resources/views`. The layout is `layouts/desk.blade.php`. The show page adds a meta refresh while the status is still `received`, so the browser asks again until the worker has moved the row on.

`DocumentController` returns `DocumentResource`. A resource is the JSON shape: which fields leave the app, and how dates are formatted. The paginator becomes Laravel’s standard `data` / `links` / `meta` JSON.

`GET /api/documents?status=published` validates the status with `Rule::enum(DocumentStatus::class)` and filters the query with `when(...)`.

## Saving: transaction, then the job

`App\Documents\StoreDocument` is an invokable class. `__invoke` lets the controller call `$store($data)`.

```php
return DB::transaction(function () use ($data) {
    $document = Document::query()->create([
        'title' => $data['title'],
        'body' => $data['body'],
        'publish_at' => $data['publish_at'] ?? null,
        'status' => DocumentStatus::Received,
    ]);

    IndexDocument::dispatch($document->id)->afterCommit();

    return $document;
});
```

What to notice:

- The new row starts as `received`. Index fields stay empty.
- `create()` only writes attributes listed on the model. That list is the `#[Fillable]` attribute on `Document`. Extra input cannot sneak onto the row.
- The job receives **the id**, not the whole model. The worker loads the row later, so it sees the committed database state.
- `afterCommit()` delays the dispatch until the transaction commits. With Redis, a worker can pick the job up immediately. Without `afterCommit`, that worker could look up an id that is not committed yet and fail.
- If the insert throws, the transaction rolls back and the job is not dispatched.

The API store returns `$document->fresh()`. With `QUEUE_CONNECTION=sync`, the job has already updated the row, and the in-memory model is stale until `fresh()` reloads it. With Redis, `fresh()` still usually shows `received`, because the worker has not finished. That difference is visible in the tests versus the cluster.

## Updating: same queue path as a new document

`UpdateDocument` writes the new title, body, and `publish_at`. It then clears the index fields and sets `status` back to `received`, because the excerpt and word count belong to the old body. After commit it dispatches `IndexDocument` again. The worker does not care whether the row is new or edited.

A published or archived document therefore goes through `received` again. If the new `publish_at` is in the future, the indexer leaves it `scheduled`. If there is no future date, the indexer publishes it.

## The job and the indexer

`IndexDocument` implements `ShouldQueue`. That interface is what puts it on the queue instead of running it inline.

| Setting | Value | Why |
|---|---|---|
| `$tries` | 3 | A temporary failure is retried |
| `$timeout` | 30 | A stuck job is killed |
| `backoff()` | 5 seconds | Wait before the next try |
| `failed()` | marks `failed` | After the last try, the document shows the failure |

`handle(Indexer $indexer)` is resolved by the container, the same way a controller method is. The job stays thin. `Indexer` owns the rules:

1. Load the document or fail.
2. If the status is no longer `received`, stop. A retry after success must not index twice.
3. Count words, write a short excerpt, set `indexed_at`.
4. If `publish_at` is empty or already past, set `published` and `published_at`.
5. Otherwise set `scheduled` and leave publishing to the clock.

`failed()` calls `Indexer::markFailed()`, and that update only changes a row that is still `received`. A document that already moved on is left alone.

### Queue drivers

| `QUEUE_CONNECTION` | Where this app uses it | What happens |
|---|---|---|
| `redis` | Compose and the Kind chart | The request returns after the push. `queue:work` runs the job in another process. |
| `sync` | PHPUnit (`phpunit.xml`) | The job runs after commit, still inside the request. Tests can assert `published` without a worker. |

`sync` is the right test default and the wrong production default: the browser would wait for indexing.

The worker command in Compose and in the chart is `php artisan queue:work`. `--tries`, `--timeout`, and `--max-time` belong to the process. The job class still declares its own tries and timeout.

## The scheduler

A queue answers “do this soon, in the background.” The scheduler answers “do this when the clock says so.”

`routes/console.php`:

```php
Schedule::command('documents:publish-due')
    ->everyMinute()
    ->withoutOverlapping()
    ->onOneServer();

Schedule::command('documents:archive-expired')
    ->dailyAt('02:00')
    ->withoutOverlapping()
    ->onOneServer();
```

| Piece | Role |
|---|---|
| `documents:publish-due` | `PublishDueDocuments` calls `Publisher::publishDue()` |
| `documents:archive-expired` | `ArchiveExpiredDocuments` calls `Archiver::archiveExpired()` |
| `everyMinute` / `dailyAt('02:00')` | When the command is due |
| `withoutOverlapping()` | A cache lock stops a second copy starting while the first is still running |
| `onOneServer()` | A cache lock stops two scheduler replicas doing the same tick |

Those locks need a shared cache. The chart sets `CACHE_STORE=redis` for that reason.

`Publisher` updates every `scheduled` row whose `publish_at` is now or earlier. `Archiver` updates every `published` row whose `published_at` is older than `config('documents.retention_days')`. Both use one query `update()`, not a loop of model saves.

The scheduler does **not** index documents. Indexing is the job. The scheduler only publishes what is due and archives what is old. A document with no future `publish_at` is published by the indexer itself, so it does not wait for the next minute.

Compose runs `php artisan schedule:work`, which stays alive and calls the schedule. The chart runs `php artisan schedule:run` from a CronJob every minute. Laravel’s own docs say the same thing: one cron entry, and the schedule in the app decides the rest.

## Data design

### Migration

`database/migrations/2026_12_16_000000_create_documents_table.php` is the schema. `php artisan migrate` applies it. The chart runs that as a Job before the new pods take traffic.

Columns match the lifecycle: `status`, `word_count`, `excerpt`, `publish_at`, `published_at`, `indexed_at`, plus `created_at` and `updated_at`.

Indexes:

- `status` — list filters
- `(status, publish_at)` — the every-minute publish query
- `(status, published_at)` — the archive query

### Model

`Document` casts:

- `status` to `DocumentStatus`, so comparisons use the enum, not a loose string
- dates to Carbon instances, so `$document->publish_at->lessThanOrEqualTo(now())` works
- `word_count` to an integer

`DocumentFactory` builds rows for tests. `published()` and `scheduled()` are states, so a test can say `Document::factory()->scheduled(now()->subMinute())->create()` without repeating columns.

### Enum

`DocumentStatus` is a backed string enum. The database stores `published`. PHP sees `DocumentStatus::Published`. The API resource sends the string value.

## Configuration

| Name | Where | Used by |
|---|---|---|
| `APP_KEY` | secret / `.env` | Encrypted cookies and sessions |
| `DB_*` | env | PostgreSQL in Compose and Kind; SQLite memory in tests |
| `QUEUE_CONNECTION` | env | `redis` when deployed, `sync` in tests |
| `SESSION_DRIVER` | env | `redis` when deployed, so any web pod can read the session |
| `CACHE_STORE` | env | `redis` when deployed, for scheduler locks |
| `DOCUMENT_RETENTION_DAYS` | env, default 30 | `config/documents.php`, then `Archiver` |
| `APP_MAINTENANCE_STORE` | chart values | Must be `redis` here. Laravel’s default maintenance store is `database`. |

`.env` is for local secrets. Deployed pods get the same names as real environment variables. `config/*.php` is the only place application code should read them.

## Tests as a map of the design

Feature tests boot Laravel, run migrations on SQLite in memory, and call the app.

| Test | What it proves |
|---|---|
| `DocumentPageTest` | The Blade pages render, the form stores, an empty publish time is treated as absent, the edit form updates a document |
| `DocumentTest::test_store_dispatches_indexing_and_leaves_the_request_short` | With `Queue::fake()`, the API returns `received` and the job was pushed |
| `DocumentTest` publish / schedule cases | With the real `sync` queue, no date publishes, a future date stays `scheduled` |
| `DocumentTest` update cases | `PUT`/`PATCH` rewrite the row and dispatch indexing again |
| `ScheduleTest` | The two commands are registered, due rows publish, future rows wait, old rows archive |
| `ScheduleTest::test_the_every_minute_schedule_runs_publish_due` | `schedule:run` fires the minute command. It does not assert the database, because `schedule:run` starts a child process that cannot see SQLite `:memory:` |

`RefreshDatabase` gives each test an empty schema. `Queue::fake()` is how you prove “the request only dispatched” without running the job.

## Follow one document

This is the same logic as the sections above, in the order it happens.

### Save, then publish immediately

1. The browser opens `GET /documenten/nieuw`. `DocumentPageController@create` returns the form.
2. The form posts to `POST /documenten` with `@csrf`, title, and body. `publish_at` is empty, so the form request turns it into `null`.
3. `StoreDocument` inserts `status = received` and, after commit, dispatches `IndexDocument`.
4. The controller redirects to `GET /documenten/{id}` and flashes a notice into the session.
5. With Redis, the show page often still sees `received`. The template refreshes every 2 seconds.
6. The worker runs `Indexer`. Word count and excerpt are written. Because there is no future date, the status becomes `published`.
7. The next refresh shows `published`.

On the API, steps 2–4 are `POST /api/documents` and a JSON `201`. There is no redirect and no CSRF session.

### Edit, then index again

1. The browser opens `GET /documenten/{id}/bewerken`. The form is filled from the current row.
2. The form posts to `PUT /documenten/{id}` with `@csrf`, `@method('PUT')`, and the new fields.
3. `UpdateDocument` writes the new text, sets `received`, and dispatches `IndexDocument`.
4. The controller redirects to the show page. The worker indexes the new body.

On the API, steps 2–4 are `PUT` or `PATCH /api/documents/{id}` with the same JSON fields as store.

### Save, then wait for the clock

1. The same store path runs, but `publish_at` is in the future.
2. The indexer still runs. It writes the excerpt and sets `scheduled`, not `published`.
3. Every minute the CronJob runs `schedule:run`. When `documents:publish-due` is due, `Publisher` updates rows whose time has passed.
4. The document becomes `published` without another HTTP request.

A document with a future date therefore shows two different background mechanisms: the queue does the indexing soon, and the scheduler does the publishing later.

## Middleware, session, and Blade

### Middleware

Middleware runs around the controller. Laravel ships two groups that this app uses without redefining them:

| Group | Used by | What it adds |
|---|---|---|
| `web` | `routes/web.php` | Cookies, session, CSRF check, validation errors flashed back to the form |
| `api` | `routes/api.php` | No browser session. Failed validation becomes JSON `422`. |

`bootstrap/app.php` adds one middleware setting: trust the proxy. Nginx in the chart sends `X-Forwarded-*`. Without that trust, Laravel can think the request is plain HTTP on an internal host, and generated URLs or secure cookies come out wrong.

### Session and CSRF

The form is a normal browser POST. Laravel expects a CSRF token that matches the session. `@csrf` writes that hidden field. The session cookie is `documents-app-laravel-session` when `APP_NAME=Documents App Laravel`.

On Kind, `SESSION_DRIVER=redis`, so the session is not stored in the web pod. A second web replica could read the same session. `SESSION_SECURE_COOKIE=false` because the port-forward is plain HTTP.

After a successful store, the controller redirects and calls `->with('notice', ...)`. That is a flash value: it lives in the session for the next request only. The show page reads it with `session('notice')`.

If validation fails, Laravel redirects back to the form. `old('title')` restores what was typed. `@error('title')` prints the message.

### Blade

Blade is Laravel’s template language. This app uses a small part of it:

| Syntax | Role here |
|---|---|
| `@extends('layouts.desk')` | The page fills the shared shell |
| `@section` / `@yield` | Title and body |
| `{{ $document->title }}` | Escaped output |
| `{!! nl2br(e($document->body)) !!}` | Body is escaped first, then line breaks are kept |
| `route('documents.show', $document)` | URL from the route name, not a hard-coded path |
| `asset('css/desk.css')` | URL of a file under `public/` |
| `@foreach ($documents as $document)` | The list page |

Named routes matter when a URL changes: the templates keep calling `route('documents.index')`.

## Artisan commands that explain the running app

These are the commands that match this design. In the cluster, run them in the web or worker pod. Locally, Compose can `exec` the PHP service.

```bash
php artisan route:list
php artisan schedule:list
php artisan migrate:status
php artisan queue:work --once
php artisan documents:publish-due
php artisan documents:archive-expired
php artisan about
kubectl -n documents-app-laravel get deploy,cronjob,job
helm -n documents-app-laravel list
```

| Command | What you learn |
|---|---|
| `route:list` | Every HTTP door, including `/up` |
| `schedule:list` | The two clock tasks and when they next run |
| `migrate:status` | Whether the documents table migration has run |
| `queue:work --once` | One job, then exit. Useful when a document stays `received`. |
| `documents:publish-due` | The same publish step the scheduler runs |
| `about` | Drivers actually in use: database, cache, queue, session |
| `kubectl get deploy,cronjob,job` | Web, worker, scheduler CronJob, migrate and schedule Jobs |
| `helm list` | Chart `laravel-0.1.1` from `Tycho-1/helm-charts` |

If a new document stays `received`, the worker is the first place to look. If it stays `scheduled` after `publish_at`, the scheduler or `documents:publish-due` is the first place to look.

## How to read the code

A useful order:

1. `routes/web.php` and `routes/api.php` — the doors
2. `StoreDocumentRequest` — what input is allowed
3. `DocumentPageController` and `DocumentController` — HTTP only
4. `StoreDocument` — the transaction and the dispatch
5. `IndexDocument` and `Indexer` — background work and the status change
6. `routes/console.php`, `Publisher`, `Archiver` — clock work
7. `Document`, the migration, `DocumentStatus` — the row
8. `tests/Feature` — the same flows, asserted
9. Follow one document in the browser, then again with a future `publish_at`

After that, the framework pages that match this app are [lifecycle](https://laravel.com/docs/13.x/lifecycle), [routing](https://laravel.com/docs/13.x/routing), [controllers](https://laravel.com/docs/13.x/controllers), [validation](https://laravel.com/docs/13.x/validation), [Eloquent](https://laravel.com/docs/13.x/eloquent), [queues](https://laravel.com/docs/13.x/queues), [scheduling](https://laravel.com/docs/13.x/scheduling), and [HTTP tests](https://laravel.com/docs/13.x/http-tests).

## What this app leaves out

There is no login, no policy, no file upload, no outbound HTTP call, and no domain events. This app spends its complexity on the split between request, queue, and scheduler, because that is the split the Laravel chart runs.
