#!/bin/sh
# Creates an organization with the upda project, its roles, the web interface's application and four users in a
# fresh local Zitadel, then prints the environment upda needs. Run through compose, see README.md. Not idempotent:
# start from a fresh instance (podman compose down -v) to run it again.
set -eu

ZITADEL="${ZITADEL:-http://localhost:8280}"
WEB="${WEB:-http://localhost:3001/}"
PASSWORD="${PASSWORD:-Password1!}"

wait_for() {
	i=0
	until eval "$1"; do
		i=$((i + 1))
		[ "$i" -lt 90 ] || { echo "Gave up waiting: $2" >&2; exit 1; }
		sleep 2
	done
}

wait_for "[ -s /machinekey/pat.txt ]" "Zitadel did not write its setup token, see its log"
PAT="$(cat /machinekey/pat.txt)"
ORG=""

api() {
	# curl drops the organization header while ORG is empty, the call then applies to the setup user's organization
	curl -sS --fail-with-body -X "$1" "$ZITADEL$2" -H "Authorization: Bearer $PAT" -H "Content-Type: application/json" \
		-H "x-zitadel-orgid: $ORG" -d "$3"
}

# ready answers before the API does, an authenticated call tells when the setup user can be used
wait_for "curl -sf $ZITADEL/auth/v1/users/me -H 'Authorization: Bearer $PAT' >/dev/null" "Zitadel is not ready at $ZITADEL"

# new instances send users to Login V2, a separate application; the built-in login is enough for trying upda
api PUT /v2/features/instance '{"loginV2":{"required":false}}' >/dev/null

# upda sees a changed role with the next access token, 12 hours by default
api PUT /admin/v1/settings/oidc '{"accessTokenLifetime":"300s","idTokenLifetime":"300s",
	"refreshTokenIdleExpiration":"1296000s","refreshTokenExpiration":"2592000s"}' >/dev/null

# upda's users, project and action live in an organization of their own, apart from the instance's administration
ORG="$(api POST /v2/organizations '{"name":"upda"}' | jq -r .organizationId)"

# role assertion puts the roles into the tokens, the check is left off so upda's own no-access page can be tried
PROJECT="$(api POST /management/v1/projects '{"name":"upda","projectRoleAssertion":true,"projectRoleCheck":false}' | jq -r .id)"

api POST "/management/v1/projects/$PROJECT/roles/_bulk" '{"roles":[
	{"key":"upda-viewer","displayName":"upda viewer"},
	{"key":"upda-operator","displayName":"upda operator"},
	{"key":"upda-admin","displayName":"upda admin"}]}' >/dev/null

# a public client with PKCE, JWT access tokens since upda verifies them itself, dev mode to allow plain http
CLIENT="$(api POST "/management/v1/projects/$PROJECT/apps/oidc" "{
	\"name\":\"upda\",
	\"redirectUris\":[\"$WEB\"],
	\"postLogoutRedirectUris\":[\"$WEB\"],
	\"responseTypes\":[\"OIDC_RESPONSE_TYPE_CODE\"],
	\"grantTypes\":[\"OIDC_GRANT_TYPE_AUTHORIZATION_CODE\",\"OIDC_GRANT_TYPE_REFRESH_TOKEN\"],
	\"appType\":\"OIDC_APP_TYPE_USER_AGENT\",
	\"authMethodType\":\"OIDC_AUTH_METHOD_TYPE_NONE\",
	\"accessTokenType\":\"OIDC_TOKEN_TYPE_JWT\",
	\"accessTokenRoleAssertion\":true,
	\"devMode\":true}" | jq -r .clientId)"

# access tokens carry no user name, an action on the complement token flow (2) adds it before one is issued (5)
ACTION="$(api POST /management/v1/actions "$(jq -n --arg script 'function upda_username(ctx, api) {
	api.v1.claims.setClaim("preferred_username", ctx.v1.getUser().username);
}' '{name:"upda_username",script:$script,timeout:"10s",allowedToFail:true}')" | jq -r .id)"
api POST /management/v1/flows/2/trigger/5 "{\"actionIds\":[\"$ACTION\"]}" >/dev/null

user() {
	id="$(api POST /v2/users/human "{
		\"username\":\"$1\",
		\"profile\":{\"givenName\":\"$1\",\"familyName\":\"upda\"},
		\"email\":{\"email\":\"$1@example.com\",\"isVerified\":true},
		\"password\":{\"password\":\"$PASSWORD\",\"changeRequired\":false}}" | jq -r .userId)"
	if [ -n "${2:-}" ]; then
		api POST "/management/v1/users/$id/grants" "{\"projectId\":\"$PROJECT\",\"roleKeys\":[\"$2\"]}" >/dev/null
	fi
}

user alice upda-admin
user oscar upda-operator
user bob upda-viewer
user carol

# offline_access is how Zitadel is asked for a refresh token, which the web interface renews the access token with
SCOPES="openid profile offline_access urn:zitadel:iam:org:projects:roles"

cat <<EOF

Users alice (admin), oscar (operator), bob (viewer) and carol (no role), each with password $PASSWORD.

Console: $ZITADEL/ui/console
Instance admin: zitadel-admin@zitadel.localhost with password Password1!, which has to be changed on first login.

Backend:
AUTH_TYPE=oidc
AUTH_OIDC_ISSUER_URL=$ZITADEL
AUTH_OIDC_CLIENT_ID=$CLIENT
AUTH_OIDC_SCOPES=$SCOPES
AUTH_OIDC_ROLES_CLAIM=urn:zitadel:iam:org:project:roles

Web interface (internal/server/web/.env.development):
VITE_AUTH_TYPE=oidc
VITE_AUTH_OIDC_AUTHORITY=$ZITADEL
VITE_AUTH_OIDC_CLIENT_ID=$CLIENT
VITE_AUTH_OIDC_SCOPES=$SCOPES
EOF
