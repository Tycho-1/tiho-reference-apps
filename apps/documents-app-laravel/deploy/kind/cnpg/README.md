# CNPG for documents-app-laravel

CloudNativePG cluster for the Kind install. Same split as banking: the operator stays on the platform, and this folder owns the `Cluster` CR.

| Piece | Location |
|---|---|
| Operator | `cnpg-system` on the cluster |
| Namespace | `cnpg-documents` |
| Cluster | `documents` |
| App database | `documents` |
| Read-write Service | `documents-rw.cnpg-documents.svc.cluster.local` |

`deploy/kind/install.sh` applies these files and waits until the cluster is Ready. Laravel schema still comes from `php artisan migrate`, not from CNPG init SQL.

Redis stays in `deploy/kind/data.yaml`. CNPG is PostgreSQL only.
