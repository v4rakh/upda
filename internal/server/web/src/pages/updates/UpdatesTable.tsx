import UpdateActions from './UpdateActions';
import UpdateFilterLink from './UpdateFilterLink';
import UpdateStateTag from './UpdateStateTag';
import { useGetUpdateStateDefinitionsQuery } from '../../api/updateStateDefinitionsApi';
import UpdateFilterQueryParamNames from '../../constants/api/updateFilterQueryParamNames';
import UpdateOrder from '../../constants/api/updateOrder';
import UpdateOrderBy from '../../constants/api/updateOrderBy';
import UpdateSearchIn from '../../constants/api/updateSearchIn';
import AppPaths from '../../constants/appPaths';
import DateTimeStyle from '../../constants/dateTimeStyle';
import { TABLE_PAGE_DEFAULT_OPTIONS } from '../../constants/pagination';
import { useLocaleProviderContext } from '../../providers/LocaleContextProvider';
import { UpdateResponse, UpdateStateValue } from '../../types';
import { useLargestScreenSize } from '../../use/useLargestScreenSize';
import { convertToLowerCaseUnderscore } from '../../utils/apiHelper';
import { formatDateTimeWithTimeZone } from '../../utils/datetimeHelper';
import { getPageFullPath } from '../../utils/urlHelper';
import { Badge, Space, Table, TablePaginationConfig, Tooltip, Typography } from 'antd';
import { ColumnsType } from 'antd/es/table';
import { FilterValue, SorterResult, SortOrder } from 'antd/es/table/interface';
import { FC, ReactNode, useCallback, useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { useNavigate, useSearchParams } from 'react-router';

const { Link } = Typography;

export interface UpdatesTableProps {
	content: UpdateResponse[];
	page: number;
	pageSize: number;
	total: number;
	loading: boolean;
}

const UpdatesTable: FC<UpdatesTableProps> = ({ content, page, pageSize, total, loading }): ReactNode => {
	const [t] = useTranslation('updates');
	const [tUpdate] = useTranslation('update');
	const { locale } = useLocaleProviderContext();
	const { largest } = useLargestScreenSize();
	const navigate = useNavigate();

	const [queryParams, setSearchQueryParams] = useSearchParams();

	const { data: statesData } = useGetUpdateStateDefinitionsQuery();
	const stateDefinitions = statesData?.data?.content;

	// The filter panel shows the same two values and falls back to the order the API applies when neither is set,
	// so the header arrows have to fall back to it as well or the two controls would disagree.
	const activeOrderBy = queryParams.get(UpdateFilterQueryParamNames.ORDER_BY) ?? UpdateOrderBy.UPDATED_AT;
	const activeOrder = queryParams.get(UpdateFilterQueryParamNames.ORDER) ?? UpdateOrder.DESC;

	const sortOrderOf = useCallback(
		(field: string): SortOrder => {
			if (activeOrderBy !== convertToLowerCaseUnderscore(field)) {
				return null;
			}
			return activeOrder === UpdateOrder.ASC ? 'ascend' : 'descend';
		},
		[activeOrder, activeOrderBy]
	);

	const onTableChange = useCallback(
		(
			pagination: TablePaginationConfig,
			filters: Record<string, FilterValue | null>,
			sort: SorterResult<UpdateResponse> | SorterResult<UpdateResponse>[]
		) => {
			queryParams.delete(UpdateFilterQueryParamNames.PAGE);
			if (pagination.pageSize !== pageSize) {
				queryParams.set(UpdateFilterQueryParamNames.PAGE, '1');
			} else {
				queryParams.append(UpdateFilterQueryParamNames.PAGE, `${pagination.current}`);
			}

			queryParams.delete(UpdateFilterQueryParamNames.PAGE_SIZE);
			queryParams.append(UpdateFilterQueryParamNames.PAGE_SIZE, `${pagination.pageSize}`);

			queryParams.delete(UpdateFilterQueryParamNames.ORDER);
			queryParams.delete(UpdateFilterQueryParamNames.ORDER_BY);

			const sorted = sort as SorterResult<UpdateResponse>;
			if (sorted?.field && sorted?.order) {
				queryParams.append(
					UpdateFilterQueryParamNames.ORDER_BY,
					convertToLowerCaseUnderscore(sorted.field as string)
				);
				queryParams.append(
					UpdateFilterQueryParamNames.ORDER,
					sorted.order === 'descend' ? UpdateOrder.DESC : UpdateOrder.ASC
				);
			}

			setSearchQueryParams(queryParams);
		},
		[pageSize, queryParams, setSearchQueryParams]
	);

	const columns: ColumnsType<UpdateResponse> = useMemo(() => {
		return [
			{
				title: t('col_application'),
				dataIndex: 'application',
				key: 'application',
				ellipsis: true,
				sorter: true,
				sortOrder: sortOrderOf('application'),
				render: (value: string, entity: UpdateResponse) => {
					const isInitialState = stateDefinitions?.find((s) => s.name === entity.state)?.isInitial ?? false;

					return (
						<Space size={4}>
							{isInitialState && (
								<Tooltip title={tUpdate('recently_ingested')}>
									<Badge dot />
								</Tooltip>
							)}
							<Link onClick={() => navigate(getPageFullPath(`${AppPaths.UPDATES}/${entity.id}`))}>
								{value}
							</Link>
						</Space>
					);
				}
			},
			{
				title: t('col_state'),
				dataIndex: 'state',
				key: 'state',
				render: (value: UpdateStateValue) => <UpdateStateTag state={value} />
			},
			{
				title: t('col_version'),
				dataIndex: 'version',
				key: 'version',
				ellipsis: true,
				responsive: ['sm', 'md', 'lg', 'xl', 'xxl']
			},
			{
				title: t('col_provider'),
				dataIndex: 'provider',
				key: 'provider',
				ellipsis: true,
				responsive: ['md', 'lg', 'xl', 'xxl'],
				sorter: true,
				sortOrder: sortOrderOf('provider'),
				render: (value: string) => <UpdateFilterLink label={value} searchIn={UpdateSearchIn.PROVIDER} />
			},
			{
				title: t('col_host'),
				dataIndex: 'host',
				key: 'host',
				ellipsis: true,
				responsive: ['md', 'lg', 'xl', 'xxl'],
				sorter: true,
				sortOrder: sortOrderOf('host'),
				render: (value: string) => <UpdateFilterLink label={value} searchIn={UpdateSearchIn.HOST} />
			},
			{
				title: t('col_created_at'),
				dataIndex: 'createdAt',
				key: 'createdAt',
				ellipsis: true,
				responsive: ['lg', 'xl', 'xxl'],
				sorter: true,
				sortOrder: sortOrderOf('createdAt'),
				render: (value) => formatDateTimeWithTimeZone(value, DateTimeStyle.LONG, DateTimeStyle.MEDIUM, locale)
			},
			{
				title: t('col_updated_at'),
				dataIndex: 'updatedAt',
				key: 'updatedAt',
				ellipsis: true,
				responsive: ['lg', 'xl', 'xxl'],
				sorter: true,
				sortOrder: sortOrderOf('updatedAt'),
				render: (value) => formatDateTimeWithTimeZone(value, DateTimeStyle.LONG, DateTimeStyle.MEDIUM, locale)
			},
			{
				title: t('col_actions'),
				key: 'actions',
				align: 'right',
				render: (_, entity: UpdateResponse) => <UpdateActions entity={entity} collapsed={largest === 'xs'} />
			}
		];
	}, [largest, locale, navigate, sortOrderOf, stateDefinitions, t, tUpdate]);

	return (
		<Table
			onChange={onTableChange}
			pagination={{
				pageSizeOptions: TABLE_PAGE_DEFAULT_OPTIONS,
				placement: ['bottomCenter'],
				showSizeChanger: true,
				pageSize,
				total,
				current: page
			}}
			rowKey="id"
			columns={columns}
			loading={loading}
			dataSource={content}
		/>
	);
};

export default UpdatesTable;
