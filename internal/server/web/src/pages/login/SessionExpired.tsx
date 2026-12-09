import { useAuth } from '../../auth/AuthContext';
import AppPaths from '../../constants/appPaths';
import { useReturnTo } from '../../router/RequireAuth';
import { getPageFullPath } from '../../utils/urlHelper';
import { Button, Result } from 'antd';
import { useTranslation } from 'react-i18next';
import { Navigate, useNavigate } from 'react-router';

// a page of its own instead of a dialog over the old one, which would keep requesting and failing in the background
const SessionExpired = () => {
	const [t] = useTranslation('session_expired');
	const { isAuthenticated } = useAuth();
	const navigate = useNavigate();
	const from = useReturnTo();

	if (isAuthenticated) {
		return <Navigate to={from ?? getPageFullPath(AppPaths.HOME)} replace={true} />;
	}

	return (
		<Result
			status="warning"
			title={t('title')}
			subTitle={t('description')}
			extra={
				<Button
					type="primary"
					autoFocus
					onClick={() => navigate(getPageFullPath(AppPaths.LOGIN), { state: { from }, replace: true })}>
					{t('submit')}
				</Button>
			}
		/>
	);
};

export default SessionExpired;
