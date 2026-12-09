export enum Role {
	VIEWER = 'viewer',
	OPERATOR = 'operator',
	ADMIN = 'admin'
}

export type AuthProfile = {
	subject: string;
	preferredUsername: string;
	roles: Role[];
};

export type AuthProfileResponse = {
	data: AuthProfile;
};

export interface AuthTypeSessionLoginRequest {
	username: string;
	password: string;
}
