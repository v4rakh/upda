import UpdatesTable from './UpdatesTable';
import UpdateFilterQueryParamNames from '../../constants/api/updateFilterQueryParamNames';
import UpdateOrder from '../../constants/api/updateOrder';
import UpdateOrderBy from '../../constants/api/updateOrderBy';
import { UpdateResponse } from '../../types';
import { act } from 'react';
import { createRoot, Root } from 'react-dom/client';

let searchParams = new URLSearchParams();
const setSearchParams = vi.fn();

vi.mock('react-router', () => ({
	useNavigate: () => vi.fn(),
	useSearchParams: () => [searchParams, setSearchParams]
}));

vi.mock('react-i18next', () => ({
	useTranslation: () => [(key: string) => key]
}));

vi.mock('../../api/updateStateDefinitionsApi', () => ({
	useGetUpdateStateDefinitionsQuery: () => ({ data: { data: { content: [] } } })
}));

vi.mock('../../providers/LocaleContextProvider', () => ({
	useLocaleProviderContext: () => ({ locale: 'en-US' })
}));

// each cell component pulls in its own queries
vi.mock('./UpdateActions', () => ({ default: () => null }));
vi.mock('./UpdateFilterLink', () => ({ default: () => null }));
vi.mock('./UpdateStateTag', () => ({ default: () => null }));

const entity: UpdateResponse = {
	id: 'ac4b9b0e-2c5f-4b5e-9f8f-5f4b9b0e2c5f',
	application: 'nginx',
	provider: 'renovate',
	host: 'server',
	version: '1.2.3',
	state: 'pending',
	createdAt: '2026-01-02T03:04:05Z',
	updatedAt: '2026-01-02T03:04:05Z'
};

let container: HTMLElement;
let root: Root;

const render = (): void => {
	container = document.createElement('div');
	document.body.appendChild(container);
	root = createRoot(container);
	act(() => {
		root.render(<UpdatesTable content={[entity]} page={1} pageSize={15} total={1} />);
	});
};

const clickHeader = (title: string): void => {
	const header = [...container.querySelectorAll('th.ant-table-column-has-sorters')].find((e) =>
		e.textContent?.includes(title)
	);
	expect(header).not.toBeUndefined();
	act(() => {
		(header as HTMLElement).click();
	});
};

const lastSort = (): URLSearchParams => {
	expect(setSearchParams).toHaveBeenCalledTimes(1);
	return setSearchParams.mock.calls[0][0] as URLSearchParams;
};

beforeAll(() => {
	(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
	global.ResizeObserver = class {
		public observe = vi.fn();
		public unobserve = vi.fn();
		public disconnect = vi.fn();
	};
	window.matchMedia = ((query: string) => ({
		matches: true,
		media: query,
		addEventListener: vi.fn(),
		removeEventListener: vi.fn(),
		onchange: null
	})) as unknown as typeof window.matchMedia;
});

afterEach(() => {
	act(() => {
		root.unmount();
	});
	container.remove();
	document.body.innerHTML = '';
	searchParams = new URLSearchParams();
	setSearchParams.mockReset();
});

describe('UpdatesTable sorting', () => {
	// without sortDirections, antd's step after descending is "no sort" and the fallback made it descending again
	it('turns the default column around on a click', () => {
		render();

		clickHeader('col_updated_at');

		expect(lastSort().get(UpdateFilterQueryParamNames.ORDER_BY)).toBe(UpdateOrderBy.UPDATED_AT);
		expect(lastSort().get(UpdateFilterQueryParamNames.ORDER)).toBe(UpdateOrder.ASC);
	});

	it('sorts another column newest first and keeps the page size', () => {
		render();

		clickHeader('col_application');

		expect(lastSort().get(UpdateFilterQueryParamNames.ORDER_BY)).toBe(UpdateOrderBy.APPLICATION);
		expect(lastSort().get(UpdateFilterQueryParamNames.ORDER)).toBe(UpdateOrder.DESC);
		expect(lastSort().get(UpdateFilterQueryParamNames.PAGE_SIZE)).toBe('15');
		expect(lastSort().get(UpdateFilterQueryParamNames.PAGE)).toBe('1');
	});

	it('clears the sort of a column it is already sorted by, back to the order the API applies', () => {
		searchParams = new URLSearchParams({
			[UpdateFilterQueryParamNames.ORDER_BY]: UpdateOrderBy.HOST,
			[UpdateFilterQueryParamNames.ORDER]: UpdateOrder.ASC
		});
		render();

		clickHeader('col_host');

		expect(lastSort().has(UpdateFilterQueryParamNames.ORDER_BY)).toBe(false);
		expect(lastSort().has(UpdateFilterQueryParamNames.ORDER)).toBe(false);
	});
});
