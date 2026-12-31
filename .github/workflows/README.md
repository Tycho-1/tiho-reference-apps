# Workflows

Add one file per app, for example `documents-app-laravel.yml`.

Limit the workflow with `paths:` so only that app rebuilds. Also retrigger when the shared scan action or `trivy.yaml` changes:

```yaml
on:
  pull_request:
    paths:
      - "apps/documents-app-laravel/**"
      - ".github/workflows/documents-app-laravel.yml"
      - ".github/actions/scan-image/**"
      - "trivy.yaml"
  push:
    branches: [main]
    paths:
      - "apps/documents-app-laravel/**"
      - ".github/workflows/documents-app-laravel.yml"
      - ".github/actions/scan-image/**"
      - "trivy.yaml"
```

The image job builds a local tag, scans it with Trivy, and only then publishes. Policy is `trivy.yaml` at the repo root: HIGH and CRITICAL, ignore unfixed, OS and library packages.

On `main`, the workflow logs in to GHCR with `GITHUB_TOKEN` and pushes the scanned image:

```text
ghcr.io/tycho-1/<app>:<version>
ghcr.io/tycho-1/<app>:<git-sha>
```

The job needs `permissions.packages: write` and `permissions.security-events: write`. Pull requests build and scan the image and do not push it.
