---
paths:
  - ".github/**"
  - "trivy.yaml"
  - "apps/*/Dockerfile"
  - "apps/*/docker-compose.yml"
  - "apps/*/docker/**"
  - "apps/*/deploy/**"
---

# CI, images, and deploy files

- Pin every action to a commit and put the version in a comment behind it.
- An image is scanned before it is pushed. Do not loosen `trivy.yaml` to get a build through.
- The version lives in `apps/<app>/VERSION` only. Do not write it into a workflow, values file, or script.
- Only a release tag `<app>/v<version>` publishes a version. `main` publishes the commit tag.
- When a workflow starts to use a new shared file, add that file to its `paths`.
- Code in the image belongs to root. Only `storage` and `bootstrap/cache` are writable for UID 33.
- Leave the PHP-FPM pool of the chart off. The image has its own `[www]` pool, and a second one stops PHP-FPM.
- Passwords in `deploy/kind` and Compose are for local use only. `APP_KEY` for Kind stays in `values.local.yaml`, which Git ignores.
- `install.sh` has to pass `shellcheck`, and workflows have to pass `actionlint`.
