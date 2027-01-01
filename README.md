# tiho-reference-apps

[![documents-app-laravel](https://github.com/Tycho-1/tiho-reference-apps/actions/workflows/documents-app-laravel.yml/badge.svg)](https://github.com/Tycho-1/tiho-reference-apps/actions/workflows/documents-app-laravel.yml)
[![optionplot](https://github.com/Tycho-1/tiho-reference-apps/actions/workflows/optionplot.yml/badge.svg)](https://github.com/Tycho-1/tiho-reference-apps/actions/workflows/optionplot.yml)
[![observatory](https://github.com/Tycho-1/tiho-reference-apps/actions/workflows/observatory.yml/badge.svg)](https://github.com/Tycho-1/tiho-reference-apps/actions/workflows/observatory.yml)
[![go-wiki](https://github.com/Tycho-1/tiho-reference-apps/actions/workflows/go-wiki.yml/badge.svg)](https://github.com/Tycho-1/tiho-reference-apps/actions/workflows/go-wiki.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Kubernetes](https://img.shields.io/badge/Kubernetes-reference_apps-326CE5?logo=kubernetes&logoColor=white)](https://kubernetes.io/)
[![GHCR](https://img.shields.io/badge/GHCR-images-0F1689?logo=github&logoColor=white)](https://github.com/Tycho-1?tab=packages)

Reference applications for Kubernetes. Each app is a small, real program: source, tests, a Dockerfile, and deploy files. CI builds one image per app and publishes it to GHCR. The cluster itself does not live here.

Shared Helm charts stay in [helm-charts](https://github.com/Tycho-1/helm-charts). The banking microservices stay in [tiho-banking-platform](https://github.com/Tycho-1/tiho-banking-platform). Cluster platforms stay in the cloud reference-platform repos.

## Layout

```text
apps/
  <name>/                 # one folder per app
.github/workflows/        # one workflow per app, path-filtered
AGENTS.md                 # guide for coding agents; CLAUDE.md points to it
.claude/, .cursor/        # shared skills, rules, and hooks for Claude Code and Cursor
```

An app folder owns:

| Path | Purpose |
|---|---|
| source and tests | the program |
| `Dockerfile` | the image |
| `VERSION` | the release version |
| `deploy/` | Helm values, Kustomize, or a thin overlay for Kind |
| `README.md` | how to test, build, and run that app |

Each app stays independently buildable. It keeps its own lockfile if it has dependencies, its Dockerfile, and its deploy values. Shared charts are consumed by version from `helm-charts`. They are not vendored here. `optionplot`, `observatory`, and `go-wiki` still carry their own charts in `deploy/kind/chart`, until a shared chart for those shapes exists.

## Images

CI publishes to GHCR. The image name is the app name:

```text
ghcr.io/tycho-1/<app>:<git-sha>   # every change on main
ghcr.io/tycho-1/<app>:<version>   # a release tag
```

The version is in `apps/<app>/VERSION`. To release it, push the git tag `<app>/v<version>`. CI stops if the tag and the file differ. Use a new version for every release.

A cluster deploy pins a version or digest. Publishing a new image does not by itself roll a cluster.

The first GHCR package from a personal account is often private. After the first publish, set the package visibility to public if the image should be pullable without a login.

## CI

Each app gets its own workflow. The workflow runs when `apps/<app>/`, that workflow file, the shared scan action, or `trivy.yaml` changes.

| Job | When |
|---|---|
| lint, test, and render the chart, then build and scan the image | every pull request |
| the same, then push the image to GHCR | push to `main`, a manual run on `main`, or a release tag |

Actions are pinned to a commit, because a tag can be moved. The comment behind the hash is the version.

The image scan is Trivy. Policy is in `trivy.yaml`: HIGH and CRITICAL findings that have a fix fail the job. A failed scan does not publish.

## Add an app

1. Create `apps/<name>/` with source, tests, `Dockerfile`, `VERSION`, `deploy/`, and a README.
2. Add `.github/workflows/<name>.yml` with `paths:` for that folder.
3. Document the app in the table below.

Unit tests run in a container, so the laptop needs Docker and not the language toolchain. A local cluster install can build the image and load it into Kind. A shared environment should pull the GHCR image.

## Apps

| App | Stack | Image | Status |
|---|---|---|---|
| [documents-app-laravel](apps/documents-app-laravel/) | Laravel 13, PHP 8.6, PostgreSQL, Redis | `ghcr.io/tycho-1/documents-app-laravel` | Kind + Compose |
| [optionplot](apps/optionplot/) | Go 1.26, no dependencies | `ghcr.io/tycho-1/optionplot` | Kind + Compose |
| [observatory](apps/observatory/) | Scala 2.13, Spark 4.3, JDK 21 | `ghcr.io/tycho-1/observatory` | Kind + Compose |
| [go-wiki](apps/go-wiki/) | Go 1.26, PostgreSQL, OpenTelemetry | `ghcr.io/tycho-1/go-wiki` | Kind |

## Related

| Repo | Owns |
|---|---|
| [helm-charts](https://github.com/Tycho-1/helm-charts) | Laravel, Django, and other shared charts |
| [tiho-banking-platform](https://github.com/Tycho-1/tiho-banking-platform) | banking microservices |
| [aws-eks-reference-platform](https://github.com/Tycho-1/aws-eks-reference-platform) | EKS platform |
| [gcp-gke-reference-platform](https://github.com/Tycho-1/gcp-gke-reference-platform) | GKE platform |
| [az-aks-reference-platform](https://github.com/Tycho-1/az-aks-reference-platform) | AKS platform |

## License

[MIT](LICENSE)
