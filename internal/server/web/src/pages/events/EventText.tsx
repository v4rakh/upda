import { useGetUpdateByIdQuery } from '../../api/updatesApi';
import AppPaths from '../../constants/appPaths';
import { EventName } from '../../types/event';
import { getPageFullPath } from '../../utils/urlHelper';
import { Typography } from 'antd';
import parse, { DOMNode, Element, domToReact } from 'html-react-parser';
import { FC, ReactNode, useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { Link } from 'react-router';

const { Text } = Typography;

export interface EventTextProps {
	name: EventName;
	payload: Record<string, string>;
}

const EventText: FC<EventTextProps> = ({ name, payload }): ReactNode => {
	const [t] = useTranslation('event_text');

	const updateId = name === EventName.COMMENT_CREATED ? payload.updateId : payload.id;
	// the update may be deleted since, and a link to it would only lead to a 404 page
	const { isSuccess: updateExists } = useGetUpdateByIdQuery(
		{ id: updateId },
		{ skip: !updateId || name === EventName.UPDATE_DELETED }
	);

	// Provide fallbacks for label fields (backwards compatibility with old events)
	const enrichedPayload = useMemo(
		() => ({
			...payload,
			stateLabel: payload.stateLabel || payload.state,
			statePriorLabel: payload.statePriorLabel || payload.statePrior
		}),
		[payload]
	);

	// payload values arrive through webhooks, so they are escaped before the translation is parsed as HTML
	const html = t(`${name.toLowerCase()}`, { ...enrichedPayload, interpolation: { escapeValue: true } });

	return (
		<Text>
			{parse(html, {
				replace: (node) => {
					if (!(node instanceof Element) || node.name !== 'a') {
						return undefined;
					}
					const children = domToReact(node.children as DOMNode[]);
					if (!updateExists) {
						return <>{children}</>;
					}
					return <Link to={getPageFullPath(`${AppPaths.UPDATES}/${updateId}`)}>{children}</Link>;
				}
			})}
		</Text>
	);
};

export default EventText;
