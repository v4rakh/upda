import { useAuth } from './AuthContext';
import { Role } from '../types';
import { useCallback } from 'react';

export const useHasRole = () => {
	const { profile } = useAuth();

	return useCallback((role: Role) => !!profile?.roles?.includes(role), [profile]);
};
