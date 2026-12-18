import PrimaryMenu from './PrimaryMenu';
import AppPaths from '../constants/appPaths';
import { TFunction } from 'i18next';
import { act } from 'react';
import { createRoot, Root } from 'react-dom/client';

const navigate = vi.fn();
const profile = vi.hoisted(() => ({ preferredUsername: 'tester', roles: ['viewer', 'operator', 'admin'] }));
const mcp = vi.hoisted(() => ({ enabled: true }));

vi.mock('react-router', () => ({
	useNavigate: () => navigate
}));

vi.mock('../utils/featureHelper', () => ({
	mcpEnabled: () => mcp.enabled
}));

vi.mock('../auth/AuthContext', () => ({
	useAuth: () => ({
		isAuthenticated: true,
		logout: vi.fn(),
		profile
	})
}));

// antd reads the viewport through APIs jsdom does not implement
const mockViewport = (width: number): void => {
	window.matchMedia = ((query: string) => {
		const min = /min-width:\s*(\d+(?:\.\d+)?)px/.exec(query);
		const max = /max-width:\s*(\d+(?:\.\d+)?)px/.exec(query);
		const matches = (!min || width >= parseFloat(min[1])) && (!max || width <= parseFloat(max[1]));

		return { matches, media: query, addEventListener: vi.fn(), removeEventListener: vi.fn(), onchange: null };
	}) as unknown as typeof window.matchMedia;
};

const t = ((key: string) => key) as unknown as TFunction;

let container: HTMLElement;
let root: Root;

const render = (width: number): void => {
	mockViewport(width);
	container = document.createElement('div');
	document.body.appendChild(container);
	root = createRoot(container);
	act(() => {
		root.render(<PrimaryMenu t={t} />);
	});
};

const click = (element: Element | null | undefined): void => {
	act(() => {
		(element as HTMLElement).click();
	});
};

beforeAll(() => {
	(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
	global.ResizeObserver = class {
		public observe = vi.fn();
		public unobserve = vi.fn();
		public disconnect = vi.fn();
	};
});

afterEach(() => {
	act(() => {
		root.unmount();
	});
	container.remove();
	document.body.innerHTML = '';
	navigate.mockReset();
	profile.roles = ['viewer', 'operator', 'admin'];
	mcp.enabled = true;
});

describe('PrimaryMenu on a phone', () => {
	it('replaces the bar with a single trigger', () => {
		render(375);

		expect(container.querySelector('.ant-menu-horizontal')).toBeNull();
		expect(container.querySelector('[aria-label="menu_open"]')).not.toBeNull();
	});

	it('offers every group and the user one tap deep in the drawer', () => {
		render(375);
		click(container.querySelector('[aria-label="menu_open"]'));

		const drawer = document.querySelector('.ant-drawer-body');
		expect(drawer).not.toBeNull();
		expect(drawer?.querySelector('.ant-menu-inline')).not.toBeNull();

		const entries = drawer?.textContent;
		expect(entries).toContain('updates');
		expect(entries).toContain('group_configuration');
		expect(entries).toContain('group_activity');
		expect(entries).toContain('tester');
	});

	it('expands the configuration group in place, split into its sections', () => {
		render(375);
		click(container.querySelector('[aria-label="menu_open"]'));
		click(document.querySelector('[data-menu-id$="menu_configuration"]'));

		const drawer = document.querySelector('.ant-drawer-body');
		expect(drawer?.querySelector('.ant-menu-submenu-open .ant-menu-sub')).not.toBeNull();

		const titles = drawer?.querySelectorAll('.ant-menu-item-group-title');
		expect([...(titles ?? [])].map((e) => e.textContent)).toEqual([
			'group_automation',
			'group_workflow',
			'group_access'
		]);
		expect(drawer?.textContent).toContain('secrets');
		expect(drawer?.textContent).toContain('state_transitions');
	});

	it('navigates and closes the drawer when a page is picked', () => {
		render(375);
		click(container.querySelector('[aria-label="menu_open"]'));
		click(document.querySelector(`[data-menu-id$="${AppPaths.UPDATES}"]`));

		expect(navigate).toHaveBeenCalledTimes(1);
		expect(document.querySelector('.ant-drawer-open')).toBeNull();
	});
});

describe('PrimaryMenu on a desktop', () => {
	it('keeps the horizontal bar with the groups collapsed', () => {
		render(1600);

		expect(container.querySelector('[aria-label="menu_open"]')).toBeNull();

		const bar = container.querySelector('.ant-menu-horizontal');
		expect(bar).not.toBeNull();
		expect(bar?.textContent).toContain('group_configuration');
		// the children live in a popup, not in the bar
		expect(bar?.textContent).not.toContain('secrets');
	});
});

describe('PrimaryMenu per role', () => {
	const entries = (): string => {
		click(container.querySelector('[aria-label="menu_open"]'));
		return document.querySelector('.ant-drawer-body')?.textContent ?? '';
	};

	it('shows a viewer updates and events but no automation', () => {
		profile.roles = ['viewer'];
		render(375);

		const text = entries();
		expect(text).toContain('updates');
		expect(text).toContain('events');
		expect(text).toContain('api_keys');
		expect(text).not.toContain('group_configuration');
		expect(text).not.toContain('action_invocations');
	});

	it('shows an operator the same as a viewer', () => {
		profile.roles = ['viewer', 'operator'];
		render(375);

		expect(entries()).not.toContain('group_configuration');
	});

	it('hides API keys without MCP', () => {
		mcp.enabled = false;
		render(375);

		expect(entries()).not.toContain('api_keys');
	});

	it('leaves a user without a role only the logout', () => {
		profile.roles = [];
		render(375);

		const text = entries();
		expect(text).toContain('tester');
		expect(text).not.toContain('updates');
	});
});
