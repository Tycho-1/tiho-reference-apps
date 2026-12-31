#!/usr/bin/env bash
# Lint and test documents-app-laravel in containers. The laptop needs Docker, not PHP.
#   check.sh           Pint, Larastan, and the tests on SQLite and PostgreSQL
#   check.sh --smoke   also start the Compose stack and follow one document through the worker
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../../.." && pwd)"
cd "$ROOT/apps/documents-app-laravel"

IMAGE=documents-app-laravel-test
RUN_ID="docs-check-$$"
SMOKE_STARTED=""
OVERRIDE="$(mktemp --suffix=.yml)"

compose() { docker compose -p "$RUN_ID" -f docker-compose.yml -f "$OVERRIDE" "$@"; }

cleanup() {
  if [[ -n "$SMOKE_STARTED" ]]; then compose down -v >/dev/null 2>&1 || true; fi
  docker rm -f "$RUN_ID-pg" >/dev/null 2>&1 || true
  docker network rm "$RUN_ID" >/dev/null 2>&1 || true
  rm -f "$OVERRIDE"
}
trap cleanup EXIT

php_run() {
  docker run --rm --network "$RUN_ID" -u "$(id -u):$(id -g)" \
    -e HOME=/tmp -e COMPOSER_HOME=/tmp/composer "${ENV[@]}" \
    -v "$PWD:/app" -w /app "$IMAGE" "$@"
}

ENV=(-e LC_ALL=C)
docker build -q -t "$IMAGE" -f docker/cli.Dockerfile . >/dev/null
docker network create "$RUN_ID" >/dev/null

echo "== composer install"
php_run composer install --no-interaction --quiet
echo "== lint"
php_run composer lint
echo "== tests on SQLite"
php_run php artisan test --compact

echo "== tests on PostgreSQL"
docker run -d --name "$RUN_ID-pg" --network "$RUN_ID" \
  -e POSTGRES_USER=documents -e POSTGRES_PASSWORD=documents -e POSTGRES_DB=documents \
  postgres:16-alpine >/dev/null
for _ in $(seq 30); do
  if docker exec "$RUN_ID-pg" pg_isready -q -h 127.0.0.1 -U documents -d documents; then break; fi
  sleep 1
done
ENV+=(-e DB_CONNECTION=pgsql -e "DB_HOST=$RUN_ID-pg" -e DB_PORT=5432
  -e DB_DATABASE=documents -e DB_USERNAME=documents -e DB_PASSWORD=documents)
php_run php artisan test --compact

if [[ "${1:-}" == "--smoke" ]]; then
  echo "== smoke test"
  # Docker picks a free port. 8080 is often a port-forward to the real Kind app.
  printf 'services:\n  nginx:\n    ports: !override\n      - "127.0.0.1::8080"\n' > "$OVERRIDE"
  SMOKE_STARTED=1
  compose up --build -d --quiet-pull >/dev/null 2>&1 || { compose logs --tail=30; exit 1; }
  base="http://$(compose port nginx 8080)"
  curl -sf --retry 30 --retry-delay 1 --retry-all-errors -o /dev/null "$base/up"
  if [[ "$(curl -sf "$base/api/documents" | jq '.data | length')" != 0 ]]; then
    echo "The test stack is not empty, so this is not the test stack. Stopping." >&2
    exit 1
  fi
  id="$(curl -sf -H 'Content-Type: application/json' -H 'Accept: application/json' \
    -d '{"title":"Smoke","body":"one two three"}' "$base/api/documents" | jq .data.id)"
  status=""
  for _ in $(seq 20); do
    status="$(curl -sf "$base/api/documents/$id" | jq -r .data.status)"
    if [[ "$status" == published ]]; then break; fi
    sleep 1
  done
  if [[ "$status" != published ]]; then
    echo "The document is still '$status'." >&2
    compose logs --tail=30 worker >&2
    exit 1
  fi
  echo "Stored, indexed by the worker, and published."
fi

echo "All checks passed."
