import { applyUpdateViewToQueryParams, getUpdateViewPagination } from './updateHelper';
import UpdateFilterQueryParamNames from '../constants/api/updateFilterQueryParamNames';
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
