import UpdateFilterQueryParamNames from '../constants/api/updateFilterQueryParamNames';
import {
	TABLE_PAGE_DEFAULT,
	TABLE_PAGE_SIZE_DEFAULT,
	UPDATES_CARD_PAGE_DEFAULT,
	UPDATES_CARD_PAGE_SIZE_DEFAULT
} from '../constants/pagination';
import UpdateViewMode from '../constants/updateViewMode';
import { UpdateStateDefinition, UpdateStateValue } from '../types';

export interface UpdateViewPagination {
	page: number;
	pageSize: number;
}

export const getUpdateViewPagination = (view: UpdateViewMode): UpdateViewPagination =>
	view === UpdateViewMode.TABLE
		? { page: TABLE_PAGE_DEFAULT, pageSize: TABLE_PAGE_SIZE_DEFAULT }
		: { page: UPDATES_CARD_PAGE_DEFAULT, pageSize: UPDATES_CARD_PAGE_SIZE_DEFAULT };

export const applyUpdateViewToQueryParams = (queryParams: URLSearchParams, view: UpdateViewMode): URLSearchParams => {
	const next = new URLSearchParams(queryParams);
	const { page, pageSize } = getUpdateViewPagination(view);

	next.set(UpdateFilterQueryParamNames.PAGE, `${page}`);
	next.set(UpdateFilterQueryParamNames.PAGE_SIZE, `${pageSize}`);

	return next;
};

/**
 * Returns color for a state from state definitions
 * @param state the state name
 * @param definitions array of state definitions
 */
export const getUpdateStateColorFromDefinitions = (
	state: UpdateStateValue,
	definitions: UpdateStateDefinition[] | undefined
): string => {
	const stateDef = definitions?.find((s) => s.name === state);
	return stateDef?.color ?? 'gray';
};

/**
 * Returns label for a state from state definitions
 * @param state the state name
 * @param definitions array of state definitions
 */
export const getUpdateStateLabelFromDefinitions = (
	state: UpdateStateValue,
	definitions: UpdateStateDefinition[] | undefined
): string => {
	const stateDef = definitions?.find((s) => s.name === state);
	return stateDef?.label ?? state;
};

/**
 * Returns icon for a state from state definitions
 * @param state the state name
 * @param definitions array of state definitions
 */
export const getUpdateStateIconFromDefinitions = (
	state: UpdateStateValue,
	definitions: UpdateStateDefinition[] | undefined
): string | undefined => {
	const stateDef = definitions?.find((s) => s.name === state);
	return stateDef?.icon;
};
