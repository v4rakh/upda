import { useAuth } from './AuthContext';
import { Role } from '../types';
import { useCallback } from 'react';

// mirrors the backend, which grants every role up to the highest one, so a plain lookup is enough
export const useHasRole = () => {
	const { profile } = useAuth();

	return useCallback((role: Role) => !!profile?.roles?.includes(role), [profile]);
};
