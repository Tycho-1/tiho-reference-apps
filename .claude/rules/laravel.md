---
paths:
  - "apps/documents-app-laravel/**/*.php"
---

# documents-app-laravel

`ARCHITECTURE.md` in the app explains the reasons behind these rules.

- Controllers handle HTTP only. What the app does lives in `app/Documents`, and the browser and the API share it.
- Controllers use `$request->documentData()`, not `validated()`. It converts `publish_at` to UTC.
- The database and the API use UTC. Only the form and the pages use `config('documents.timezone')`.
- Code that reads a document and then changes it does so in a transaction with `lockForUpdate()`. An edit and the indexer can run at the same time.
- Jobs carry the document id and are dispatched with `afterCommit()`. They have to be safe to run twice.
- `routes/console.php` is the only schedule. Give every `withoutOverlapping()` a lifetime in minutes.
- Read the environment in `config/*.php` only. `env()` returns null once the config is cached.
- Do not edit a migration that has run. Add a new one.
- A bug fix comes with a test that fails without the fix. Behaviour that depends on PostgreSQL gets a test that skips on SQLite.
- Text in the UI is Dutch. Code, comments, and docs are English.
