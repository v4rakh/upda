import classes from './style/PrimaryMenu.module.less';

import { useAuth } from '../auth/AuthContext';
import { useHasRole } from '../auth/useHasRole';
import AppPaths from '../constants/appPaths';
import { Role } from '../types';
import { useLargestScreenSize } from '../use/useLargestScreenSize';
import { mcpEnabled } from '../utils/featureHelper';
import { getPageFullPath } from '../utils/urlHelper';
import {
	BarsOutlined,
	BuildOutlined,
	ClockCircleOutlined,
	FolderOutlined,
	HistoryOutlined,
	KeyOutlined,
	LinkOutlined,
	LoadingOutlined,
	LockOutlined,
	LogoutOutlined,
	MenuOutlined,
	PartitionOutlined,
	SettingOutlined,
	SwapOutlined,
	UnorderedListOutlined,
	UserOutlined
} from '@ant-design/icons';
import { Button, Drawer, Menu, MenuProps, Typography } from 'antd';
import { TFunction } from 'i18next';
import { noop } from 'lodash';
import { FC, ReactNode, useCallback, useMemo, useState } from 'react';
import { useNavigate } from 'react-router';

export interface PrimaryMenuProps {
	t: TFunction;
}

const { Text } = Typography;

const PrimaryMenu: FC<PrimaryMenuProps> = ({ t }): ReactNode => {
	const navigate = useNavigate();
	const { logout, profile, isAuthenticated } = useAuth();
	const hasRole = useHasRole();
	const { largest } = useLargestScreenSize();
	const [isLoggingOut, setIsLoggingOut] = useState(false);
	const [isDrawerOpen, setIsDrawerOpen] = useState(false);

	const preLogout = useCallback(() => {
		setIsLoggingOut(true);
	}, []);

	const postLogout = useCallback(() => {
		setIsLoggingOut(false);
	}, []);

	const onLogoutClicked = useCallback(() => {
		logout({ preLogout: preLogout, postLogout: postLogout });
	}, [logout, postLogout, preLogout]);

	const openDrawer = useCallback(() => {
		setIsDrawerOpen(true);
	}, []);

	const closeDrawer = useCallback(() => {
		setIsDrawerOpen(false);
	}, []);

	const primaryNavs = useMemo<MenuProps['items']>(() => {
		const navItem = (path: AppPaths, label: string, icon: ReactNode) => ({
			label,
			key: path,
			icon,
			onClick: () => navigate(getPageFullPath(path))
		});

		if (!isAuthenticated) {
			return [navItem(AppPaths.LOGIN, t('login'), <UserOutlined />)];
		}

		const logoutItem = {
			key: 'menu_logout',
			icon: isLoggingOut ? <LoadingOutlined /> : <LogoutOutlined />,
			label: (
				// white in the dark header, dark inside the drawer, so the colour comes from the menu item
				<Text strong ellipsis style={{ color: 'inherit' }}>
					{profile?.preferredUsername}
				</Text>
			),
			onClick: isLoggingOut ? noop : onLogoutClicked
		};

		if (!hasRole(Role.VIEWER)) {
			return [logoutItem];
		}

		if (!hasRole(Role.ADMIN)) {
			return [
				navItem(AppPaths.UPDATES, t('updates'), <UnorderedListOutlined />),
				navItem(AppPaths.EVENTS, t('events'), <ClockCircleOutlined />),
				...(mcpEnabled() ? [navItem(AppPaths.API_KEYS, t('api_keys'), <KeyOutlined />)] : []),
				logoutItem
			];
		}

		return [
			navItem(AppPaths.UPDATES, t('updates'), <UnorderedListOutlined />),
			{
				label: t('group_configuration'),
				key: 'menu_configuration',
				icon: <SettingOutlined />,
				children: [
					{
						type: 'group',
						label: t('group_automation'),
						key: 'menu_automation',
						children: [
							navItem(AppPaths.WEBHOOKS, t('webhooks'), <LinkOutlined />),
							navItem(AppPaths.ACTIONS, t('actions'), <BuildOutlined />),
							navItem(AppPaths.SECRETS, t('secrets'), <LockOutlined />),
							navItem(AppPaths.CONSTANTS, t('constants'), <FolderOutlined />)
						]
					},
					{
						type: 'group',
						label: t('group_workflow'),
						key: 'menu_workflow',
						children: [
							navItem(AppPaths.STATE_DEFINITIONS, t('state_definitions'), <PartitionOutlined />),
							navItem(AppPaths.STATE_TRANSITIONS, t('state_transitions'), <SwapOutlined />)
						]
					},
					...(mcpEnabled()
						? [
								{
									type: 'group' as const,
									label: t('group_access'),
									key: 'menu_access',
									children: [navItem(AppPaths.API_KEYS, t('api_keys'), <KeyOutlined />)]
								}
							]
						: [])
				]
			},
			{
				label: t('group_activity'),
				key: 'menu_activity',
				icon: <HistoryOutlined />,
				children: [
					navItem(AppPaths.ACTION_INVOCATIONS, t('action_invocations'), <BarsOutlined />),
					navItem(AppPaths.EVENTS, t('events'), <ClockCircleOutlined />)
				]
			},
			logoutItem
		];
	}, [isAuthenticated, hasRole, t, navigate, isLoggingOut, profile?.preferredUsername, onLogoutClicked]);

	// antd would push a grouped horizontal menu behind the overflow indicator, nesting a popup in a popup
	if (largest === 'xs') {
		return (
			<>
				<Button
					aria-label={t('menu_open')}
					className={classes.trigger}
					icon={<MenuOutlined />}
					onClick={openDrawer}
					type="text"
				/>
				<Drawer
					open={isDrawerOpen}
					onClose={closeDrawer}
					placement="left"
					width={260}
					styles={{ body: { padding: 0 } }}>
					<Menu mode="inline" selectable={false} items={primaryNavs} onClick={closeDrawer} />
				</Drawer>
			</>
		);
	}

	return (
		<Menu
			theme="dark"
			selectable={false}
			mode="horizontal"
			items={primaryNavs}
			style={{ flex: 1, minWidth: 0, borderBottom: 'none' }}
		/>
	);
};

export default PrimaryMenu;
