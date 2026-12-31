---
name: add-app
description: Add a new reference application to this repository, with its own source, tests, Dockerfile, deploy files, and CI workflow. Use when the user asks to add, scaffold, or create another app under apps/.
---

# Add an app

Use `apps/documents-app-laravel` and its workflow as the example, and the checklist in `apps/README.md` as the list of what has to exist.

1. Create `apps/<name>/` with source, tests, a lockfile, `Dockerfile`, `.dockerignore`, `VERSION`, `deploy/`, and `README.md`. It has to build with only its own folder as context.
2. Copy `.github/workflows/documents-app-laravel.yml` to `<name>.yml`. Replace every app name: `paths`, the release tag, `IMAGE`, `LOCAL_IMAGE`, the working directories, and the SARIF `category`. Replace the PHP steps with those of the new stack. Keep the actions pinned to a commit.
3. Run as a non-root user in the image, and keep the code read-only for that user.
4. Consume shared Helm charts by version from `helm-charts`. Do not copy a chart into this repo.
5. Add the app to the tables in `README.md` and `apps/README.md`, and to `AGENTS.md`.
6. Verify: the tests pass, the image builds, and `actionlint` accepts the workflow:

   ```bash
   docker run --rm -v "$PWD:/repo" -w /repo rhysd/actionlint:latest
   ```

Do not add shared code between apps. Each app stays independent.
