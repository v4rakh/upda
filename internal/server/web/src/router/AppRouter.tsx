import { RequireAuth } from './RequireAuth';
import AuthType from '../auth/AuthType';
import AppPathParamNames from '../constants/appPathParamNames';
import AppPaths from '../constants/appPaths';
import getConfiguration from '../getConfiguration';
import AppLayout from '../layout/AppLayout';
import ActionInvocationsPage from '../pages/action-invocations/ActionInvocationsPage';
import ActionsPage from '../pages/actions/ActionsPage';
import ApiKeysPage from '../pages/api-keys/ApiKeysPage';
import ConstantsPage from '../pages/constants/ConstantsPage';
import ErrorPage404 from '../pages/error-pages/ErrorPage404';
import EventsPage from '../pages/events/EventsPage';
import Home from '../pages/home/Home';
import OidcLogin from '../pages/login/OidcLogin';
import SessionExpired from '../pages/login/SessionExpired';
import SessionLogin from '../pages/login/SessionLogin';
import SecretsPage from '../pages/secrets/SecretsPage';
import StateDefinitionSinglePage from '../pages/state-definitions/StateDefinitionSinglePage';
import StateDefinitionsPage from '../pages/state-definitions/StateDefinitionsPage';
import StateTransitionsPage from '../pages/state-transitions/StateTransitionsPage';
import UpdateSinglePage from '../pages/updates/UpdateSinglePage';
import UpdatesPage from '../pages/updates/UpdatesPage';
import WebhooksPage from '../pages/webhooks/WebhooksPage';
import { Role } from '../types';
import { mcpEnabled } from '../utils/featureHelper';
import { getAppBasePath } from '../utils/urlHelper';
import React from 'react';
import { Route, Routes } from 'react-router';

const AppRouter = () => {
	return (
		<Routes>
			<Route path={getAppBasePath()} element={<AppLayout />}>
				<Route index element={<Home />} />
				<Route
					path={AppPaths.LOGIN}
					element={getConfiguration().VITE_AUTH_TYPE === AuthType.OIDC ? <OidcLogin /> : <SessionLogin />}
				/>
				<Route path={AppPaths.SESSION_EXPIRED} element={<SessionExpired />} />
				<Route
					path={AppPaths.UPDATES}
					element={
						<RequireAuth>
							<UpdatesPage />
						</RequireAuth>
					}
				/>
				<Route
					path={`${AppPaths.UPDATES}/:${AppPathParamNames.UPDATE_ID}`}
					element={
						<RequireAuth>
							<UpdateSinglePage />
						</RequireAuth>
					}
				/>
				<Route
					path={AppPaths.WEBHOOKS}
					element={
						<RequireAuth role={Role.ADMIN}>
							<WebhooksPage />
						</RequireAuth>
					}
				/>
				<Route
					path={AppPaths.ACTIONS}
					element={
						<RequireAuth role={Role.ADMIN}>
							<ActionsPage />
						</RequireAuth>
					}
				/>
				<Route
					path={AppPaths.ACTION_INVOCATIONS}
					element={
						<RequireAuth role={Role.ADMIN}>
							<ActionInvocationsPage />
						</RequireAuth>
					}
				/>
				<Route
					path={AppPaths.SECRETS}
					element={
						<RequireAuth role={Role.ADMIN}>
							<SecretsPage />
						</RequireAuth>
					}
				/>
				{mcpEnabled() && (
					<Route
						path={AppPaths.API_KEYS}
						element={
							<RequireAuth>
								<ApiKeysPage />
							</RequireAuth>
						}
					/>
				)}
				<Route
					path={AppPaths.CONSTANTS}
					element={
						<RequireAuth role={Role.ADMIN}>
							<ConstantsPage />
						</RequireAuth>
					}
				/>
				<Route
					path={AppPaths.EVENTS}
					element={
						<RequireAuth>
							<EventsPage />
						</RequireAuth>
					}
				/>
				<Route
					path={AppPaths.STATE_DEFINITIONS}
					element={
						<RequireAuth role={Role.ADMIN}>
							<StateDefinitionsPage />
						</RequireAuth>
					}
				/>
				<Route
					path={`${AppPaths.STATE_DEFINITIONS}/:${AppPathParamNames.STATE_DEFINITION_ID}`}
					element={
						<RequireAuth role={Role.ADMIN}>
							<StateDefinitionSinglePage />
						</RequireAuth>
					}
				/>
				<Route
					path={AppPaths.STATE_TRANSITIONS}
					element={
						<RequireAuth role={Role.ADMIN}>
							<StateTransitionsPage />
						</RequireAuth>
					}
				/>
				<Route path="*" element={<ErrorPage404 />} />
			</Route>
		</Routes>
	);
};
export default AppRouter;
