import { useNotification } from './useNotification';
import { useDeleteUpdateMutation, useModifyUpdateStateMutation } from '../api/updatesApi';
import { useGetUpdateStateDefinitionsQuery } from '../api/updateStateDefinitionsApi';
import { useGetUpdateStateTransitionsQuery } from '../api/updateStateTransitionsApi';
import { useHasRole } from '../auth/useHasRole';
import AppPaths from '../constants/appPaths';
import { Role, UpdateResponse, UpdateStateDefinition } from '../types';
import { renderIcon } from '../utils/iconHelper';
import { getPageFullPath } from '../utils/urlHelper';
import { DeleteOutlined, InfoCircleOutlined, SwapOutlined } from '@ant-design/icons';
import { Button, Popconfirm, Tooltip } from 'antd';
import { ReactNode, useCallback, useEffect, useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router';

export interface UseUpdateActions {
	buttons: ReactNode[];
	busy: boolean;
}

const useUpdateActions = (entity: UpdateResponse): UseUpdateActions => {
	const [t] = useTranslation('update');
	const { apiError } = useNotification();
	const navigate = useNavigate();
	const isOperator = useHasRole()(Role.OPERATOR);

	const { data: statesData } = useGetUpdateStateDefinitionsQuery();
	const { data: transitionsData } = useGetUpdateStateTransitionsQuery();

	const [deleteUpdate, { isLoading: isDeleteLoading, isError: isErrorDelete, error: deleteError }] =
		useDeleteUpdateMutation();
	const [modifyUpdateState, { isLoading: isModifyLoading, isError: isErrorModify, error: modifyError }] =
		useModifyUpdateStateMutation();

	const redirectToDetails = useCallback(() => {
		navigate(getPageFullPath(`${AppPaths.UPDATES}/${entity.id}`));
	}, [entity.id, navigate]);

	useEffect(() => {
		if (isErrorDelete) {
			apiError({
				i18n: {
					notFound: t('error_unable_delete'),
					unAuthorized: t('error_unauthorized_delete'),
					forbidden: t('error_forbidden_delete'),
					default: t('error_default_delete')
				},
				error: deleteError
			});
		}
	}, [isErrorDelete, deleteError, t, apiError]);

	useEffect(() => {
		if (isErrorModify) {
			apiError({
				i18n: {
					notFound: t('error_unable_modify_state'),
					unAuthorized: t('error_unauthorized_modify_state'),
					forbidden: t('error_forbidden_modify_state'),
					default: t('error_default_modify_state')
				},
				error: modifyError
			});
		}
	}, [apiError, isErrorModify, modifyError, t]);

	const allowedTransitions = useMemo(() => {
		if (!transitionsData?.data?.content || !statesData?.data?.content) {
			return [];
		}

		const currentStateDef = statesData.data.content.find((s) => s.name === entity.state);
		if (!currentStateDef) {
			return [];
		}

		const transitions = transitionsData.data.content.filter((t) => t.fromState.id === currentStateDef.id);

		// a state with no outgoing transition configured allows every other state
		if (transitions.length === 0) {
			return statesData.data.content.filter((s) => s.name !== entity.state);
		}

		return transitions.map((t) => t.toState);
	}, [transitionsData, statesData, entity.state]);

	const buttons = useMemo(() => {
		const transitionButtons = allowedTransitions.map((targetState: UpdateStateDefinition) => (
			<Tooltip
				placement="bottom"
				title={t('transition_to', { state: targetState.label, description: targetState.description })}
				key={targetState.id}>
				<Button
					disabled={isModifyLoading || isDeleteLoading}
					loading={isModifyLoading}
					icon={
						renderIcon(targetState.icon, { color: targetState.color }) || (
							<SwapOutlined style={{ color: targetState.color }} />
						)
					}
					type="text"
					onClick={() => modifyUpdateState({ id: entity.id, body: { state: targetState.name } })}
				/>
			</Tooltip>
		));

		const delAction = (
			<Popconfirm
				key="del"
				title={t('delete_title')}
				onConfirm={() => deleteUpdate({ id: entity.id })}
				okText={t('delete')}
				placement="bottom"
				cancelText={t('cancel')}
				okButtonProps={{ icon: <DeleteOutlined />, type: 'primary', danger: true }}>
				<Tooltip title={t('help_delete')} placement="bottom">
					<Button
						icon={<DeleteOutlined style={{ color: 'red' }} />}
						type="text"
						loading={isDeleteLoading}
						danger
					/>
				</Tooltip>
			</Popconfirm>
		);

		const detailsAction = (
			<Tooltip key="details" placement="bottom" title={t('help_details')}>
				<Button
					icon={<InfoCircleOutlined style={{ color: 'blue' }} />}
					type="text"
					onClick={redirectToDetails}
				/>
			</Tooltip>
		);

		return isOperator ? [...transitionButtons, delAction, detailsAction] : [detailsAction];
	}, [
		allowedTransitions,
		deleteUpdate,
		entity.id,
		isOperator,
		isDeleteLoading,
		isModifyLoading,
		modifyUpdateState,
		redirectToDetails,
		t
	]);

	return { buttons, busy: isDeleteLoading || isModifyLoading };
};

export default useUpdateActions;
