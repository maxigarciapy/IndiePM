# StudioHub

Self-hosted project management for indie game teams. Go backend, TypeScript frontend, Postgres.

## Develop (any OS)

Requirements: Docker, VS Code with the **Dev Containers** extension.
On Windows, clone the repo inside WSL2 (not under `C:\`).

1. Open the folder in VS Code.
2. Run **Dev Containers: Reopen in Container** and wait for the first build.
3. In the container terminal: `make dev`
4. Open http://localhost:5173

Other commands: `make test`, `make build` (single binary at `bin/studiohub`).

## Deploy

1. `cp .env.example .env` and edit it.
2. `docker compose up -d --build`
3. Open `https://<your DOMAIN>`

Before the first deploy, commit `go.sum` and `web/package-lock.json` (created by the dev container setup).

## Layout

```
cmd/server/          entry point
internal/config/     env config + startup validation
internal/db/         connection, embedded SQL migrations
internal/server/     routes, middleware
web/                 Vite + TypeScript frontend (embedded into the binary)
.devcontainer/       dev environment
```
