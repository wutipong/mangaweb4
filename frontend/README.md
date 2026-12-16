# MangaWeb 4 Frontend

The frontend is a SvelteKit web application (PWA). It serves the UI and web API, handles authentication, and talks to the [backend](../backend/README.md) over gRPC. For an overview of the whole project, see the [top-level README](../README.md).

## Configurations

**MangaWeb 4** can be configured using environment variables. They are declared and validated in [`src/env.ts`](src/env.ts) using SvelteKit 3's `defineEnvVars`, and are read in server code from `$app/env/private`. Below are the variables and their default values.

```sh
BACKEND_URL=localhost:8972
HOMEPAGE=BROWSE # can be either 'BROWSE' or 'TAG_LIST'

DEFAULT_BROWSE_SORT_FIELD=CREATION_TIME # can be either 'NAME', 'CREATION_TIME', 'PAGECOUNT', 'ITEMCOUNT', or 'LAST_UPDATE'
DEFAULT_BROWSE_SORT_ORDER= # can be either 'ASCENDING' or 'DESCENDING'
DEFAULT_TAG_SORT_FIELD=LAST_UPDATE # same values as DEFAULT_BROWSE_SORT_FIELD
DEFAULT_TAG_SORT_ORDER= # can be either 'ASCENDING' or 'DESCENDING'

MANGAWEB_DB=postgres://postgres:password@db:5432/manga?sslmode=disable # shared with the backend; the frontend only uses the `auth` schema

BETTER_AUTH_SECRET=<Secret used to sign sessions>
BETTER_AUTH_URL=<Public base URL of the frontend>
```

If a sort order is not set, it is chosen from the sort field: `ASCENDING` for `NAME`, `DESCENDING` otherwise.

**MangaWeb 4** also supports reading environment variables from `.env` file at run time.

## Authentication

**MangaWeb 4** uses [Better Auth](https://www.better-auth.com/) for authentication. Sessions and user data are stored in the `auth` schema of the PostgreSQL database set by `MANGAWEB_DB`. The manga data in the database's `public` schema is owned by the backend and is never accessed by the frontend. When the server starts (in development as well as production), Better Auth creates the `auth` schema if needed and applies the required migrations automatically, so no manual migration step (such as the Better Auth CLI) is required.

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

Please use the [dev container](../.devcontainer/README.md) as the development environment (see the [top-level README](../README.md#development) for the steps). It provides Bun, `protoc`, PostgreSQL, and a pre-configured [Dex](https://dexidp.io/) OIDC provider, and sets the environment variables described above (`MANGAWEB_DB`, `BETTER_AUTH_*`, `OIDC_*`), so the frontend can run with no `.env` file. The Dex test accounts are `admin@example.com` and `user@example.com`, both with the password `password`.

The application is served at `http://localhost:5173`. It needs the backend running (`go run . -environment dev` in `backend/`).

### Project configuration

- SvelteKit options (`adapter-node`, `vitePreprocess`, the app version, and the `#lib` alias) are set inline in the `sveltekit()` plugin in `vite.config.ts`. There is no longer a `svelte.config.js`.
- Import code from `src/lib` using the `#lib` alias (e.g. `import { browseURL } from '#lib/routes'`) instead of `$lib`.
- `tsconfig.json` extends `$app/tsconfig` rather than `.svelte-kit/tsconfig.json`.
- Use `$app/env` instead of `$app/environment`, and `$app/env/private` instead of `$env/dynamic/private`, for environment access.

### Running MangaWeb 4

Before you can run **MangaWeb 4**, you have to install its dependency first. Use `bun install` command (from the `frontend` directory) to install the dependencies.

After that, use the command `bun run dev -- --open` to start the server in development environment.

For more information, please consult [SvelteKit](https://svelte.dev/docs/kit/introduction) documentation.

### Navbar layout tests

Run `bunx playwright install --with-deps webkit` once, then
`bun run test tests/navbar.test.ts` to check logo sizing and title spacing in
WebKit at iPhone, iPad (portrait and landscape), and desktop sizes.

### Setup gRPC code generation.

**MangaWeb 4** uses gRPC to communicate between the frontend service and backend service. The schema files (`*.proto`) are kept in the top-level [`grpc/`](../grpc) directory and shared with the backend.

The gRPC toolchain (`protoc`) is required. It is already installed in the dev container; otherwise, please use the instruction from the [protobuf website](https://protobuf.dev/installation/) to install.

Run `bun run generate-grpc` to generate the gRPC code into `src/lib/grpc`.

If you update a `*.proto` file, regenerate the code on both the frontend and the [backend](../backend/README.md#grpc-code-generation), otherwise the code between the two components might be out-of-sync and cause communication issues.

### Generating Web Application Manifest resources

**MangaWeb 4** includes progressive web application (PWA)'s web application manifest resources so it could run as a standalone application despite being a web application.

In order to update the PWA's icon, make changes to the file `static/favicon.svg` and `static/pwa/favicon.svg`. The other icons are regenerated automatically during `bun run build`.

**MangaWeb 4** uses [Vite PWA Plugin](https://vite-pwa-org.netlify.app/) to setup PWA.
