# Apps

Each subdirectory is one reference application.

Copy this checklist when adding an app:

- [ ] `apps/<name>/` with source and tests
- [ ] `Dockerfile`
- [ ] `VERSION`
- [ ] `deploy/` for Kind (Helm values, Kustomize, or a thin overlay)
- [ ] `apps/<name>/README.md` with the Kubernetes run path
- [ ] `.github/workflows/<name>.yml` with path filters, including `trivy.yaml` and `.github/actions/scan-image/**`
- [ ] row in the root README apps table

| App | README |
|---|---|
| `documents-app-laravel` | [documents-app-laravel/README.md](documents-app-laravel/README.md) |
| `optionplot` | [optionplot/README.md](optionplot/README.md) |
| `observatory` | [observatory/README.md](observatory/README.md) |
| `go-wiki` | [go-wiki/README.md](go-wiki/README.md) |
