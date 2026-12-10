import { EventName } from '../../types/event';
import useActionAutoSuggestion from '../../use/useActionAutoSuggestion';
import { MinusCircleOutlined, PlusOutlined } from '@ant-design/icons';
import { Alert, Button, Flex, Form, Input, Mentions } from 'antd';
import parse from 'html-react-parser';
import { FC, ReactNode } from 'react';
import { useTranslation } from 'react-i18next';

export interface ActionFormYafeProps {
	isLoading: boolean;
	matchEvent?: EventName | string;
}

const PREFIX_TRIGGER = ['<'];

const ActionFormPayloadYafe: FC<ActionFormYafeProps> = ({ isLoading, matchEvent }): ReactNode => {
	const [t] = useTranslation('action_form_yafe');
	const { mentionOptions } = useActionAutoSuggestion({ matchEvent });
	// variables are not expanded in url, api key and flow, so only offer constants and secrets there
	const staticOptions = mentionOptions.filter((o) => !String(o.value).startsWith('VAR>'));

	return (
		<>
			<Alert showIcon type="info" style={{ marginBottom: '2vh' }} title={parse(t('global_help_banner'))} />
			<Form.Item
				name="url"
				label={t('url_label')}
				tooltip={t('url_help')}
				rules={[{ required: true, whitespace: true, message: t('url_required') }]}>
				<Mentions
					split={''}
					prefix={PREFIX_TRIGGER}
					options={staticOptions}
					placeholder={t('url_placeholder')}
					disabled={isLoading}
					variant="filled"
				/>
			</Form.Item>
			<Form.Item name="apiKey" label={t('api_key_label')} tooltip={t('api_key_help')}>
				<Mentions
					split={''}
					prefix={PREFIX_TRIGGER}
					options={staticOptions}
					placeholder={t('api_key_placeholder')}
					disabled={isLoading}
					variant="filled"
				/>
			</Form.Item>
			<Form.Item
				name="flow"
				label={t('flow_label')}
				tooltip={t('flow_help')}
				rules={[{ required: true, whitespace: true, message: t('flow_required') }]}>
				<Mentions
					split={''}
					prefix={PREFIX_TRIGGER}
					options={staticOptions}
					placeholder={t('flow_placeholder')}
					disabled={isLoading}
					variant="filled"
				/>
			</Form.Item>
			<Form.List name="inputs">
				{(fields, { add, remove }) => (
					<Form.Item label={t('inputs_label')} tooltip={t('inputs_help')}>
						{fields.map((field) => (
							<Flex key={field.key} gap="small" align="baseline">
								<Form.Item
									name={[field.name, 'key']}
									rules={[{ required: true, whitespace: true, message: t('input_key_required') }]}>
									<Input
										placeholder={t('input_key_placeholder')}
										disabled={isLoading}
										variant="filled"
									/>
								</Form.Item>
								<Form.Item name={[field.name, 'value']} style={{ flex: 1 }}>
									<Mentions
										split={''}
										prefix={PREFIX_TRIGGER}
										options={mentionOptions}
										placeholder={t('input_value_placeholder')}
										disabled={isLoading}
										variant="filled"
									/>
								</Form.Item>
								{!isLoading && <MinusCircleOutlined onClick={() => remove(field.name)} />}
							</Flex>
						))}
						<Button disabled={isLoading} type="link" onClick={() => add()} icon={<PlusOutlined />}>
							{t('inputs_new')}
						</Button>
					</Form.Item>
				)}
			</Form.List>
		</>
	);
};

export default ActionFormPayloadYafe;
