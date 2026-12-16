import { convertToLowerCaseUnderscore } from './apiHelper';
import UpdateFilterQueryParamNames from '../constants/api/updateFilterQueryParamNames';
import UpdateOrder from '../constants/api/updateOrder';
import UpdateOrderBy from '../constants/api/updateOrderBy';
import {
	TABLE_PAGE_DEFAULT,
	TABLE_PAGE_SIZE_DEFAULT,
	UPDATES_CARD_PAGE_DEFAULT,
	UPDATES_CARD_PAGE_SIZE_DEFAULT
} from '../constants/pagination';
import UpdateViewMode from '../constants/updateViewMode';
import { UpdateStateDefinition, UpdateStateTransition, UpdateStateValue } from '../types';
import { SortOrder } from 'antd/es/table/interface';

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

export const applyUpdatePaginationToQueryParams = (
	queryParams: URLSearchParams,
	page: number,
	pageSize: number,
	currentPageSize: number
): URLSearchParams => {
	const next = new URLSearchParams(queryParams);

	next.set(UpdateFilterQueryParamNames.PAGE, `${pageSize === currentPageSize ? page : 1}`);
	next.set(UpdateFilterQueryParamNames.PAGE_SIZE, `${pageSize}`);

	return next;
};

export const getUpdateSortOrder = (queryParams: URLSearchParams, field: string): SortOrder => {
	const orderBy = queryParams.get(UpdateFilterQueryParamNames.ORDER_BY) ?? UpdateOrderBy.UPDATED_AT;
	const order = queryParams.get(UpdateFilterQueryParamNames.ORDER) ?? UpdateOrder.DESC;

	if (orderBy !== convertToLowerCaseUnderscore(field)) {
		return null;
	}

	return order === UpdateOrder.ASC ? 'ascend' : 'descend';
};

export const applyUpdateSortToQueryParams = (
	queryParams: URLSearchParams,
	field?: string,
	order?: SortOrder
): URLSearchParams => {
	const next = new URLSearchParams(queryParams);

	next.delete(UpdateFilterQueryParamNames.ORDER_BY);
	next.delete(UpdateFilterQueryParamNames.ORDER);

	if (field && order) {
		next.set(UpdateFilterQueryParamNames.ORDER_BY, convertToLowerCaseUnderscore(field));
		next.set(UpdateFilterQueryParamNames.ORDER, order === 'descend' ? UpdateOrder.DESC : UpdateOrder.ASC);
	}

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

// the states an update may move to, by the rules IsTransitionAllowed applies in the backend
export const allowedTargetStates = (
	states: UpdateStateDefinition[],
	transitions: UpdateStateTransition[],
	currentState: string
): UpdateStateDefinition[] => {
	const current = states.find((s) => s.name === currentState);
	if (!current) {
		return [];
	}
	const targets = new Set(transitions.filter((t) => t.fromState.id === current.id).map((t) => t.toState.id));
	return states.filter((s) => s.id !== current.id && (s.isInitial || targets.has(s.id)));
};
