# tiho-reference-apps

Reference applications for the platform. Each app is a small, real program: source, tests, a Dockerfile, and Kubernetes deploy files. CI builds one image per app. The first run of an app is on a cluster, usually Kind. The cluster itself does not live here.

This repo is the app-code side of the lab. Cluster creation stays in the cloud Terraform repos. Add-ons and tenant onboarding stay in `platform-fleet-flux`. Shared Helm charts stay in [helm-charts](https://github.com/Tycho-1/helm-charts). The banking microservices stay in [tiho-banking-platform](https://github.com/Tycho-1/tiho-banking-platform).

## Layout

```text
apps/
  <name>/                 # one folder per app
.github/workflows/        # one workflow per app, path-filtered
```

An app folder owns:

| Path | Purpose |
|---|---|
| source and tests | the program |
| `Dockerfile` | the image |
| `deploy/` | Helm values, Kustomize, or a thin overlay for Kind |
| `README.md` | how to test, build, and run that app on Kubernetes |

Each app stays independently buildable. It keeps its own lockfile, Dockerfile, and deploy values. Shared charts are consumed by version from `helm-charts`. They are not vendored here.

## Images

CI publishes to GHCR. The image name is the app name:

```text
ghcr.io/tycho-1/<app>:<version>
ghcr.io/tycho-1/<app>:<git-sha>
```

GitOps pins the version tag. A code change rolls the cluster only when that tag changes.

## CI

Each app gets its own workflow. The workflow runs when `apps/<app>/` or that workflow file changes. A README-only change in another app does not rebuild this image.

| Job | When |
|---|---|
| test and build, no push | every pull request and every push |
| push to GHCR | push to `main` |

## Add an app

1. Create `apps/<name>/` with source, tests, `Dockerfile`, `deploy/`, and a README.
2. Add `.github/workflows/<name>.yml` with `paths:` for that folder.
3. Document the app in the table below.

Unit tests can run on the laptop. The running app is installed on Kubernetes: build or pull the image, load it into Kind if needed, then apply `deploy/`.

## Apps

| App | Stack | Image | Status |
|---|---|---|---|
| [documents-app-laravel](apps/documents-app-laravel/) | Laravel 13, PHP 8.4, PostgreSQL, Redis | `documents-app-laravel` | Kind + Compose |

## Related

| Repo | Owns |
|---|---|
| `platform-fleet-flux` | cluster add-ons, tenants, GitOps |
| `helm-charts` | Laravel, Django, and other shared charts |
| `tiho-banking-platform` | banking microservices, separate product repo |
| cloud `*-reference-platform` repos | VPC, cluster, Flux bootstrap |

## License

[MIT](LICENSE)
