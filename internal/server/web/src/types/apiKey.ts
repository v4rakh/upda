import { Role } from './auth';

export type ApiKeysResponse = {
	data: {
		content: ApiKeyResponse[];
	};
};

export interface ApiKeyResponse {
	id: string;
	label: string;
	role: Role;
	ownerId: string;
	owner: string;
	expiresAt?: string;
	key?: string;
	createdAt: string;
	updatedAt: string;
}

export interface ApiKeySingleResponse {
	data: ApiKeyResponse;
}

export type CreateApiKeyRequest = {
	label: string;
	role: Role;
	expiresAt: string | null;
};
