import { useAuth } from '../auth/AuthContext';
import { useHasRole } from '../auth/useHasRole';
import AppPaths from '../constants/appPaths';
import ErrorPage403 from '../pages/error-pages/ErrorPage403';
import { RootState } from '../store';
import { Role } from '../types';
import { getPageFullPath } from '../utils/urlHelper';
import { FC, ReactNode } from 'react';
import { useSelector } from 'react-redux';
import { Navigate, useLocation } from 'react-router';

export const RequireAuth: FC<{ role?: Role; children: ReactNode | ReactNode[] }> = ({
	role = Role.VIEWER,
	children
}): ReactNode => {
	const { isAuthenticated } = useAuth();
	const expired = useSelector((state: RootState) => state.auth.expired);
	const hasRole = useHasRole();
	const location = useLocation();

	if (!isAuthenticated) {
		return (
			<Navigate
				to={getPageFullPath(expired ? AppPaths.SESSION_EXPIRED : AppPaths.LOGIN)}
				state={{ from: `${location.pathname}${location.search}` }}
				replace={true}
			/>
		);
	}

	return hasRole(role) ? <>{children}</> : <ErrorPage403 />;
};

export const useReturnTo = (): string | undefined => (useLocation().state as { from?: string } | null)?.from;
