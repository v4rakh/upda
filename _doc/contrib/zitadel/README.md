# README

A local Zitadel to try _upda_ with `AUTH_TYPE=oidc`. It uses a fixed master key and no TLS, so it must not be
exposed.

On first start Zitadel creates a machine user `setup` and writes its token into a volume. `setup.sh` uses that token
to create the organization `upda`, so _upda_'s users stay apart from the instance's administration in the default
organization `ZITADEL`, and in it

- the project `upda` with the roles `upda-viewer`, `upda-operator` and `upda-admin` and role assertion turned on,
- a _User Agent_ application with PKCE, the refresh token grant, JWT access tokens and development mode, which allows
  the `http` redirect URI of the web interface's dev server on `http://localhost:3001/`,
- an action that adds `preferred_username` to access tokens, which otherwise carry no user name,
- the users `alice` (admin), `oscar` (operator), `bob` (viewer) and `carol` (no role), each with the password
  `Password1!`.

It also turns off the instance's requirement for Login V2, a separate application, so the built-in login is used,
and shortens the access token lifetime from 12 hours to 5 minutes, so a role change shows quickly.

## Run

```shell
podman compose up -d                         # or docker compose
podman compose --profile setup run --rm setup
```

The setup container uses the host network to reach Zitadel as `localhost:8280`, which Zitadel requires because it
resolves its instance from the host name. That works with Docker and Podman on Linux, not with Docker Desktop.

The script prints the environment for _upda_ and for the web interface's dev server
(`internal/server/web/.env.development`). Add it to _upda_'s usual environment (database, `SECRET`), run
`make run-server` and `make run-web`, and open `http://localhost:3001`.

The script is not idempotent. To start over, remove everything with `podman compose down -v`.

The console is at `http://localhost:8280/ui/console`. The instance's admin is `zitadel-admin@zitadel.localhost` with
the password `Password1!`, which has to be changed on first login. The console opens the admin's own organization;
switch to `upda` in the organization menu at the top to see the project, the action and the users.

## What to try

- `alice` sees everything and may delete any comment.
- `oscar` and `bob` see updates and events only; `bob` cannot change or delete anything.
- `carol` signs in and gets the no access page.
- Remove a user's authorization in the console (project _upda_, _Authorizations_). _upda_ applies it with the next
  access token, at most 5 minutes later.
- Signing out ends the Zitadel session as well.

Zitadel asks to set up a second factor after the first login, which can be skipped.
