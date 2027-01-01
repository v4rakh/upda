import UpdateFilterLink from './UpdateFilterLink';
import UpdateStateTag from './UpdateStateTag';
import { useGetUpdateStateDefinitionsQuery } from '../../api/updateStateDefinitionsApi';
import UpdateSearchIn from '../../constants/api/updateSearchIn';
import AppPaths from '../../constants/appPaths';
import DateTimeStyle from '../../constants/dateTimeStyle';
import { useLocaleProviderContext } from '../../providers/LocaleContextProvider';
import { UpdateResponse } from '../../types';
import useUpdateActions from '../../use/useUpdateActions';
import { formatDateTimeWithTimeZone } from '../../utils/datetimeHelper';
import { getUpdateStateColorFromDefinitions } from '../../utils/updateHelper';
import { getPageFullPath } from '../../utils/urlHelper';
import { FieldTimeOutlined } from '@ant-design/icons';
import { Badge, Button, Card, Descriptions, DescriptionsProps, Space, Tooltip, Typography } from 'antd';
import { FC, ReactNode, useCallback, useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router';

const { Text } = Typography;

export interface UpdateProps {
	entity: UpdateResponse;
}

const Update: FC<UpdateProps> = ({ entity }): ReactNode => {
	const [t] = useTranslation('update');
	const { locale } = useLocaleProviderContext();
	const navigate = useNavigate();

	const { data: statesData } = useGetUpdateStateDefinitionsQuery();
	const { buttons, busy } = useUpdateActions(entity);

	const redirectToDetails = useCallback(() => {
		navigate(getPageFullPath(`${AppPaths.UPDATES}/${entity.id}`));
	}, [entity.id, navigate]);

	const stateDefinitions = statesData?.data?.content;
	const color = getUpdateStateColorFromDefinitions(entity.state, stateDefinitions);
	const currentStateDef = stateDefinitions?.find((s) => s.name === entity.state);
	const isInitialState = currentStateDef?.isInitial ?? false;

	const updateDescriptions = useMemo(() => {
		const descriptions: DescriptionsProps['items'] = [
			{
				key: 'version',
				label: (
					<Text type="secondary" ellipsis>
						{t('version')}
					</Text>
				),
				children: <Text>{entity.version}</Text>
			},
			{
				key: 'provider',
				label: (
					<Text type="secondary" ellipsis>
						{t('provider')}
					</Text>
				),
				children: <UpdateFilterLink label={entity.provider} searchIn={UpdateSearchIn.PROVIDER} />
			},
			{
				key: 'host',
				label: (
					<Text type="secondary" ellipsis>
						{t('host')}
					</Text>
				),
				children: <UpdateFilterLink label={entity.host} searchIn={UpdateSearchIn.HOST} />
			},
			{
				key: 'state',
				label: (
					<Text type="secondary" ellipsis>
						{t('state')}
					</Text>
				),
				children: <UpdateStateTag state={entity.state} />
			},
			{
				key: 'created',
				label: (
					<Text type="secondary" ellipsis>
						{t('created')}
					</Text>
				),
				children: (
					<Text>
						{formatDateTimeWithTimeZone(entity.createdAt, DateTimeStyle.SHORT, DateTimeStyle.SHORT, locale)}
					</Text>
				)
			},
			{
				key: 'updated',
				label: (
					<Text type="secondary" ellipsis>
						{t('updated')}
					</Text>
				),
				children: (
					<Text>
						{formatDateTimeWithTimeZone(entity.updatedAt, DateTimeStyle.SHORT, DateTimeStyle.SHORT, locale)}
					</Text>
				)
			},
			{
				key: 'reported',
				label: (
					<Text type="secondary" ellipsis>
						{t('reported')}
					</Text>
				),
				children: (
					<Text>
						{formatDateTimeWithTimeZone(
							entity.reportedAt,
							DateTimeStyle.SHORT,
							DateTimeStyle.SHORT,
							locale
						)}
					</Text>
				)
			}
		];

		return (
			<Descriptions
				items={descriptions}
				colon={false}
				layout="vertical"
				size="small"
				column={{ xs: 2, sm: 3, md: 3, lg: 4, xl: 4, xxl: 4 }}
			/>
		);
	}, [
		entity.createdAt,
		entity.host,
		entity.provider,
		entity.reportedAt,
		entity.state,
		entity.updatedAt,
		entity.version,
		locale,
		t
	]);

	return (
		<>
			<Card
				size="small"
				style={{ borderColor: color }}
				styles={{ header: { backgroundColor: color, borderColor: color } }}
				loading={busy}
				key={entity.id}
				title={
					<Space>
						{isInitialState && (
							<Tooltip title={t('recently_ingested')}>
								<Badge dot />
							</Tooltip>
						)}
						<Button type="link" onClick={redirectToDetails}>
							<Text ellipsis={{ tooltip: entity.application }}>{entity.application}</Text>
						</Button>
					</Space>
				}
				extra={
					<>
						{entity.createdAt == entity.updatedAt && (
							<Tooltip
								placement="bottom"
								title={t('created_at', {
									created: formatDateTimeWithTimeZone(
										entity.createdAt,
										DateTimeStyle.LONG,
										DateTimeStyle.LONG,
										locale
									)
								})}>
								<FieldTimeOutlined />
							</Tooltip>
						)}
						{entity.createdAt !== entity.updatedAt && (
							<Tooltip
								placement="bottom"
								title={t('created_at_diff', {
									created: formatDateTimeWithTimeZone(
										entity.createdAt,
										DateTimeStyle.LONG,
										DateTimeStyle.LONG,
										locale
									),
									updated: formatDateTimeWithTimeZone(
										entity.updatedAt,
										DateTimeStyle.LONG,
										DateTimeStyle.LONG,
										locale
									)
								})}>
								<FieldTimeOutlined />
							</Tooltip>
						)}
					</>
				}
				actions={buttons}>
				{updateDescriptions}
			</Card>
		</>
	);
};

export default Update;
