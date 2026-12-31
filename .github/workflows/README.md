# Workflows

Add one file per app, for example `documents-app-laravel.yml`.

Limit the workflow with `paths:` so only that app rebuilds:

```yaml
on:
  pull_request:
    paths:
      - "apps/documents-app-laravel/**"
      - ".github/workflows/documents-app-laravel.yml"
  push:
    branches: [main]
    paths:
      - "apps/documents-app-laravel/**"
      - ".github/workflows/documents-app-laravel.yml"
```
