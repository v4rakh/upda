import { createSlice, PayloadAction } from '@reduxjs/toolkit';
import { AuthProfile } from '../types';

export type Auth = {
	isAuthenticated: boolean;
	profile?: AuthProfile;
	expired?: boolean;
};
const initialState: Auth = {
	isAuthenticated: false
};

const authSlice = createSlice({
	name: 'auth',
	initialState,
	reducers: {
		updateAuth: (_, { payload: { isAuthenticated, profile, expired } }: PayloadAction<Auth>): Auth => {
			return { isAuthenticated, profile, expired };
		}
	}
});

export const { updateAuth } = authSlice.actions;

export default authSlice.reducer;
