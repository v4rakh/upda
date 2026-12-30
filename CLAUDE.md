# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

Everything goes through the `Makefile`, and CI runs it inside the Nix dev shell
(`nix develop --command bash -c "make test-coverage"`). Use `nix develop` locally if the toolchain
versions matter.

- `make dev-server` — runs `go run ./cmd/upda/main.go server serve`. Needs the environment from `.env`
  (copy `.env.development`); `SECRET` is mandatory and startup aborts without it.
- `make dev-web` — Vite dev server in `internal/server/web`; the backend must run separately.
- `make test` — the unit tests: `go test -race -shuffle on -v ./...` and vitest once. The end-to-end tests
  self-skip unless `TEST_BINARY` and `TEST_DIR` are set, so this target covers less than it looks like.
- `make test-coverage` — every test. It builds the web interface and a coverage-instrumented, race-detecting `-tags prod`
  binary, and starts containers through testcontainers. On rootless docker or podman, set
  `DOCKER_HOST=unix:///run/user/1000/podman/podman.sock`. `TestApplication` spawns that binary against Postgres
  and runs the API end-to-end tests (`internal/e2e`), then the Playwright suite in
  `internal/server/web/e2e` against the embedded UI. The browsers come from the Nix dev shell, so run it
  inside `nix develop`; `@playwright/test` must match nixpkgs' `playwright-driver` version,
  which `make playwright-sync` sets. Renovate runs it after every update.
- `make test-web` — only the Playwright suite, against the binary `TestApplication` starts.
- Playwright against your own instance: `E2E_BASE_URL=http://localhost:8080 E2E_ALICE_PASSWORD=…
  E2E_BOB_PASSWORD=… pnpm exec playwright test` in `internal/server/web`, with session users `alice` and `bob`.
- Single Go test: `go test ./internal/server/service/ -run TestExecuteExpandsMarkers -v`. Keep
  `CGO_ENABLED=1` when using `-race`.
- `make checkstyle` / `make checkstyle-fix` — golangci-lint plus the frontend eslint, stylelint,
  prettier and i18n checks, and `helm lint` of the chart in `chart/upda` (`checkstyle-fix` leaves the chart alone).
- `make generate` — regenerates `internal/server/constant/enum_generated.go` through go-enum.
- `make security` — govulncheck and `pnpm audit`.
- `make build` — the binary for this platform with the web interface (`-tags prod`) in `bin/`; `make build-all`
  for every platform. Without the prod tag the binary embeds a placeholder instead of the UI.
- `nix build .#packages.x86_64-linux.default -L` — checksum changes in `flake.nix` make this fail first.

## Architecture

### Request path

Gin with two route groups under `SERVER_BASE_PATH + api/v1`: `apiPublicGroup` (health, info and
`POST /webhooks/:id`) and `apiProtectedGroup`. Both are built in `internal/server/server.go`, which is
also the single place where repositories, services, tasks and handlers are constructed and wired by
hand. There is no DI framework; adding a dependency means threading it through that function.

Authentication is an `auth.Provider` (`internal/server/auth`) applied by `Server.applyAuthProvider`.
That function installs the provider's group middleware, the `IsAuthenticated` gate on the protected
group, and registers login, logout and profile routes based on the flags in `Provider.Config()`. Two
providers exist: session (static credentials, cookie) and oidc (stateless bearer JWT, the SPA runs the
login flow itself, so it has no login or logout route). A new mechanism means implementing `auth.Provider`
and extending `constant.ConfigAuthType`, not adding middleware at the call sites.

Authorization is role based. `auth.Profile.Roles` holds `constant.Role` values up to the highest one the
user has (`auth.RolesUpTo`), and `registerProtectedRoutes` in `server.go` puts every protected route on a
`viewer`, `operator` or `admin` group guarded by `middlewareRequireRole`. The session provider grants all roles,
so the end-to-end tests never meet a lower one. A new route has to pick a group and be listed in
`routeRoles` (`route_role_test.go`), and the web interface hides the same things through `useHasRole`.

Handlers never write error responses. They call `c.AbortWithError(handler.ToHttpStatus(err), err)` and
`middlewareErrorTransformer` renders the JSON envelope. Error identity lives in
`service_error.ServiceError.Status`, which `handler.ToHttpStatus` maps to a status code, so services
return a `service_error` and stay free of HTTP concepts. Layering is strictly handler, service,
repository, GORM.

### Event-driven action pipeline

Actions are never invoked inline. A state change calls `EventService.Create*`, which persists an event
in `EventStateCreated`. Two gocron tasks drain the table:

- `task_actions_enqueue.go` polls created events, matches enabled actions on event name, host,
  application and provider (a nil match field is a wildcard), creates `action_invocations` in
  `ActionInvocationStateCreated`, then flips the event to `EventStateEnqueued`.
- `task_actions_invoke.go` polls those invocations and runs `ActionInvocationService.Execute`, retrying
  up to `TASK_ACTIONS_INVOKE_MAX_RETRIES`.

Marker expansion in `Execute` is ordered deliberately: constants, then secrets, then variables. Event
payload fields are attacker-controlled through the webhook endpoints, so variables expand last, and
`replaceVars` substitutes in a single `strings.NewReplacer` pass. Both properties keep a marker that
arrives inside event data literal instead of resolving it. Do not reorder these calls or go back to
sequential `strings.ReplaceAll`; `action_invocation_test.go` locks the behavior down.

### Tasks and locking

`TaskService` wraps gocron with singleton mode and event listeners. With `LOCK_REDIS_ENABLED` it adds a
distributed locker so replicas do not run the same job twice; without it gocron's in-process singleton mode
is the only guard, so replicas do run the same job. Every task is its own `task_*.go` exposing
`New…Task(...)` and `Init()`, both called
from `server.go`, where a failing `Init()` is fatal.

### Configuration and schema

`config.LoadFromEnvironment` is the whole bootstrap. Logging is processed and validated on its own first
because nothing can log before it, then the full `Configuration` struct through go-envconfig `env` tags
plus `validate` tags, then GORM, then golang-migrate. Postgres is the only supported database.

Migrations are numbered up/down SQL pairs in `internal/server/config/migrations_postgres/`, embedded
with `go:embed` and applied at startup unless `DATABASE_MIGRATION_ENABLED=false`. GORM auto-migration is
not used, so a schema change means a new migration pair, not a model tag.

Secrets at rest: `Webhook.Token` and `Secret.Value` are encrypted in GORM `BeforeCreate` and
`BeforeSave` hooks and decrypted in `AfterFind`, using `internal/encryption` with the `SECRET`
environment variable read through `os.Getenv`. There is no generic mechanism, so a new encrypted column
needs its own hooks in `internal/server/model/entity.go`.

### Frontend

A monorepo frontend lives in `internal/server/web` (React 19, Vite, antd, redux-toolkit). In
development it runs separately and `webinterface_dev.go` embeds only a placeholder file. With
`-tags prod`, `webinterface_prod.go` embeds `web/build/*` and `server.go` serves it through
`middlewareFSRewrite`. Backend values reach the SPA at runtime from
`GET ui/conf/runtime-config.js` (`handler/webinterface.go`), which is why `WEB_INTERFACE_*` environment
variables are mapped onto `VITE_` names rather than baked into the bundle. `make build-web` deletes
`build/conf` on purpose so that file is served live by the binary.

Translation keys are checked in CI. Run `pnpm i18n-sync` after touching them.

## Conventions

- User-facing docs: `_doc/`, starting at `Home.md`. `README.md` only covers development.
- Conventional commits, used for branch prefixes too (`feat/`, `fix/`, `refactor/`, `chore/`, `ci/`).
  Keep commits atomic, state the why in the message, and separate preparatory from functional changes.
- zerolog for logging: pass errors in the `.Err(err)` field instead of interpolating them into the
  message, and use `Msg` rather than `Msgf` when no other verb remains.
- Enums are declared in `internal/server/constant/enum.go` and generated into `enum_generated.go`.
  Regenerate with `make generate`; never edit the generated file.
- Releases are automatic, from the version in the files `.versync.yaml` lists. CI fails unless that version matches
  the commits since the last tag, so a `feat` needs `versync bump minor` and a breaking change `versync bump major` in
  the same MR. See the README.
