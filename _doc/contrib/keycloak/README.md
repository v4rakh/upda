# README

A local Keycloak to try _upda_ with `AUTH_TYPE=oidc`. It runs in development mode with an in-memory database, so
nothing survives a restart and it must not be exposed.

`upda-realm.json` is imported on start and contains

- the realm `upda`,
- the public client `upda` with PKCE (`S256`), redirect URIs for the web interface's dev server on
  `http://localhost:3001` and an audience mapper, since Keycloak's access tokens are meant for `account` otherwise,
- the client roles `upda-viewer`, `upda-operator` and `upda-admin`,
- the users `alice` (admin), `oscar` (operator), `bob` (viewer) and `carol` (no role), each with their user name as
  password.

## Run

```shell
podman compose up    # or docker compose up
```

Keycloak listens on `http://localhost:8180`, its admin console accepts `admin`/`admin`.

Start _upda_ with the following in addition to its usual environment (database, `SECRET`):

```shell
AUTH_TYPE=oidc
AUTH_OIDC_ISSUER_URL=http://localhost:8180/realms/upda
AUTH_OIDC_CLIENT_ID=upda
AUTH_OIDC_ROLES_CLAIM=resource_access.upda.roles
```

The web interface's dev server reads `internal/server/web/.env.development` instead of the runtime configuration:

```shell
VITE_AUTH_TYPE=oidc
VITE_AUTH_OIDC_AUTHORITY=http://localhost:8180/realms/upda
VITE_AUTH_OIDC_CLIENT_ID=upda
VITE_AUTH_OIDC_SCOPES=openid profile email
```

Then `make run-server` and `make run-web`, and open `http://localhost:3001`.

## What to try

- `alice` sees everything and may delete any comment.
- `oscar` and `bob` see updates and events only; `bob` cannot change or delete anything.
- `carol` signs in and gets the no access page.
- Take a role away in the admin console (_Users_, _Role mapping_). _upda_ applies it with the next access token,
  which Keycloak issues every 5 minutes by default.
- Signing out ends the Keycloak session as well.
