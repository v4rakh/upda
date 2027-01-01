import { useDeleteUpdatesByMutation } from '../../api/updatesApi';
import UpdateSearchIn from '../../constants/api/updateSearchIn';
import AppPaths from '../../constants/appPaths';
import { useNotification } from '../../use/useNotification';
import { getPageFullPath } from '../../utils/urlHelper';
import { DeleteOutlined } from '@ant-design/icons';
import { Button, Popconfirm, Tooltip } from 'antd';
import { FC, ReactNode, useCallback } from 'react';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router';

export interface DeleteUpdatesButtonProps {
	attribute: UpdateSearchIn.APPLICATION | UpdateSearchIn.PROVIDER | UpdateSearchIn.HOST;
	value: string;
}

// navigates from the handler: refetching the deleted update unmounts this button before an effect could run;
// the tooltip opens below, as above it covers the confirm's Delete button while the pointer rests on this button
const DeleteUpdatesButton: FC<DeleteUpdatesButtonProps> = ({ attribute, value }): ReactNode => {
	const [t] = useTranslation('updates_single');
	const { apiError } = useNotification();
	const navigate = useNavigate();
	const [deleteUpdatesBy, { isLoading }] = useDeleteUpdatesByMutation();

	const onConfirm = useCallback(async () => {
		try {
			await deleteUpdatesBy({ [attribute]: value }).unwrap();
			navigate(getPageFullPath(AppPaths.UPDATES));
		} catch (error) {
			apiError({
				i18n: {
					notFound: t('error_unable_delete_all'),
					unAuthorized: t('error_unauthorized_delete_all'),
					forbidden: t('error_forbidden_delete_all'),
					default: t('error_default_delete_all')
				},
				error
			});
		}
	}, [apiError, attribute, deleteUpdatesBy, navigate, t, value]);

	return (
		<Popconfirm
			title={t(`delete_${attribute}_title`, { value })}
			onConfirm={onConfirm}
			okText={t('delete')}
			cancelText={t('cancel')}
			okButtonProps={{ icon: <DeleteOutlined />, type: 'primary', danger: true }}>
			<Tooltip title={t(`help_delete_${attribute}`)} placement="bottom">
				<Button
					aria-label={t(`help_delete_${attribute}`)}
					icon={<DeleteOutlined />}
					type="text"
					size="small"
					loading={isLoading}
					danger
				/>
			</Tooltip>
		</Popconfirm>
	);
};

export default DeleteUpdatesButton;
