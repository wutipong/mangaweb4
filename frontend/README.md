# MangaWeb 4 Frontend

## Configurations

**MangaWeb 4** can be configured using environment variables. They are declared and validated in [`src/env.ts`](src/env.ts) using SvelteKit 3's `defineEnvVars`, and are read in server code from `$app/env/private`. Below are the variables and their default values.

```sh
BACKEND_URL=localhost:8972
HOMEPAGE=BROWSE # can be either 'BROWSE' or 'TAG_LIST'

DEFAULT_BROWSE_SORT_FIELD=CREATION_TIME # can be either 'NAME', 'CREATION_TIME', 'PAGECOUNT', 'ITEMCOUNT', or 'LAST_UPDATE'
DEFAULT_BROWSE_SORT_ORDER= # can be either 'ASCENDING' or 'DESCENDING'
DEFAULT_TAG_SORT_FIELD=LAST_UPDATE # same values as DEFAULT_BROWSE_SORT_FIELD
DEFAULT_TAG_SORT_ORDER= # can be either 'ASCENDING' or 'DESCENDING'

MANGAWEB_DB=postgres://postgres:password@db:5432/postgres?sslmode=disable

BETTER_AUTH_SECRET=<Secret used to sign sessions>
BETTER_AUTH_URL=<Public base URL of the frontend>
```

If a sort order is not set, it is chosen from the sort field: `ASCENDING` for `NAME`, `DESCENDING` otherwise.

**MangaWeb 4** also supports reading environment variables from `.env` file at run time.

## Authentication

**MangaWeb 4** uses [Better Auth](https://www.better-auth.com/) for authentication. Sessions and user data are stored in the `auth` schema of the PostgreSQL database set by `MANGAWEB_DB`. When the production server starts, the required database migrations are applied automatically.

Every page except `/` and `/login` requires a valid session, and pages under `/admin` require a user with the `admin` role. API keys are also supported for authenticating API requests.

`BETTER_AUTH_SECRET` and `BETTER_AUTH_URL` must be set for production use.

### OpenID Connect Authentication

Users sign in through an OpenID Connect provider, configured via Better Auth's generic OAuth plugin using the provider's discovery document. **MangaWeb 4** has been tested with [Dex](https://dexidp.io/) and [Authentik](https://goauthentik.io/). Other kind of provider might or might not work. Feel free to open an issue if you have problems setting up your OIDC provider of choice.

Set the following environment variables to configure the provider. The defaults below are intended for local development only.

```sh
OIDC_PROVIDER_ID=dex
OIDC_CLIENT=mangaweb4
OIDC_SECRET=mangaweb4-secret
OIDC_DISCOVERY_URL=http://oidc.localhost:5556/.well-known/openid-configuration
```

The requested scopes are `openid`, `email`, and `profile`.

## Development

**MangaWeb 4** uses the [Bun](https://bun.com/) runtime, [SvelteKit 3](https://svelte.dev/docs/kit/introduction), and TypeScript 6.

### Development environment

The recommended development environment is the [Dev Container](../.devcontainer/README.md) at the root of the repository. Install [Docker](https://www.docker.com/) and the VS Code **Dev Containers** extension, open the repository in VS Code, and run **Dev Containers: Reopen in Container**.

The dev container is built from `.devcontainer/devcontainer.json` and `.devcontainer/docker-compose.yml`, and provides:

- **Toolchain**: Bun, Go, `protoc` with the Go gRPC plugins, `psql`, libvips, and Caddy. No manual `protoc` installation is needed to generate the frontend's gRPC code.
- **PostgreSQL 17** (`db` service), used both by the backend and by Better Auth (`MANGAWEB_DB`).
- **[Dex](https://dexidp.io/) OIDC provider** (`oidc` service), pre-configured for sign-in. Caddy is started automatically (`postStartCommand`) to proxy `:5556` to the `oidc` service, so the provider is reachable as `oidc.localhost:5556` from inside the container. The test accounts are `admin@example.com` and `user@example.com`, both with the password `password`.
- **Pre-set environment variables**: `MANGAWEB_DB`, `BETTER_AUTH_SECRET`, `BETTER_AUTH_URL`, and the `OIDC_*` variables (matching the Dex configuration) are already set, so the frontend can run with no `.env` file.
- **VS Code extensions and settings**: Svelte, Tailwind CSS, Prettier (format on save), Protobuf, SQLTools, and REST Client.
- **Forwarded ports**: `5173` (application), `8972` (backend gRPC server), `5432` (PostgreSQL), and `5556` (OIDC provider).

To use the application, start the backend from the `backend` directory with `go run . -environment dev`, then start the frontend as described in [Running MangaWeb 4](#running-mangaweb-4) and open `http://localhost:5173`.

### Project configuration

- SvelteKit options (`adapter-node`, `vitePreprocess`, the app version, and the `#lib` alias) are set inline in the `sveltekit()` plugin in `vite.config.ts`. There is no longer a `svelte.config.js`.
- Import code from `src/lib` using the `#lib` alias (e.g. `import { browseURL } from '#lib/routes'`) instead of `$lib`.
- `tsconfig.json` extends `$app/tsconfig` rather than `.svelte-kit/tsconfig.json`.
- Use `$app/env` instead of `$app/environment`, and `$app/env/private` instead of `$env/dynamic/private`, for environment access.

### Running MangaWeb 4

Before you can run **MangaWeb 4**, you have to install its dependency first. Use `bun install` command (from the `frontend` directory) to install the dependencies.

After that, use the command `bun run dev -- --open` to start the server in development environment.

For more information, please consult [SvelteKit](https://svelte.dev/docs/kit/introduction) documentation.

### Setup gRPC code generation.

**MangaWeb 4** use gRPC to communicate between the frontend service and backend service. The gRPC toolchain is required. It is already installed in the dev container; otherwise, please use the instruction from the [protobuf website](https://protobuf.dev/installation/) to install.

Then, setup the schema submodule using the following command.

```sh
$ git submodule init
$ git submodule update
```

And lastly, run `bun run generate-grpc` to generate gRPC code.

The grpc's schema files are kept separately in [mangaweb4-grpc-schema](https://github.com/mangaweb4/mangaweb4-grpc-schema) repository. If you need to update the `*.proto` file, make sure to commit the change back to the repository and then update the code on the backend side, otherwise the code between the two components might be out-of-sync and can cause communication issue.

### Generating Web Application Manifest resources

**MangaWeb 4** includes progressive web application (PWA)'s web application manifest resources so it could run as a standalone application despite being a web application.

In order to update the PWA's icon, make changes to the file `static/favicon.svg` and `static/pwa/favicon.svg`. The other icons are regenerated automatically during `bun run build`.

**MangaWeb 4** uses [Vite PWA Plugin](https://vite-pwa-org.netlify.app/) to setup PWA.
