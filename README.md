# MangaWeb 4

**MangaWeb 4** is a self-hosted web application for browsing and reading your manga collection. It is made of two services that communicate over gRPC.

| Directory                                   | Description                                                                                           |
| ------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| [`frontend/`](frontend/README.md)           | SvelteKit 3 web application (PWA). Handles the UI, authentication (Better Auth), and the web API.     |
| [`backend/`](backend/README.md)             | Go gRPC server. Scans the library, serves manga data and images, and stores its data in PostgreSQL.   |
| [`grpc/`](grpc)                             | Protobuf (`*.proto`) schema shared by the frontend and the backend.                                   |
| [`.devcontainer/`](.devcontainer/README.md) | Dev container: toolchains, PostgreSQL, and a Dex OIDC provider.                                       |
| [`api-testing/`](api-testing)               | [REST Client](https://marketplace.visualstudio.com/items?itemName=humao.rest-client) request samples. |

## Architecture

```
Browser ──HTTP──▶ frontend (SvelteKit, :3000 / :5173 in dev) ──gRPC──▶ backend (Go, :8972) ──▶ PostgreSQL
                         │                                                                          ▲
                         └──────────────── Better Auth (`auth` schema) ─────────────────────────────┘
```

- The frontend authenticates users with an OpenID Connect provider through [Better Auth](https://www.better-auth.com/), and stores its data in a separate `auth` schema of the same PostgreSQL database (`MANGAWEB_DB`). The manga data in the `public` schema belongs exclusively to the backend, which manages it with [ent](https://entgo.io/); the frontend never accesses it.
- The gRPC schema in [`grpc/`](grpc) is the contract between the two services. Generated code is committed separately in each service (`backend/grpc` and `frontend/src/lib/grpc`). If you change a `*.proto` file, regenerate the code on both sides, otherwise the two services might be out-of-sync and fail to communicate.

## Docker images

Images are built by the GitHub Actions workflows in [`.github/workflows`](.github/workflows) and published to Docker Hub and GitHub Container Registry (GHCR).

| Service | Docker Hub | GHCR |
| --- | --- | --- |
| Backend | `wutipong/mangaweb4-backend` | `ghcr.io/wutipong/mangaweb4-backend` |
| Frontend | `wutipong/mangaweb4-frontend` | `ghcr.io/wutipong/mangaweb4-frontend` |

The backend listens on port `8972`, and the frontend on port `3000`.

## Requirements

- PostgreSQL. The database user needs enough privileges to create tables and indexes. The backend and the frontend share one database (`MANGAWEB_DB`) but use separate schemas: `public` for the backend and `auth` for the frontend. The backend creates and migrates its own schema, and the frontend applies Better Auth's migrations on startup.
- An OpenID Connect provider (e.g. [Dex](https://dexidp.io/) or [Authentik](https://goauthentik.io/)).
- A directory containing your manga library, which is readable by the backend.

## Configuration

Each service is configured with environment variables. See the service's README for the full list.

- [Frontend configuration](frontend/README.md#configurations)
- [Backend configuration](backend/README.md#configurations)

The following settings must be consistent between the services.

| Setting             | Frontend      | Backend            |
| ------------------- | ------------- | ------------------ |
| gRPC server address | `BACKEND_URL` | `MANGAWEB_ADDRESS` |

## Development

The recommended development environment is the [dev container](.devcontainer/README.md). It installs every required tool (Go, Bun, `protoc`, libvips, ...) and starts PostgreSQL and a Dex OIDC provider with matching environment variables, so no extra setup is needed.

1. Install [Docker](https://www.docker.com/) and the VS Code **Dev Containers** extension.
2. Open this repository in VS Code and run **Dev Containers: Reopen in Container**.
3. Start the backend: `cd backend && go run . -environment dev`
4. Start the frontend: `cd frontend && bun install && bun run dev`
5. Open `http://localhost:5173` and sign in with `admin@example.com` / `password`.

See the [frontend](frontend/README.md#development) and [backend](backend/README.md#development) READMEs for service-specific instructions.

## License

Released under the MIT License. See [`frontend/LICENSE`](frontend/LICENSE) and [`backend/LICENSE`](backend/LICENSE).
