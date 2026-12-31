---
name: check-documents-app
description: Lint and test documents-app-laravel in containers, on SQLite and PostgreSQL, with an optional Compose smoke test. Use after changing PHP, Composer, Docker, or Compose files in apps/documents-app-laravel, before a commit, or when the user asks whether the app still works.
---

# Check documents-app-laravel

Run from the repository root. It needs Docker and `jq`.

```bash
.claude/skills/check-documents-app/scripts/check.sh
```

Add `--smoke` after a change to the Dockerfile, Compose, the queue, or the schedule. It starts its own Compose project on a free port and removes it afterwards.

- The lock test is skipped on SQLite and has to pass on PostgreSQL.
- If Pint reports style errors, run `vendor/bin/pint` in the `documents-app-laravel-test` image.
- Fix what Larastan reports. Do not add a baseline or an ignore to get past it.

Report the first failing step with its output. Only say the app works when the script ends with `All checks passed.`
