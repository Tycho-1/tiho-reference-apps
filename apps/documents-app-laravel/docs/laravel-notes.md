# Laravel notes for documents-app-laravel

A guided tour for readers who are new to Laravel. The design decisions of this app are in [ARCHITECTURE.md](../ARCHITECTURE.md), and the start commands are in [README.md](../README.md). Paths are relative to `apps/documents-app-laravel/`.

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
  database/            schema, factories
  public/              the only directory the web server exposes
  resources/           Blade templates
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
| `app/Http/Requests/UpdateDocumentRequest.php` | Same rules as store for `PUT`. `PATCH` accepts any subset of the fields. |
| `app/Http/Resources/DocumentResource.php` | JSON shape for one document. `DocumentSummaryResource` is the list row, without the body. |
| `app/Documents/` | Application actions: `StoreDocument`, `UpdateDocument`, `Indexer`, `Requeuer`, `Publisher`, `Archiver`. Controllers, the job, and the commands call these. Laravel does not require this folder name. It is this app’s place for “what the desk does.” |
| `app/Jobs/IndexDocument.php` | Queued job. Stores the document id, retries, marks failure. |
| `app/Console/Commands/` | Artisan commands `documents:publish-due`, `documents:requeue-stale`, and `documents:archive-expired`. Laravel discovers commands in this directory. |
| `app/Models/Document.php` | Eloquent model for the `documents` table. |
| `app/Enums/DocumentStatus.php` | The five status values. |
| `app/Providers/AppServiceProvider.php` | Defines the API rate limit. No bindings: Laravel already resolves the concrete classes the controllers and jobs ask for. |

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
| `routes/console.php` | Schedule | The three scheduled commands. This is Laravel 11+ style: the schedule lives in a routes file, not in a kernel class. |

`php artisan route:list` prints the HTTP routes. `php artisan schedule:list` prints the schedule.

### `config/` — settings

Each file returns an array. Application code calls `config('queue.default')` or `config('documents.retention_days')`.

| File | Why it is here |
|---|---|
| `config/documents.php` | This app’s retention days, desk timezone, and requeue wait. |
| `config/app.php` | Name, env, debug, URL, key, locale. |
| `config/database.php` | PostgreSQL, SQLite, Redis connections. |
| `config/queue.php` | Queue driver. Default in this file is `database`; `.env` and the chart set `redis`. |
| `config/cache.php` | Cache driver. Scheduler locks use this store. |
| `config/session.php` | Session driver. The browser form needs a session for CSRF. |
| `config/logging.php` | Log channel. The chart sets `stderr`. |
| `config/filesystems.php` | Disks. This app stores the body in PostgreSQL, not on disk. |
| `config/mail.php`, `services.php` | Skeleton defaults. Unused by the desk. |

### `database/` — schema and test data

| Path | Role |
|---|---|
| `database/migrations/2026_12_16_000000_create_documents_table.php` | The documents table and its indexes. |
| `database/migrations/0001_01_01_000000_create_users_table.php` | Skeleton users, password resets, sessions. Unused, but kept because existing databases already ran it. |
| `database/migrations/0001_01_01_000001_create_cache_table.php` | Skeleton cache tables, used only if the cache driver is `database`. |
| `database/migrations/0001_01_01_000002_create_jobs_table.php` | Skeleton jobs tables, used only if the queue driver is `database`. |
| `database/factories/DocumentFactory.php` | Test rows, including `published()` and `scheduled()`. |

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
| `VERSION` | The release version. CI and the Kind install read it. |
| `phpstan.neon` | Larastan level and paths. |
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

It also trusts `X-Forwarded-*` from the proxy, limits the API to 120 requests a minute per client address, and it renders exceptions as JSON when the URL is under `/api` or the client asked for JSON.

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
    $document = $store($request->documentData());
}
```

That is the design: HTTP decides the response shape. `StoreDocument` decides what “save a document” means. `UpdateDocument` does the same for an edit.

### Form request

`StoreDocumentRequest` is a Laravel form request. `UpdateDocumentRequest` extends it, so a `PUT` uses the same rules. A `PATCH` may leave fields out, and those keep their value. Before the controller runs, Laravel:

1. Calls `authorize()`. This app returns `true`. There is no login.
2. Calls `prepareForValidation()`. An empty `publish_at` from the HTML form becomes `null`.
3. Runs `rules()`: title and body required, body at most 20000 characters, `publish_at` a date or empty.
4. On failure, redirects the browser back with errors, or returns `422` JSON for the API.

`$request->documentData()` is the validated input with `publish_at` converted to UTC. The controller does not read raw `$request->all()`.

The HTML form also sends `@csrf`. Browser routes use the `web` middleware group, so a POST or PUT without a valid CSRF token is rejected. HTML forms cannot send PUT, so the edit form posts with `@method('PUT')`. Laravel reads that hidden field and treats the request as PUT. The JSON API does not use that browser session check.

### Route model binding

`show(Document $document)` does not load the row by hand. The route parameter `{document}` makes Laravel find `Document` by id. A missing id becomes a 404 before the controller runs.

### Blade and the API resource

`DocumentPageController` returns `view(...)`. The templates live in `resources/views`. The layout is `layouts/desk.blade.php`. The show page adds a meta refresh while the status is still `received`, so the browser asks again until the worker has moved the row on.

`DocumentController` returns `DocumentResource`. The list returns `DocumentSummaryResource`, which has no body. A resource is the JSON shape: which fields leave the app, and how dates are formatted. The paginator becomes Laravel’s standard `data` / `links` / `meta` JSON.

`GET /api/documents?status=published` validates the status with `Rule::enum(DocumentStatus::class)` and filters the query with `when(...)`.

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
php artisan documents:requeue-stale
php artisan documents:archive-expired
php artisan about
kubectl -n documents-app-laravel get deploy,cronjob,job
helm -n documents-app-laravel list
```

| Command | What you learn |
|---|---|
| `route:list` | Every HTTP door, including `/up` |
| `schedule:list` | The three clock tasks and when they next run |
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
6. `routes/console.php`, `Requeuer`, `Publisher`, `Archiver` — clock work
7. `Document`, the migration, `DocumentStatus` — the row
8. `tests/Feature` — the same flows, asserted
9. Follow one document in the browser, then again with a future `publish_at`

After that, the framework pages that match this app are [lifecycle](https://laravel.com/docs/13.x/lifecycle), [routing](https://laravel.com/docs/13.x/routing), [controllers](https://laravel.com/docs/13.x/controllers), [validation](https://laravel.com/docs/13.x/validation), [Eloquent](https://laravel.com/docs/13.x/eloquent), [queues](https://laravel.com/docs/13.x/queues), [scheduling](https://laravel.com/docs/13.x/scheduling), and [HTTP tests](https://laravel.com/docs/13.x/http-tests).
