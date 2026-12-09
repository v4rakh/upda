import ApiTags from '../constants/apiTags';
import getConfiguration from '../getConfiguration';
import { updateAuth } from '../slices/authSlice';
import { BaseQueryApi, createApi, FetchArgs, fetchBaseQuery } from '@reduxjs/toolkit/query/react';
import AuthType from '../auth/AuthType';
import { getOidcAccessToken } from '../auth/oidc';
import type { RootState } from '../store';

const baseQuery = fetchBaseQuery({
	baseUrl: getConfiguration().VITE_API_URL,
	credentials: getConfiguration().VITE_AUTH_TYPE === AuthType.SESSION ? 'include' : undefined,
	prepareHeaders: (headers) => {
		const token = getConfiguration().VITE_AUTH_TYPE === AuthType.OIDC ? getOidcAccessToken() : undefined;
		if (token) {
			headers.set('Authorization', `Bearer ${token}`);
		}
		return headers;
	}
});

const baseQueryWithReAuth = async (args: string | FetchArgs, api: BaseQueryApi, extraOptions: any) => {
	let result = await baseQuery(args, api, extraOptions);

	if (result?.meta?.response?.status === 401) {
		// only the first of several failing requests still sees the session, the others must not clear the flag
		if ((api.getState() as RootState).auth.isAuthenticated) {
			api.dispatch(updateAuth({ isAuthenticated: false, expired: true }));
		}
		result = await baseQuery(args, api, extraOptions);
	}

	return result;
};

export const api = createApi({
	reducerPath: 'api',
	baseQuery: baseQueryWithReAuth,
	refetchOnMountOrArgChange: true,
	tagTypes: Object.values(ApiTags),
	endpoints: () => ({})
});

export const { injectEndpoints } = api;
