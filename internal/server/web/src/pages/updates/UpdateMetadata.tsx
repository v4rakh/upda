import { UpdateMetadataResponse } from '../../types';
import { Typography } from 'antd';
import parse from 'html-react-parser';
import linkifyHtml from 'linkify-html';
import { FC, ReactNode } from 'react';

export interface UpdateMetadataProps {
	metadata: UpdateMetadataResponse;
}

const { Paragraph } = Typography;

const UpdateMetadata: FC<UpdateMetadataProps> = ({ metadata }): ReactNode => {
	return (
		<Paragraph>
			<pre>
				{parse(
					// metadata arrives through webhooks and linkifyHtml keeps tags, so markup is escaped first
					linkifyHtml(
						JSON.stringify(metadata, null, 2)
							.replace(/&/g, '&amp;')
							.replace(/</g, '&lt;')
							.replace(/>/g, '&gt;'),
						{
							target: '_blank',
							defaultProtocol: 'https',
							rel: 'noopener',
							attributes: {
								referrerpolicy: 'no-referrer'
							}
						}
					)
				)}
			</pre>
		</Paragraph>
	);
};

export default UpdateMetadata;
