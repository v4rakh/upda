import { useAuth } from '../../auth/AuthContext';
import AppPaths from '../../constants/appPaths';
import { useReturnTo } from '../../router/RequireAuth';
import { getPageFullPath } from '../../utils/urlHelper';
import AppBreadcrumb from '../common/AppBreadcrumb';
import { LoadingOutlined } from '@ant-design/icons';
import { Button, Card, Flex, Spin } from 'antd';
import { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useAuth as useOidcAuth } from 'react-oidc-context';
import { useNavigate } from 'react-router';

const OidcLogin = () => {
	const [t] = useTranslation('oidc_login');
	const { login, isAuthenticated } = useAuth();
	const oidc = useOidcAuth();
	const [isLoggingIn, setIsLoggingIn] = useState(false);
	const navigate = useNavigate();
	const from = useReturnTo();
	// effects run twice in strict mode, which would start a second redirect
	const redirected = useRef(false);

	const onLogin = useCallback(() => {
		login({
			credentials: undefined,
			returnTo: from,
			preLogin: () => setIsLoggingIn(true),
			postLogin: () => setIsLoggingIn(false)
		});
	}, [login, from]);

	// a user the identity provider knows but upda rejected, or a failed sign-in, would be sent straight back here,
	// so only a user without any sign-in attempt is redirected without asking; a failed renewal ended a session instead
	const canRedirect = !oidc.user && (!oidc.error || oidc.error.source === 'renewSilent');

	useEffect(() => {
		if (isAuthenticated) {
			navigate(from ?? getPageFullPath(AppPaths.HOME), { replace: true });
		} else if (canRedirect && !oidc.activeNavigator && !redirected.current) {
			redirected.current = true;
			onLogin();
		}
	}, [isAuthenticated, canRedirect, oidc.activeNavigator, navigate, onLogin, from]);

	if (canRedirect) {
		return <Spin fullscreen size="large" indicator={<LoadingOutlined />} />;
	}

	return (
		<>
			<AppBreadcrumb items={[{ label: t('title'), active: true, path: '' }]} />
			<Flex justify="center" align="center">
				<Card type="inner" title={t('title')}>
					<Button type="primary" onClick={onLogin} loading={isLoggingIn} autoFocus>
						{t('submit')}
					</Button>
				</Card>
			</Flex>
		</>
	);
};

export default OidcLogin;
