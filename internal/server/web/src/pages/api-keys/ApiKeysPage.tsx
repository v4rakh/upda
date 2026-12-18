import CreateApiKey from './CreateApiKey';
import DeleteApiKey from './DeleteApiKey';
import { useGetApiKeysQuery } from '../../api/apiKeysApi';
import DateTimeStyle from '../../constants/dateTimeStyle';
import { useLocaleProviderContext } from '../../providers/LocaleContextProvider';
import { ApiKeyResponse } from '../../types';
import { formatDateTimeWithTimeZone } from '../../utils/datetimeHelper';
import { sortAlphaIgnoringCase } from '../../utils/sortHelper';
import AppBreadcrumb from '../common/AppBreadcrumb';
import { QuestionCircleOutlined, ReloadOutlined } from '@ant-design/icons';
import { PageHeader } from '@ant-design/pro-layout';
import { Button, Col, Result, Row, Skeleton, Space, Table, Tag, Tooltip, Typography } from 'antd';
import { ColumnsType } from 'antd/es/table';
import parse from 'html-react-parser';
import { FC, useCallback, useMemo } from 'react';
import { useTranslation } from 'react-i18next';

const ApiKeysPage: FC = () => {
	const [t] = useTranslation('api_keys');
	const { locale } = useLocaleProviderContext();

	const { isLoading, isError, refetch, isFetching, isSuccess, data } = useGetApiKeysQuery();

	const invokeReload = useCallback(() => {
		refetch();
	}, [refetch]);

	const columns: ColumnsType<ApiKeyResponse> = useMemo(() => {
		const formatDate = (value: string) =>
			formatDateTimeWithTimeZone(value, DateTimeStyle.LONG, DateTimeStyle.MEDIUM, locale);
		return [
			{
				title: t('col_label'),
				dataIndex: 'label',
				key: 'label',
				ellipsis: true,
				sorter: (a, b) => sortAlphaIgnoringCase(a.label, b.label)
			},
			{
				title: t('col_role'),
				dataIndex: 'role',
				key: 'role',
				render: (role: string) => <Tag>{t(`role_${role}`)}</Tag>
			},
			{
				title: t('col_owner'),
				dataIndex: 'owner',
				key: 'owner',
				ellipsis: true,
				sorter: (a, b) => sortAlphaIgnoringCase(a.owner, b.owner)
			},
			{
				title: t('col_expires_at'),
				dataIndex: 'expiresAt',
				key: 'expiresAt',
				ellipsis: true,
				render: (value?: string) => {
					if (!value) {
						return t('never');
					}
					return (
						<Space>
							{formatDate(value)}
							{new Date(value) <= new Date() && <Tag color="error">{t('expired')}</Tag>}
						</Space>
					);
				}
			},
			{
				title: t('col_created_at'),
				dataIndex: 'createdAt',
				key: 'createdAt',
				ellipsis: true,
				responsive: ['sm', 'md', 'lg', 'xl', 'xxl'],
				sorter: (a, b) => sortAlphaIgnoringCase(a.createdAt, b.createdAt),
				render: formatDate
			},
			{
				title: t('actions'),
				dataIndex: 'id',
				key: 'actions',
				ellipsis: false,
				render: (id: string) => {
					return <DeleteApiKey id={id} />;
				}
			}
		];
	}, [locale, t]);

	return (
		<>
			<AppBreadcrumb items={[{ label: t('title'), active: true, path: '' }]} />
			<PageHeader
				className="pl-0"
				title={
					<Typography.Title level={4} ellipsis>
						{t('title')}
						<Tooltip placement="bottom" title={parse(t('help'))}>
							<Button icon={<QuestionCircleOutlined />} type="link" />
						</Tooltip>
					</Typography.Title>
				}
				extra={
					<Tooltip title={t('reload_tooltip')} placement="bottom">
						<Button
							icon={<ReloadOutlined />}
							type="link"
							onClick={invokeReload}
							loading={isFetching}
							disabled={isFetching || isLoading}
						/>
					</Tooltip>
				}
			/>
			<CreateApiKey />
			{isLoading && <Skeleton loading={isLoading} active={isLoading} />}
			{isError && <Result status="error" title={t('error_default_loading')} />}
			{isSuccess && data.data.content.length === 0 && <Result status={404} title={t('no_api_keys')} />}
			{isSuccess && data.data.content.length > 0 && (
				<Row justify="center" align="middle">
					<Col xs={24} lg={24}>
						<Table
							rowKey="id"
							columns={columns}
							loading={isLoading}
							dataSource={data.data.content}
							pagination={false}
						/>
					</Col>
				</Row>
			)}
		</>
	);
};

export default ApiKeysPage;
