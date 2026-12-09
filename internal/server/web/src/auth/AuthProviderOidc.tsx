import { AuthContext, AuthContextLoginArgs, AuthContextLogoutArgs, AuthContextRehydrateArgs } from './AuthContext';
import { oidcSettings } from './oidc';
import { useLazyProfileQuery } from '../api/authTypeSessionApi';
import { updateAuth } from '../slices/authSlice';
import { RootState, useAppDispatch } from '../store';
import { useNotification } from '../use/useNotification';
import { LoadingOutlined } from '@ant-design/icons';
import { Spin } from 'antd';
import { noop } from 'lodash';
import { User } from 'oidc-client-ts';
import { FC, ReactNode, useCallback, useEffect, useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { AuthProvider as OidcAuthProvider, useAuth as useOidcAuth } from 'react-oidc-context';
import { useSelector } from 'react-redux';
import { useNavigate } from 'react-router';

interface SigninState {
	returnTo?: string;
}

const AuthProviderOidcContext: FC<{ children: ReactNode }> = ({ children }) => {
	const [t] = useTranslation('auth_provider_oidc');
	const oidc = useOidcAuth();
	const dispatch = useAppDispatch();
	const { simpleError } = useNotification();

	const isAuthenticated = useSelector((state: RootState) => state.auth.isAuthenticated);
	const profileData = useSelector((state: RootState) => state.auth.profile);
	const expired = useSelector((state: RootState) => state.auth.expired);

	const [triggerProfile] = useLazyProfileQuery();

	// a failed renewal is reported once the access token expired, by the session expired page
	useEffect(() => {
		if (oidc.error && oidc.error.source !== 'renewSilent') {
			// a failed redirect means the identity provider could not be reached, its raw error does not say that
			const message = oidc.error.source === 'signinRedirect' ? t('login_error_description') : oidc.error.message;
			simpleError({ title: t('error_title'), message });
		}
	}, [oidc.error, simpleError, t]);

	// an expired user would stay in storage and be sent with every request
	useEffect(() => oidc.events.addAccessTokenExpired(() => void oidc.removeUser()), [oidc]);

	// upda ended the session while the library still holds a user, which the login page would take for a rejected
	// sign-in and not redirect
	useEffect(() => {
		if (expired && oidc.user) {
			void oidc.removeUser();
		}
	}, [expired, oidc]);

	// the user is gone without signing out, so the session at upda ended as well
	useEffect(() => {
		if (!oidc.isLoading && !oidc.user && isAuthenticated) {
			dispatch(updateAuth({ isAuthenticated: false, expired: true }));
		}
	}, [oidc.isLoading, oidc.user, isAuthenticated, dispatch]);

	const login = useCallback(
		async ({ returnTo, preLogin = noop, postLogin = noop }: AuthContextLoginArgs) => {
			preLogin();
			// resolves only when the redirect failed, the library reports that through oidc.error instead of throwing
			await oidc.signinRedirect({ state: { returnTo } satisfies SigninState });
			postLogin();
		},
		[oidc]
	);

	const logout = useCallback(
		async ({ preLogout = noop, postLogout = noop }: AuthContextLogoutArgs) => {
			preLogout();
			dispatch(updateAuth({ isAuthenticated: false, profile: undefined }));
			try {
				await oidc.signoutRedirect();
			} catch {
				// an identity provider without an end session endpoint can only forget the user locally
				await oidc.removeUser();
			}
			postLogout();
		},
		[oidc, dispatch]
	);

	const rehydrate = useCallback(
		async ({ preRehydrate = noop, postRehydrate = noop }: AuthContextRehydrateArgs) => {
			preRehydrate();
			if (oidc.user?.expired) {
				// left over from an earlier visit, upda would only reject it
				await oidc.removeUser();
			} else if (oidc.user) {
				const { isSuccess, data } = await triggerProfile();
				if (isSuccess) {
					dispatch(updateAuth({ isAuthenticated: true, profile: data?.data }));
				} else {
					// usually a token upda does not accept, e.g. for a different audience
					simpleError({ title: t('error_title'), message: t('profile_error_description') });
				}
			}
			postRehydrate();
		},
		[oidc, triggerProfile, dispatch, simpleError, t]
	);

	const value = useMemo(
		() => ({ login, logout, rehydrate, profile: profileData, isAuthenticated }),
		[login, logout, rehydrate, profileData, isAuthenticated]
	);

	// rehydrating before the identity provider's answer is processed would find no user
	if (oidc.isLoading) {
		return <Spin fullscreen size="large" indicator={<LoadingOutlined />} />;
	}

	return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
};

export const AuthProviderOidc: FC<{ children: ReactNode }> = ({ children }) => {
	const settings = useMemo(oidcSettings, []);
	const navigate = useNavigate();

	// drops code and state from the address once the identity provider returned, so a reload does not reuse them,
	// then goes back to where the sign-in started
	const onSigninCallback = useCallback(
		(user: User | undefined) => {
			window.history.replaceState({}, document.title, `${window.location.pathname}${window.location.hash}`);
			const returnTo = (user?.state as SigninState | undefined)?.returnTo;
			if (returnTo) {
				navigate(returnTo, { replace: true });
			}
		},
		[navigate]
	);

	return (
		<OidcAuthProvider {...settings} onSigninCallback={onSigninCallback}>
			<AuthProviderOidcContext>{children}</AuthProviderOidcContext>
		</OidcAuthProvider>
	);
};
