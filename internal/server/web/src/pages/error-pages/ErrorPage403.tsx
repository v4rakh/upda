import { useAuth } from '../../auth/AuthContext';
import { Button, Result } from 'antd';
import { useTranslation } from 'react-i18next';

// a user without a role would only ever be sent back here, so signing out is the only way forward
const ErrorPage403 = () => {
	const [t] = useTranslation('error');
	const { logout } = useAuth();

	return (
		<Result
			status="403"
			title={t('403_title')}
			subTitle={t('403_description')}
			extra={
				<Button type="primary" onClick={() => logout({})}>
					{t('logout')}
				</Button>
			}
		/>
	);
};
export default ErrorPage403;
