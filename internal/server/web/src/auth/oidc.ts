import getConfiguration from '../getConfiguration';
import { User, UserManagerSettings } from 'oidc-client-ts';

// the hash router keeps routes out of the path, so the page itself is where the identity provider returns to
const appUrl = () => `${window.location.origin}${window.location.pathname}`;

export const oidcSettings = (): UserManagerSettings => ({
	authority: getConfiguration().VITE_AUTH_OIDC_AUTHORITY,
	client_id: getConfiguration().VITE_AUTH_OIDC_CLIENT_ID,
	scope: getConfiguration().VITE_AUTH_OIDC_SCOPES,
	redirect_uri: appUrl(),
	post_logout_redirect_uri: appUrl(),
	// renews with the refresh token where the identity provider issued one, in a hidden frame otherwise
	automaticSilentRenew: true,
	// a refresh token outlives the access token, so signing out must not leave it usable
	revokeTokensOnSignout: true
});

// the library keeps the user in session storage under this key, which lets requests outside React read the token
export const getOidcAccessToken = (): string | undefined => {
	const { authority, client_id } = oidcSettings();
	const stored = sessionStorage.getItem(`oidc.user:${authority}:${client_id}`);

	return stored ? User.fromStorageString(stored).access_token : undefined;
};
