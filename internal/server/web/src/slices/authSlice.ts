import { createSlice, PayloadAction } from '@reduxjs/toolkit';
import { AuthProfile } from '../types';

export type Auth = {
	isAuthenticated: boolean;
	profile?: AuthProfile;
	// an authenticated session ended on its own, as opposed to never having signed in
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
