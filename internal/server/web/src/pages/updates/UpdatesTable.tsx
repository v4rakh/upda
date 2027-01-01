import UpdateActions from './UpdateActions';
import UpdateFilterLink from './UpdateFilterLink';
import UpdateStateTag from './UpdateStateTag';
import { useGetUpdateStateDefinitionsQuery } from '../../api/updateStateDefinitionsApi';
import UpdateSearchIn from '../../constants/api/updateSearchIn';
import AppPaths from '../../constants/appPaths';
import DateTimeStyle from '../../constants/dateTimeStyle';
import { TABLE_PAGE_DEFAULT_OPTIONS } from '../../constants/pagination';
import { useLocaleProviderContext } from '../../providers/LocaleContextProvider';
import { UpdateResponse, UpdateStateValue } from '../../types';
import { useLargestScreenSize } from '../../use/useLargestScreenSize';
import { formatDateTimeWithTimeZone } from '../../utils/datetimeHelper';
import {
	applyUpdatePaginationToQueryParams,
	applyUpdateSortToQueryParams,
	getUpdateSortOrder
} from '../../utils/updateHelper';
import { getPageFullPath } from '../../utils/urlHelper';
import { Badge, Space, Table, TablePaginationConfig, Tooltip, Typography } from 'antd';
import { ColumnsType } from 'antd/es/table';
import { FilterValue, SorterResult } from 'antd/es/table/interface';
import { FC, ReactNode, useCallback, useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { useNavigate, useSearchParams } from 'react-router';

const { Link } = Typography;

export interface UpdatesTableProps {
	content: UpdateResponse[];
	page: number;
	pageSize: number;
	total: number;
}

const UpdatesTable: FC<UpdatesTableProps> = ({ content, page, pageSize, total }): ReactNode => {
	const [t] = useTranslation('updates');
	const [tUpdate] = useTranslation('update');
	const { locale } = useLocaleProviderContext();
	const { largest } = useLargestScreenSize();
	const navigate = useNavigate();

	const [queryParams, setSearchQueryParams] = useSearchParams();

	const { data: statesData } = useGetUpdateStateDefinitionsQuery();
	const stateDefinitions = statesData?.data?.content;

	const sortOrderOf = useCallback((field: string) => getUpdateSortOrder(queryParams, field), [queryParams]);

	const onTableChange = useCallback(
		(
			pagination: TablePaginationConfig,
			filters: Record<string, FilterValue | null>,
			sort: SorterResult<UpdateResponse> | SorterResult<UpdateResponse>[]
		) => {
			const sorted = sort as SorterResult<UpdateResponse>;
			const paged = applyUpdatePaginationToQueryParams(
				queryParams,
				pagination.current ?? page,
				pagination.pageSize ?? pageSize,
				pageSize
			);

			setSearchQueryParams(applyUpdateSortToQueryParams(paged, sorted?.field as string, sorted?.order));
		},
		[page, pageSize, queryParams, setSearchQueryParams]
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
				title: t('col_reported_at'),
				dataIndex: 'reportedAt',
				key: 'reportedAt',
				ellipsis: true,
				responsive: ['lg', 'xl', 'xxl'],
				sorter: true,
				sortOrder: sortOrderOf('reportedAt'),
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
			// antd's step after descending is "no sort", which getUpdateSortOrder turns back into descending,
			// so without this ascending is unreachable on the default column
			sortDirections={['descend', 'ascend']}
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
			dataSource={content}
		/>
	);
};

export default UpdatesTable;
