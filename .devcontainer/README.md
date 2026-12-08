# Dev Container

A ready-to-use development environment for the whole MangaWeb4 project: the Go backend, the SvelteKit
frontend, a PostgreSQL 17 service, and a Dex OpenID Connect provider. For an overview of the project, see
the [top-level README](../README.md).

## What's included

| Component        | Details                                                                                                |
| ---------------- | ------------------------------------------------------------------------------------------------------ |
| **app** service  | Go toolchain, Bun, `protoc` + Go/gRPC plugins, `ent`, `vipsgen`, libvips, Caddy, `psql` client         |
| **db** service   | PostgreSQL 17 (alpine), user/pass `postgres`/`password`                                                |
| **oidc** service | [Dex](https://dexidp.io/) OIDC provider (`dex-config.yaml`), proxied by Caddy as `oidc.localhost:5556` |
| VS Code exts     | Go, Docker, SQLTools (+ PostgreSQL driver), Protobuf, Svelte, Tailwind CSS, Prettier, REST Client      |

## Getting started

1. Install [Docker](https://www.docker.com/) and the VS Code
   **Dev Containers** extension.
2. Open this repository in VS Code and run **"Dev Containers: Reopen in Container"**.
3. On first launch the container builds and PostgreSQL starts with a persistent volume. Caddy is started
   automatically to proxy the OIDC provider.

## Environment

The app service is pre-configured through environment variables (see `devcontainer.json` /
`docker-compose.yml`), so neither service needs a `.env` file:

```sh
# Shared by the backend and the frontend
MANGAWEB_DB=postgres://postgres:password@db:5432/manga?sslmode=disable

# Backend
MANGAWEB_ADDRESS=:8972
MANGAWEB_DEBUG=true

# Frontend
OIDC_PROVIDER_ID=dex
OIDC_CLIENT=mangaweb4
OIDC_SECRET=mangaweb4-secret
OIDC_DISCOVERY_URL=http://oidc.localhost:5556/.well-known/openid-configuration
BETTER_AUTH_SECRET=<development secret>
BETTER_AUTH_URL=http://localhost:5173
```

The `psql` client is configured (`PGHOST`, `PGUSER`, ...), so from inside the container you can connect to the `manga` database with `psql`.

The backend creates and migrates its own schema on startup via `ent`
(`backend/database/database.go`), and the frontend applies Better Auth's migrations in the separate `auth` schema, so no manual table
creation is required. Extensions and any seed data can be added to `.devcontainer/initdb/`.

## Running the services

```sh
# Backend
cd backend
go run . -environment dev

# Frontend (in another terminal)
cd frontend
bun install
bun run dev
```

The frontend dependencies and the Playwright Chromium browser are installed automatically when the
container is created. Run the end-to-end tests with `bun run test` from the `frontend` directory.

Open `http://localhost:5173` and sign in with a Dex test account: `admin@example.com` or
`user@example.com` (password `password` for both).

## Ports

| Port | Service                |
| ---- | ---------------------- |
| 5173 | Frontend (application) |
| 8972 | Backend gRPC server    |
| 5432 | PostgreSQL             |
| 5556 | Dex OIDC provider      |

## Resetting the database

```sh
docker compose -f .devcontainer/docker-compose.yml down -v
```

This removes the `postgres-data` volume; the next start re-runs the scripts in
`.devcontainer/initdb/`.
