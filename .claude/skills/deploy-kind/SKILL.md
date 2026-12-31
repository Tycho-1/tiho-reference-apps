---
name: deploy-kind
description: Build documents-app-laravel and install or upgrade it on a local Kind cluster, then verify the rollout. Use when the user asks to deploy, install, upgrade, or roll out the app on Kind or tiho-test.
---

# Deploy to Kind

1. Run `/check-documents-app` first if the app changed.
2. Find the cluster with `kind get clusters`. If there are several and the user did not name one, ask.
3. Install:

   ```bash
   KIND_CLUSTER=<cluster> apps/documents-app-laravel/deploy/kind/install.sh
   ```

   The script needs the CloudNativePG operator. If it is missing, follow the README of the app.
4. Verify, always with an explicit context:

   ```bash
   K="kubectl --context kind-<cluster> -n documents-app-laravel"
   $K get deploy,cronjob,pod
   $K get deploy documents-app-laravel-web -o jsonpath='{.spec.template.spec.containers[*].image}'
   $K logs deploy/documents-app-laravel-worker-default --tail=20
   ```

5. For HTTP checks, port-forward to a free port, not 8080. The user may already forward 8080. Only send GET requests: this database has the user's documents.

The image tag is `VERSION` plus part of the image ID, so new code replaces the pods and an unchanged image does not. Tell the user to restart their own port-forward when the web pod was replaced.
