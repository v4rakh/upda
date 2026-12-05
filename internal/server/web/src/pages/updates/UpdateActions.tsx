import { UpdateResponse } from '../../types';
import useUpdateActions from '../../use/useUpdateActions';
import { MoreOutlined } from '@ant-design/icons';
import { Button, Popover, Space } from 'antd';
import { FC, ReactNode } from 'react';
import { useTranslation } from 'react-i18next';

export interface UpdateActionsProps {
	entity: UpdateResponse;
	collapsed?: boolean;
}

const UpdateActions: FC<UpdateActionsProps> = ({ entity, collapsed = false }): ReactNode => {
	const [t] = useTranslation('update');
	const { buttons, busy } = useUpdateActions(entity);

	const actions = <Space size={0}>{buttons}</Space>;

	if (!collapsed) {
		return actions;
	}

	// the same buttons, only behind one trigger, so the delete confirmation and the tooltips keep working
	return (
		<Popover content={actions} trigger="click" placement="bottomRight" arrow={false}>
			<Button aria-label={t('help_more_actions')} icon={<MoreOutlined />} type="text" loading={busy} />
		</Popover>
	);
};

export default UpdateActions;
