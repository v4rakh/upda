import { injectEndpoints } from './index';
import ApiTags from '../constants/apiTags';
import ApiVersion from '../constants/apiVersion';
import { ApiKeySingleResponse, ApiKeysResponse, CreateApiKeyRequest } from '../types';

export const apiKeysApi = injectEndpoints({
	endpoints: (build) => {
		return {
			getApiKeys: build.query<ApiKeysResponse, void>({
				query: () => {
					return { url: `${ApiVersion.V1}/api-keys` };
				},
				providesTags: [ApiTags.ApiKeys]
			}),
			createApiKey: build.mutation<ApiKeySingleResponse, CreateApiKeyRequest>({
				query: (body) => ({ url: `${ApiVersion.V1}/api-keys`, method: 'POST', body }),
				invalidatesTags: (result, error) => (error ? [] : [ApiTags.ApiKeys])
			}),
			deleteApiKey: build.mutation<void, { id: string }>({
				query: ({ id }) => ({ url: `${ApiVersion.V1}/api-keys/${id}`, method: 'DELETE' }),
				invalidatesTags: (result, error) => (error ? [] : [ApiTags.ApiKeys])
			})
		};
	}
});

export const { useGetApiKeysQuery, useCreateApiKeyMutation, useDeleteApiKeyMutation } = apiKeysApi;
