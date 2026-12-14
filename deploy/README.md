# CI/CD setup

Push to `test` → builds, dockerizes, pushes to Docker Hub, deploys to 172.17.0.100 as the **test** stack (backend :8001, frontend :3001).
Push to `main` → same, deployed as the **prod** stack (backend :8000, frontend :3000).

Workflows: `.github/workflows/deploy-test.yml`, `.github/workflows/deploy-main.yml`.

## One-time server setup (172.17.0.100)

The pipeline creates its own deploy directories (`~/dpm-test`, `~/dpm-prod`) and its own database (a Postgres container + volume per environment, managed entirely by `docker compose`) — nothing to set up by hand there.

The only prerequisites that have to exist on the box already, because they're outside what a remote script can safely bootstrap:

- Docker + the Docker Compose plugin installed, with `SSH_USER` in the `docker` group (so it doesn't need sudo for `docker compose`).
- Password auth enabled in `/etc/ssh/sshd_config` (`PasswordAuthentication yes`, then `sudo systemctl restart sshd`) — many hardened setups disable it by default.

Once those two are true, every push to `test` or `main` is fully self-contained: directory creation, `.env` generation, database creation/migration, and container rollout all happen automatically.

## GitHub repo secrets (Settings → Secrets and variables → Actions)

| Secret | Purpose |
|---|---|
| `DOCKERHUB_USERNAME` | Docker Hub username, used as image namespace |
| `DOCKERHUB_TOKEN` | Docker Hub access token (Account Settings → Security) |
| `SSH_HOST` | `172.17.0.100` |
| `SSH_USER` | deploy user on the server |
| `SSH_PASSWORD` | that user's SSH login password |
| `SSH_PORT` | optional, defaults to 22 |
| `TEST_POSTGRES_USER`, `TEST_POSTGRES_PASSWORD`, `TEST_POSTGRES_DB` | test DB credentials |
| `TEST_SECRET_KEY` | JWT signing secret for the test backend |
| `PROD_POSTGRES_USER`, `PROD_POSTGRES_PASSWORD`, `PROD_POSTGRES_DB` | prod DB credentials |
| `PROD_SECRET_KEY` | JWT signing secret for the prod backend |

Use different values for the `TEST_*` and `PROD_*` secrets so the two environments don't share a database or signing key.

Recommended: create a GitHub Environment named `production` (Settings → Environments) and require manual approval on it, so the `deploy` job in `deploy-main.yml` pauses for a reviewer before touching the prod stack.

## What each push does

1. `backend-checks` — `go build`/`go test` the backend.
2. `frontend-checks` — `pnpm build` the frontend (with the environment's `NEXT_PUBLIC_API_BASE_URL` baked in — this is a Next.js build-time value, so test and prod need separate image builds, not just separate env vars at runtime).
3. `build-and-push` — builds both Docker images and pushes `dpm-backend:test`/`dpm-frontend:test` (or `:prod`), plus a `<env>-<sha>` tag for rollback.
4. `deploy` — creates `~/dpm-test` or `~/dpm-prod` on the server if missing, copies the right `deploy/docker-compose.*.yml` into it, writes a `.env` there from secrets, then `docker compose pull && docker compose up -d`. Each environment runs its own Postgres container and named volume, created automatically on first run, so test and prod data never mix and there's nothing to provision by hand.

## Rollback

```bash
ssh <user>@172.17.0.100
cd ~/dpm-prod   # or ~/dpm-test
docker compose pull <image>:prod-<old-sha>   # pick a prior tag from Docker Hub
# edit docker-compose.yml image: line to that tag, or re-tag it :prod and push
docker compose up -d
```
