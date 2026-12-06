import {
	applyUpdatePaginationToQueryParams,
	applyUpdateSortToQueryParams,
	applyUpdateViewToQueryParams,
	getUpdateSortOrder,
	getUpdateViewPagination
} from './updateHelper';
import UpdateFilterQueryParamNames from '../constants/api/updateFilterQueryParamNames';
import UpdateOrder from '../constants/api/updateOrder';
import UpdateOrderBy from '../constants/api/updateOrderBy';
import {
	TABLE_PAGE_DEFAULT_OPTIONS,
	TABLE_PAGE_SIZE_DEFAULT,
	UPDATES_CARD_PAGE_DEFAULT_OPTIONS,
	UPDATES_CARD_PAGE_SIZE_DEFAULT
} from '../constants/pagination';
import UpdateViewMode from '../constants/updateViewMode';

describe('getUpdateViewPagination', () => {
	it('returns the table defaults for the table view', () => {
		expect(getUpdateViewPagination(UpdateViewMode.TABLE)).toEqual({ page: 1, pageSize: TABLE_PAGE_SIZE_DEFAULT });
	});

	it('returns the card defaults for the card view', () => {
		expect(getUpdateViewPagination(UpdateViewMode.CARD)).toEqual({
			page: 1,
			pageSize: UPDATES_CARD_PAGE_SIZE_DEFAULT
		});
	});

	// a size carried over from the other view would not be selectable in the size changer
	it('defaults to a page size each view actually offers', () => {
		expect(TABLE_PAGE_DEFAULT_OPTIONS).toContain(`${TABLE_PAGE_SIZE_DEFAULT}`);
		expect(UPDATES_CARD_PAGE_DEFAULT_OPTIONS).toContain(`${UPDATES_CARD_PAGE_SIZE_DEFAULT}`);
	});
});

describe('applyUpdateViewToQueryParams', () => {
	it('resets the pagination to the defaults of the view being switched to', () => {
		const current = new URLSearchParams({
			[UpdateFilterQueryParamNames.PAGE]: '7',
			[UpdateFilterQueryParamNames.PAGE_SIZE]: '512'
		});

		const table = applyUpdateViewToQueryParams(current, UpdateViewMode.TABLE);
		expect(table.get(UpdateFilterQueryParamNames.PAGE)).toBe('1');
		expect(table.get(UpdateFilterQueryParamNames.PAGE_SIZE)).toBe(`${TABLE_PAGE_SIZE_DEFAULT}`);

		const card = applyUpdateViewToQueryParams(current, UpdateViewMode.CARD);
		expect(card.get(UpdateFilterQueryParamNames.PAGE)).toBe('1');
		expect(card.get(UpdateFilterQueryParamNames.PAGE_SIZE)).toBe(`${UPDATES_CARD_PAGE_SIZE_DEFAULT}`);
	});

	it('sets the page size once, replacing a repeated parameter', () => {
		const current = new URLSearchParams();
		current.append(UpdateFilterQueryParamNames.PAGE_SIZE, '4');
		current.append(UpdateFilterQueryParamNames.PAGE_SIZE, '8');

		const next = applyUpdateViewToQueryParams(current, UpdateViewMode.TABLE);
		expect(next.getAll(UpdateFilterQueryParamNames.PAGE_SIZE)).toEqual([`${TABLE_PAGE_SIZE_DEFAULT}`]);
	});

	it('keeps every filter, including repeated state values', () => {
		const current = new URLSearchParams({
			[UpdateFilterQueryParamNames.SEARCH_TERM]: 'nginx',
			[UpdateFilterQueryParamNames.SEARCH_IN]: 'application',
			[UpdateFilterQueryParamNames.ORDER_BY]: 'created_at',
			[UpdateFilterQueryParamNames.ORDER]: 'asc'
		});
		current.append(UpdateFilterQueryParamNames.STATE, 'pending');
		current.append(UpdateFilterQueryParamNames.STATE, 'ignored');

		const next = applyUpdateViewToQueryParams(current, UpdateViewMode.TABLE);

		expect(next.get(UpdateFilterQueryParamNames.SEARCH_TERM)).toBe('nginx');
		expect(next.get(UpdateFilterQueryParamNames.SEARCH_IN)).toBe('application');
		expect(next.get(UpdateFilterQueryParamNames.ORDER_BY)).toBe('created_at');
		expect(next.get(UpdateFilterQueryParamNames.ORDER)).toBe('asc');
		expect(next.getAll(UpdateFilterQueryParamNames.STATE)).toEqual(['pending', 'ignored']);
	});

	it('leaves the given parameters untouched', () => {
		const current = new URLSearchParams({ [UpdateFilterQueryParamNames.PAGE_SIZE]: '512' });

		applyUpdateViewToQueryParams(current, UpdateViewMode.TABLE);

		expect(current.get(UpdateFilterQueryParamNames.PAGE_SIZE)).toBe('512');
	});
});

describe('applyUpdatePaginationToQueryParams', () => {
	it('keeps the chosen page while the page size stays the same', () => {
		const next = applyUpdatePaginationToQueryParams(new URLSearchParams(), 3, 15, 15);

		expect(next.get(UpdateFilterQueryParamNames.PAGE)).toBe('3');
		expect(next.get(UpdateFilterQueryParamNames.PAGE_SIZE)).toBe('15');
	});

	it('starts over at the first page when the page size changed', () => {
		const next = applyUpdatePaginationToQueryParams(new URLSearchParams(), 3, 50, 15);

		expect(next.get(UpdateFilterQueryParamNames.PAGE)).toBe('1');
		expect(next.get(UpdateFilterQueryParamNames.PAGE_SIZE)).toBe('50');
	});

	it('keeps every filter and leaves the given parameters untouched', () => {
		const current = new URLSearchParams({ [UpdateFilterQueryParamNames.PAGE]: '7' });
		current.append(UpdateFilterQueryParamNames.STATE, 'pending');
		current.append(UpdateFilterQueryParamNames.STATE, 'ignored');

		const next = applyUpdatePaginationToQueryParams(current, 2, 15, 15);

		expect(next.getAll(UpdateFilterQueryParamNames.STATE)).toEqual(['pending', 'ignored']);
		expect(next.getAll(UpdateFilterQueryParamNames.PAGE)).toEqual(['2']);
		expect(current.get(UpdateFilterQueryParamNames.PAGE)).toBe('7');
	});
});

describe('getUpdateSortOrder', () => {
	// the filter panel shows the same fallback, so the two have to agree on an URL without a sort
	it('falls back to the order the API applies', () => {
		const empty = new URLSearchParams();

		expect(getUpdateSortOrder(empty, 'updatedAt')).toBe('descend');
		expect(getUpdateSortOrder(empty, 'createdAt')).toBeNull();
		expect(getUpdateSortOrder(empty, 'application')).toBeNull();
	});

	it('reads an explicit sort, matching the column against the API field name', () => {
		const params = new URLSearchParams({
			[UpdateFilterQueryParamNames.ORDER_BY]: UpdateOrderBy.CREATED_AT,
			[UpdateFilterQueryParamNames.ORDER]: UpdateOrder.ASC
		});

		expect(getUpdateSortOrder(params, 'createdAt')).toBe('ascend');
		expect(getUpdateSortOrder(params, 'updatedAt')).toBeNull();
	});
});

describe('applyUpdateSortToQueryParams', () => {
	it('writes the column as the API field name', () => {
		const next = applyUpdateSortToQueryParams(new URLSearchParams(), 'createdAt', 'ascend');

		expect(next.get(UpdateFilterQueryParamNames.ORDER_BY)).toBe(UpdateOrderBy.CREATED_AT);
		expect(next.get(UpdateFilterQueryParamNames.ORDER)).toBe(UpdateOrder.ASC);
	});

	it('drops both values without a direction, which leaves the order the API applies', () => {
		const current = new URLSearchParams({
			[UpdateFilterQueryParamNames.ORDER_BY]: UpdateOrderBy.HOST,
			[UpdateFilterQueryParamNames.ORDER]: UpdateOrder.ASC,
			[UpdateFilterQueryParamNames.SEARCH_TERM]: 'nginx'
		});

		const next = applyUpdateSortToQueryParams(current, 'host', null);

		expect(next.has(UpdateFilterQueryParamNames.ORDER_BY)).toBe(false);
		expect(next.has(UpdateFilterQueryParamNames.ORDER)).toBe(false);
		expect(next.get(UpdateFilterQueryParamNames.SEARCH_TERM)).toBe('nginx');
		expect(current.get(UpdateFilterQueryParamNames.ORDER_BY)).toBe(UpdateOrderBy.HOST);
	});

	it('round trips every direction of the column the fallback points at', () => {
		(['ascend', 'descend'] as const).forEach((order) => {
			const next = applyUpdateSortToQueryParams(new URLSearchParams(), 'updatedAt', order);
			expect(getUpdateSortOrder(next, 'updatedAt')).toBe(order);
		});
	});
});
