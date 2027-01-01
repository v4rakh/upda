# Configuration

The following tables describe available configuration values.

### Logging

| Env Var                         | Default    | Description                                                                  |
|---------------------------------|------------|------------------------------------------------------------------------------|
| LOGGING_ENCODING                | console    | Sets log output format (console or json).                                    |
| LOGGING_ENCODING_COLORIZE       | false      | Enables colored log output if supported.                                     |
| LOGGING_ENCODING_ERROR_KEY      | error      | Field name for error messages in logs.                                       |
| LOGGING_ENCODING_FILE_KEY       | file       | Field name for file names in logs.                                           |
| LOGGING_ENCODING_FUNC_KEY       | func       | Field name for functions in logs.                                            |
| LOGGING_ENCODING_LEVEL_KEY      | level      | Field name for log levels.                                                   |
| LOGGING_ENCODING_MESSAGE_KEY    | msg        | Field name for log messages.                                                 |
| LOGGING_ENCODING_STACKTRACE_KEY | stacktrace | Field name for stack traces.                                                 |
| LOGGING_ENCODING_TIME_ENCODER   | rfc3339    | Time format for logs (e.g. rfc3339, iso8601, epoch).                         |
| LOGGING_ENCODING_TIME_KEY       | ts         | Field name for timestamps in logs.                                           |
| LOGGING_LEVEL                   | info       | Minimum log level (trace, debug, info, warn, error, fatal, panic, disabled). |
| LOGGING_LEVEL_REQUESTS          | disabled   | Logging level for HTTP requests.                                             |

### App

| Env Var     | Default | Description                                                 |
|-------------|---------|-------------------------------------------------------------|
| TZ          | Etc/UTC | System time zone.                                           |
| DEVELOPMENT | false   | Enables development mode (more verbose logging, debugging). |

### Secret

| Env Var | Default | Description                                                                                                     |
|---------|---------|-----------------------------------------------------------------------------------------------------------------|
| SECRET  | -       | Secret key for cryptographic operations, must be exactly 16, 24 or 32 bytes long (e.g. `openssl rand -hex 16`). |

### Server

| Env Var                    | Default   | Description                                                |
|----------------------------|-----------|------------------------------------------------------------|
| SERVER_PORT                | 8080      | Server listening port.                                     |
| SERVER_LISTEN              | 127.0.0.1 | Network address to bind, `0.0.0.0` in the container image. |
| SERVER_BASE_PATH           | /         | Base path for API and web interface.                       |
| SERVER_TLS_ENABLED         | false     | Enables TLS/HTTPS.                                         |
| SERVER_TLS_CERT_PATH       | -         | Path to TLS certificate file.                              |
| SERVER_TLS_KEY_PATH        | -         | Path to TLS key file.                                      |
| SERVER_TIMEOUT             | 10s       | Request timeout duration.                                  |
| SERVER_READ_HEADER_TIMEOUT | 30s       | Time allowed for reading request headers.                  |
| SERVER_TRUSTED_PROXIES     | -         | Proxies whose forwarding headers count.                    |

`SERVER_TRUSTED_PROXIES` takes addresses or CIDR ranges, comma-separated. Nothing is trusted by default, so a client
is identified by the address the connection comes from and an `X-Forwarded-For` header is ignored. Name the reverse
proxy here (for example `10.0.0.0/8`) to have the real client address used instead, which is what the login limit
tells clients apart by. The header is walked from the right and followed only while each hop is itself trusted, so
entries a client prepended cannot be mistaken for it. Only name proxies which actually front _upda_: anything listed
here can claim to be any client.

### Cors

| Env Var                | Default                                | Description                              |
|------------------------|----------------------------------------|------------------------------------------|
| CORS_ALLOW_CREDENTIALS | true                                   | Whether cookies/credentials are allowed. |
| CORS_ALLOW_ORIGINS     | *                                      | Allowed origins (comma-separated).       |
| CORS_ALLOW_METHODS     | HEAD,GET,POST,PUT,PATCH,DELETE,OPTIONS | Allowed HTTP methods.                    |
| CORS_ALLOW_HEADERS     | Authorization,Content-Type             | Allowed request headers.                 |
| CORS_EXPOSE_HEADERS    | *                                      | Response headers to expose.              |

### Database

| Env Var                    | Default   | Description                                                          |
|----------------------------|-----------|----------------------------------------------------------------------|
| DB_TYPE                    | postgres  | Database type (only postgres supported).                             |
| DB_MIGRATION_ENABLED       | true      | Whether DB migrations run on startup.                                |
| DB_POSTGRES_HOST           | localhost | Postgres host address.                                               |
| DB_POSTGRES_PORT           | 5432      | Postgres port.                                                       |
| DB_POSTGRES_NAME           | -         | Postgres database name.                                              |
| DB_POSTGRES_TZ             | Etc/UTC   | Postgres time zone.                                                  |
| DB_POSTGRES_USER           | -         | Postgres username.                                                   |
| DB_POSTGRES_PASSWORD       | -         | Postgres password.                                                   |
| DB_POSTGRES_SSL_MODE       | prefer    | TLS mode: disable, allow, prefer, require, verify-ca or verify-full. |
| DB_POSTGRES_SSL_ROOT_CERT  | -         | PEM root certificate, only consulted with verify-ca and verify-full. |
| DB_POSTGRES_SLOW_THRESHOLD | 500ms     | Queries slower than this are logged as slow.                         |

The default `prefer` encrypts the connection wherever the server offers TLS and falls back to an unencrypted one
where it does not. Neither `prefer` nor `require` authenticates the server, so only `verify-full` protects against a
machine-in-the-middle. Use it for any database which is not reachable over a trusted network, together with
`DB_POSTGRES_SSL_ROOT_CERT` where the server certificate is not issued by a CA in the system trust store.

Startup fails when `DB_POSTGRES_SSL_ROOT_CERT` points at something which cannot be read or carries no certificate,
and when it is set for a mode which ignores it.

### Webinterface

| Env Var                      | Default                    | Description                 |
|------------------------------|----------------------------|-----------------------------|
| WEB_INTERFACE_ENABLED        | true                       | Enables web UI.             |
| WEB_INTERFACE_API_URL        | http://localhost:8080/api/ | API URL used by the web UI. |
| WEB_INTERFACE_TITLE          | upda                       | Web UI title.               |
| WEB_INTERFACE_FOOTER_ENABLED | true                       | Shows or hides the footer.  |

### Webinterface Cache Control

| Env Var                                 | Default | Description                             |
|-----------------------------------------|---------|-----------------------------------------|
| WEB_INTERFACE_CC_ENABLED                | true    | Enables cache control headers.          |
| WEB_INTERFACE_CC_MUST_REVALIDATE        | true    | Requires cache to revalidate.           |
| WEB_INTERFACE_CC_NO_CACHE               | false   | Disables caching of responses.          |
| WEB_INTERFACE_CC_NO_STORE               | false   | Prevents storing responses.             |
| WEB_INTERFACE_CC_NO_TRANSFORM           | false   | Disables proxy modifications.           |
| WEB_INTERFACE_CC_PUBLIC                 | true    | Marks responses as public cacheable.    |
| WEB_INTERFACE_CC_PRIVATE                | false   | Marks responses as private cacheable.   |
| WEB_INTERFACE_CC_PROXY_REVALIDATE       | true    | Proxies must revalidate cache on reuse. |
| WEB_INTERFACE_CC_MAX_AGE                | 48h     | Maximum cache duration.                 |
| WEB_INTERFACE_CC_SMAX_AGE               | -       | Shared cache duration.                  |
| WEB_INTERFACE_CC_IMMUTABLE              | false   | Marks responses as immutable.           |
| WEB_INTERFACE_CC_STALE_WHILE_REVALIDATE | -       | Allows stale cache while revalidating.  |
| WEB_INTERFACE_CC_STALE_IF_ERROR         | -       | Allows stale cache if server errors.    |

### Webinterface Security Headers

| Env Var                                   | Default     | Description                                                                                                                       |
|-------------------------------------------|-------------|-----------------------------------------------------------------------------------------------------------------------------------|
| WEB_INTERFACE_SH_CSP_ENABLED              | false       | Enables `Content-Security-Policy` header for all web interface responses.                                                         |
| WEB_INTERFACE_SH_CSP_VALUE                | (see below) | Full CSP directive string. Defaults to a strict single-origin SPA policy. Adjust `connect-src` when API is on a different origin. |
| WEB_INTERFACE_SH_HSTS_ENABLED             | false       | Enables `Strict-Transport-Security` header. Enable only when the end-user connection is HTTPS.                                    |
| WEB_INTERFACE_SH_HSTS_MAX_AGE             | 8760h       | How long browsers cache the HSTS policy.                                                                                          |
| WEB_INTERFACE_SH_HSTS_INCLUDE_SUB_DOMAINS | false       | Appends `; includeSubDomains` to the HSTS header value.                                                                           |
| WEB_INTERFACE_SH_HSTS_PRELOAD             | false       | Appends `; preload` to the HSTS header value. Requires `WEB_INTERFACE_SH_HSTS_INCLUDE_SUB_DOMAINS=true`.                          |

The default policy is `default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self';
img-src 'self' data:; font-src 'self'; object-src 'none'; frame-ancestors 'none'; frame-src 'self'`. With
`AUTH_TYPE=oidc` it also allows the identity provider, see [OpenID Connect](#openid-connect).

### Auth

| Env Var   | Default | Description                            |
|-----------|---------|----------------------------------------|
| AUTH_TYPE | session | Authentication type (session or oidc). |

#### Session

With `AUTH_TYPE=session`, _upda_ checks static credentials at its own login route and keeps the session in a cookie.
Every user is admin. None of the `AUTH_OIDC_*` variables apply.

| Env Var                       | Default             | Description                                    |
|-------------------------------|---------------------|------------------------------------------------|
| AUTH_SESSION_SECRET           | -                   | Session secret key, required for session.      |
| AUTH_SESSION_PROVIDER         | single              | Session provider (single user or credentials). |
| AUTH_SESSION_USER             | -                   | Username for single provider.                  |
| AUTH_SESSION_PASSWORD         | -                   | Password for single provider.                  |
| AUTH_SESSION_CREDENTIALS      | -                   | Users for the credentials provider, see below. |
| AUTH_SESSION_CLEANUP_ENABLED  | true                | Enables cleanup of expired sessions.           |
| AUTH_SESSION_CLEANUP_INTERVAL | 1h                  | Interval for session cleanup.                  |
| AUTH_SESSION_COOKIE_MAX_AGE   | 8h                  | Session cookie expiration time.                |
| AUTH_SESSION_COOKIE_NAME      | __Host-UPDA_SESSION | Session cookie name.                           |
| AUTH_SESSION_COOKIE_DOMAIN    | -                   | Domain for session cookie.                     |
| AUTH_SESSION_COOKIE_PATH      | /                   | Path scope for session cookie.                 |
| AUTH_SESSION_COOKIE_HTTP_ONLY | true                | Disallows JavaScript access to cookie.         |
| AUTH_SESSION_COOKIE_SECURE    | true                | Requires HTTPS for cookies.                    |
| AUTH_SESSION_COOKIE_SAME_SITE | strict              | SameSite policy (lax or strict).               |
| AUTH_LOGIN_LIMIT_ENABLED      | true                | Limits failed logins per client.               |
| AUTH_LOGIN_MAX_FAILURES       | 5                   | Failed logins a client may spend per window.   |
| AUTH_LOGIN_FAILURE_WINDOW     | 1m                  | Time after which failed logins are forgotten.  |
| AUTH_LOGIN_MAX_CLIENTS        | 10000               | Clients with failed logins to track.           |

With `AUTH_SESSION_PROVIDER=single`, `AUTH_SESSION_USER` and `AUTH_SESSION_PASSWORD` define the only user. With
`AUTH_SESSION_PROVIDER=credentials`, `AUTH_SESSION_CREDENTIALS` lists users as `user|password` pairs separated by `;`,
e.g. `alice|secret1;bob|secret2`. Neither a user name nor a password can contain `|` or `;`.

The login route answers to a static credential, so a client gets `AUTH_LOGIN_MAX_FAILURES` of them wrong per
`AUTH_LOGIN_FAILURE_WINDOW` before further attempts are answered with `429` without the credential being looked at.
Only a rejected credential counts, so working logins never use the budget up. Once the window passes, every
recorded failure is forgotten at once.

Clients are told apart by the address `SERVER_TRUSTED_PROXIES` resolves, and an IPv6 client is counted per `/64`,
since a single client usually owns a whole network there. At most `AUTH_LOGIN_MAX_CLIENTS` of them are tracked;
beyond that a client which is not tracked already is blocked, so a flood of changing addresses cannot grow the
tracking without end. Failures are counted per process, so every replica grants its own budget. This is a brake on
password guessing, not a substitute for one in the reverse proxy.

The default session cookie name carries the `__Host-` prefix. A browser only accepts such a cookie when it is
`Secure`, scoped to `Path=/` and carries no `Domain` attribute. In exchange, no other host under the same
registrable domain can set it, which is what stops a neighbouring subdomain from planting a session for _upda_ to
later authenticate. Startup therefore fails when the prefix is combined with `AUTH_SESSION_COOKIE_SECURE=false`, a
different `AUTH_SESSION_COOKIE_PATH`, or any `AUTH_SESSION_COOKIE_DOMAIN`. Set `AUTH_SESSION_COOKIE_NAME=UPDA_SESSION`
to opt out, which is required if the session has to be shared across subdomains.

#### OpenID Connect

With `AUTH_TYPE=oidc`, the web interface signs in at an identity provider itself (authorization code flow with PKCE)
and sends the access token to _upda_ as `Authorization: Bearer`. _upda_ keeps no login state and only verifies the
token's signature, issuer, audience and expiry. None of the `AUTH_SESSION_*` and `AUTH_LOGIN_*` variables apply.

| Env Var                  | Default              | Description                                                                 |
|--------------------------|----------------------|-----------------------------------------------------------------------------|
| AUTH_OIDC_ISSUER_URL     | -                    | Issuer URL, required. Discovered at `/.well-known/openid-configuration`.    |
| AUTH_OIDC_CLIENT_ID      | -                    | Client ID the web interface signs in with, required.                        |
| AUTH_OIDC_AUDIENCE       | AUTH_OIDC_CLIENT_ID  | Value expected in the `aud` claim of access tokens.                         |
| AUTH_OIDC_SCOPES         | openid profile email | Scopes the web interface requests.                                          |
| AUTH_OIDC_USERNAME_CLAIM | preferred_username   | Claim shown as user name, falls back to `sub`.                              |
| AUTH_OIDC_ROLES_CLAIM    | groups               | Claim holding roles. A dotted path reaches nested claims.                   |
| AUTH_OIDC_ROLE_VIEWER    | upda-viewer          | Claim value granting `viewer`.                                              |
| AUTH_OIDC_ROLE_OPERATOR  | upda-operator        | Claim value granting `operator`.                                            |
| AUTH_OIDC_ROLE_ADMIN     | upda-admin           | Claim value granting `admin`.                                               |

The issuer is discovered at startup, so _upda_ does not start while the identity provider cannot be reached.

The web interface takes its settings from _upda_, so nothing has to be configured for it separately.

With `WEB_INTERFACE_SH_CSP_ENABLED=true` and no `WEB_INTERFACE_SH_CSP_VALUE` of its own, the issuer's origin is
added to `connect-src` and `frame-src` of the default policy, since the web interface talks to the identity provider
directly. A custom `WEB_INTERFACE_SH_CSP_VALUE` has to allow that origin itself.

##### Roles

Each role includes the ones before it. The highest role found in the roles claim wins.

| Role     | Can                                                                                              |
|----------|--------------------------------------------------------------------------------------------------|
| viewer   | See updates, events and comments.                                                                |
| operator | Also change update states, delete updates and events, write comments, manage filter presets.     |
| admin    | Also manage webhooks, actions, action invocations, secrets, constants, states and transitions.   |

A user without any of the configured values can sign in but reaches nothing. Comments can be edited by their author
only and deleted by their author or an admin. Authorship is bound to `sub`, so comments written with `AUTH_TYPE=session`
keep belonging to the session user name and can no longer be edited after switching. With `AUTH_TYPE=session` every
user is admin.

The roles claim may be a list of strings, a single string or an object whose keys are the roles. Roles change with
the next access token, not only at the next sign-in.

##### Identity provider setup

Create a public client (no client secret) using the authorization code flow with PKCE (`S256`). The web interface
uses its own address as redirect and post logout redirect URI, e.g. `https://upda.example.com/ui/`. Allow that
address as web origin (CORS) as well. Access tokens have to be JWTs, contain the configured audience and carry the
roles claim.

The web interface renews the access token with the refresh token the identity provider issues alongside it, and
revokes both on sign out. Without a refresh token it falls back to a hidden frame at the identity provider, which
browsers often block when the identity provider is on another site; the user is then asked to sign in again once the
access token expires. Each renewal reads the roles anew, so the access token lifetime bounds how long a removed role
keeps working. Both tokens are kept in the browser's session storage, so they last as long as the tab.

Do not request `offline_access` where the identity provider issues refresh tokens without it, as Keycloak does: an
offline token outlives the session at the identity provider, including signing out there.

Ready-made setups for trying this locally are in `contrib/keycloak` and `contrib/zitadel`.

- **Zitadel**: create a project with the roles `upda-viewer`, `upda-operator` and `upda-admin`, enable _Assert Roles
  on Authentication_ and, to keep users without a role out entirely, _Check authorization on Authentication_. Add a
  _User Agent_ application with PKCE and the _Refresh Token_ grant, and set its token type to _JWT_, since _upda_
  cannot verify the default opaque token. Set `AUTH_OIDC_ROLES_CLAIM=urn:zitadel:iam:org:project:roles` and
  `AUTH_OIDC_SCOPES=openid profile offline_access urn:zitadel:iam:org:projects:roles`; Zitadel only issues a refresh
  token for `offline_access`, and the client ID is part of the audience already.
  Zitadel's access token lives 12 hours by default and carries no user name, so `sub` is shown unless an _Action_ on
  the _Complement Token_ flow's _Pre access token creation_ trigger adds it:
  `api.v1.claims.setClaim("preferred_username", ctx.v1.getUser().username)`.
- **Keycloak**: create a public client with _Standard flow_, add the client roles and an _Audience_ mapper adding the
  client ID to the access token, since its audience is `account` otherwise. Set
  `AUTH_OIDC_ROLES_CLAIM=resource_access.<client id>.roles`.

Other identity providers, such as Authentik or Authelia, should work as well as long as they issue JWT access tokens
with the client ID in their audience and the roles in a claim.

### Task

| Env Var                           | Default | Description                          |
|-----------------------------------|---------|--------------------------------------|
| TASK_EVENT_CLEAN_STALE_ENABLED    | false   | Enables cleaning of stale events.    |
| TASK_EVENT_CLEAN_STALE_INTERVAL   | 8h      | Interval for cleaning stale events.  |
| TASK_EVENT_CLEAN_STALE_MAX_AGE    | 2190h   | Max age for stale events.            |
| TASK_UPDATE_CLEAN_STALE_ENABLED   | false   | Enables deleting unreported updates. |
| TASK_UPDATE_CLEAN_STALE_INTERVAL  | 8h      | Interval for deleting stale updates. |
| TASK_UPDATE_CLEAN_STALE_MAX_AGE   | 720h    | Time without report before deletion. |
| TASK_ACTIONS_ENQUEUE_ENABLED      | true    | Enables action enqueuing.            |
| TASK_ACTIONS_ENQUEUE_INTERVAL     | 10s     | Interval for enqueueing actions.     |
| TASK_ACTIONS_ENQUEUE_BATCH_SIZE   | 1       | Batch size for action enqueueing.    |
| TASK_ACTIONS_INVOKE_ENABLED       | true    | Enables invoking actions.            |
| TASK_ACTIONS_INVOKE_INTERVAL      | 10s     | Interval for invoking actions.       |
| TASK_ACTIONS_INVOKE_BATCH_SIZE    | 1       | Batch size for action invocation.    |
| TASK_ACTIONS_INVOKE_MAX_RETRIES   | 3       | Attempts before an action errors.    |
| TASK_ACTIONS_CLEAN_STALE_ENABLED  | true    | Enables cleanup of stale actions.    |
| TASK_ACTIONS_CLEAN_STALE_INTERVAL | 12h     | Interval for cleaning stale actions. |
| TASK_ACTIONS_CLEAN_STALE_MAX_AGE  | 720h    | Max age for stale actions.           |

Enable `TASK_UPDATE_CLEAN_STALE_ENABLED` only if every reporter sends on a schedule, see [Usage](./Usage.md#manage-updates).

### Lock

| Env Var                      | Default   | Description                                            |
|------------------------------|-----------|--------------------------------------------------------|
| LOCK_REDIS_ENABLED           | false     | Enables Redis-based locks.                             |
| LOCK_REDIS_HOST              | localhost | Redis host.                                            |
| LOCK_REDIS_PORT              | 6379      | Redis port.                                            |
| LOCK_REDIS_DB_NAME           | 0         | Redis database index.                                  |
| LOCK_REDIS_USERNAME          | -         | Redis username.                                        |
| LOCK_REDIS_PASSWORD          | -         | Redis password.                                        |
| LOCK_REDIS_TLS_ENABLED       | false     | Connects to Redis over TLS.                            |
| LOCK_REDIS_TLS_ROOT_CERT     | -         | PEM root certificate, only consulted with TLS enabled. |
| LOCK_REDIS_TASK_LOCK_TRIES   | 1         | Number of retry attempts for locks.                    |
| LOCK_REDIS_TASK_LOCK_AT_MOST | 30s       | Max duration a task lock is held.                      |
| LOCK_REDIS_TASK_RETRY_DELAY  | 5s        | Delay between lock retries.                            |

Redis cannot upgrade a plaintext connection, so TLS is opt-in and off by default. Without it the Redis password
is sent in the clear, and a managed Redis which only accepts TLS cannot be reached at all. Set
`LOCK_REDIS_TLS_ROOT_CERT` where the server certificate is not issued by a CA in the system trust store;
startup fails when it cannot be read, carries no certificate, or is set with TLS disabled.

### Webhook

| Env Var                | Default | Description                                                                 |
|------------------------|---------|-----------------------------------------------------------------------------|
| WEBHOOKS_TOKEN_LENGTH  | 32      | Length of generated webhook tokens.                                         |
| WEBHOOKS_MAX_BODY_SIZE | 1048576 | Largest webhook request body in bytes. A larger body is answered with 413. |

### MCP

| Env Var     | Default | Description                                                                                   |
|-------------|---------|-----------------------------------------------------------------------------------------------|
| MCP_ENABLED | false   | Serves the [Model Context Protocol](./Usage.md#mcp) under `api/v1/mcp` of `SERVER_BASE_PATH`. |

### Prometheus

| Env Var                        | Default   | Description                                                               |
|--------------------------------|-----------|---------------------------------------------------------------------------|
| PROMETHEUS_ENABLED             | false     | Serves Prometheus metrics under `/metrics` on their own server.           |
| PROMETHEUS_PORT                | 9090      | Port of the metrics server, must differ from `SERVER_PORT`.               |
| PROMETHEUS_LISTEN              | 127.0.0.1 | Network address for the metrics server, `0.0.0.0` in the container image. |
| PROMETHEUS_READ_HEADER_TIMEOUT | 30s       | Time allowed for reading request headers.                                 |

### Tracing

| Env Var                            | Default | Description                                                    |
|------------------------------------|---------|----------------------------------------------------------------|
| OTEL_EXPORTER_OTLP_ENDPOINT        | -       | OTLP/HTTP receiver, for example a Jaeger collector.            |
| OTEL_EXPORTER_OTLP_TRACES_ENDPOINT | -       | OTLP/HTTP receiver for traces only, full URL.                  |
| OTEL_SERVICE_NAME                  | upda    | Service name the traces are listed under.                      |
| OTEL_RESOURCE_ATTRIBUTES           | -       | Further resource attributes, for example `k8s.pod.name=$(POD)` |
| OTEL_BSP_EXPORT_TIMEOUT            | 30000   | Milliseconds an export may take, also of the last on shutdown. |

Tracing is off unless one of the two endpoints is set. The other standard `OTEL_EXPORTER_OTLP_*` variables apply
too, such as `OTEL_EXPORTER_OTLP_HEADERS`. See [Monitoring](./Monitoring.md#tracing) for what is traced.
