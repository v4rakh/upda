import { useModifyMatchTextActionMutation } from '../../api/actionsApi';
import { ActionTextMatcher } from '../../types';
import { useNotification } from '../../use/useNotification';
import InlineInputValueEditor from '../common/InlineInputValueEditor';
import { FC, ReactNode, useCallback, useEffect } from 'react';
import { useTranslation } from 'react-i18next';

export interface UpdateMatchTextActionProps {
	id: string;
	matcher: ActionTextMatcher;
	value?: string;
}

const UpdateMatchTextAction: FC<UpdateMatchTextActionProps> = ({ id, matcher, value }): ReactNode => {
	const [t] = useTranslation(`action_update_match_${matcher.slice('match'.length).toLowerCase()}`);
	const { apiError } = useNotification();

	const [modify, { isLoading, isError, isSuccess, error }] = useModifyMatchTextActionMutation();

	useEffect(() => {
		if (isError) {
			apiError({
				i18n: {
					notFound: t('error_unable_update_value'),
					unAuthorized: t('error_unauthorized_update_value'),
					forbidden: t('error_forbidden_update_value'),
					default: t('error_default_update_value')
				},
				error: error
			});
		}
	}, [isError, error, t, apiError]);

	const onSubmit = useCallback(
		(submitted?: string) => modify({ id: id, matcher: matcher, value: submitted || undefined }),
		[id, matcher, modify]
	);

	return (
		<InlineInputValueEditor
			initialValue={value}
			placeholder={t('all')}
			isLoading={isLoading}
			isSuccess={isSuccess}
			isError={isError}
			onSubmit={onSubmit}
		/>
	);
};

export default UpdateMatchTextAction;
