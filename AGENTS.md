# tiho-reference-apps

Reference applications for Kubernetes. Each app under `apps/` is independent: its own source, lockfile if it has dependencies, Dockerfile, deploy files, and workflow. The cluster and the shared Helm charts live in other repos (see `README.md`).

| App | Stack | Design |
|---|---|---|
| `apps/documents-app-laravel` | Laravel 13, PHP 8.6, PostgreSQL, Redis | `apps/documents-app-laravel/ARCHITECTURE.md` |
| `apps/optionplot` | Go 1.26, no dependencies | `apps/optionplot/ARCHITECTURE.md` |
| `apps/observatory` | Scala 2.13, Spark 4.3, JDK 21 | `apps/observatory/ARCHITECTURE.md` |
| `apps/go-wiki` | Go 1.26, PostgreSQL, OpenTelemetry | `apps/go-wiki/ARCHITECTURE.md` |

## Working here

- PHP, Composer, Go, Java, and sbt run in containers. Do not install them on the laptop. `/check-documents-app` runs lint and all tests.
- Port 8080 on localhost is often a port-forward to the real app on Kind. Never send test requests there. Start a test stack on a free port, and check that it is yours before you write to it.
- Use `kubectl --context` and `helm --kube-context`. The Kind cluster `tiho-test` also runs unrelated apps.
- Do not commit or push unless asked. A push to `main` publishes an image.
- Never commit secrets. `.env` and `values.local.yaml` stay local.
- Update the README and `ARCHITECTURE.md` of the app in the same change as the behaviour they describe.

## Skills

- `/check-documents-app`: lint, tests on SQLite and PostgreSQL, optional smoke test
- `/deploy-kind`: install or upgrade on Kind, and verify
- `/release-app`: publish a version to GHCR
- `/add-app`: add another reference application

## Where the agent files live

Claude Code and Cursor share this guide, the skills in `.claude/skills/`, and the hook scripts in `.claude/hooks/`. `.claude/settings.json` and `.cursor/hooks.json` connect the hooks. The rules exist twice, because the two tools need different headers: when you change `.claude/rules/<name>.md`, change `.cursor/rules/<name>.mdc` as well.
