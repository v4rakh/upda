import { useCreateApiKeyMutation } from '../../api/apiKeysApi';
import { useHasRole } from '../../auth/useHasRole';
import ApiVersion from '../../constants/apiVersion';
import getConfiguration from '../../getConfiguration';
import { Role } from '../../types';
import { useNotification } from '../../use/useNotification';
import { PlusOutlined } from '@ant-design/icons';
import { Alert, Button, Collapse, Divider, Form, Input, Modal, Select, Typography } from 'antd';
import moment from 'moment-timezone';
import { FC, useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';

const { Paragraph, Text } = Typography;

const COLLAPSE_KEY = 'create';
const DATE_FORMAT = 'YYYY-MM-DD';

interface FormValues {
	label: string;
	role: Role;
	expiresAt?: string;
}

const CreateApiKey: FC = () => {
	const [t] = useTranslation('api_key_create');
	const { apiError } = useNotification();
	const hasRole = useHasRole();
	const [form] = Form.useForm<FormValues>();
	const [save, { data, isSuccess, isError, reset, error, isLoading }] = useCreateApiKeyMutation();
	const [collapseActiveKeys, setCollapseActiveKeys] = useState<string[] | string>([]);
	const [key, setKey] = useState<string>();

	const onSubmit = useCallback(() => {
		form.validateFields().then(({ label, role, expiresAt }) => {
			save({
				label,
				role,
				expiresAt: expiresAt ? moment(expiresAt, DATE_FORMAT).endOf('day').toISOString() : null
			});
		});
	}, [form, save]);

	useEffect(() => {
		if (isSuccess) {
			setKey(data?.data.key);
			reset();
			form.resetFields();
			setCollapseActiveKeys([]);
		}
	}, [isSuccess, data, reset, form]);

	useEffect(() => {
		if (isError) {
			apiError({
				i18n: {
					notFound: t('error_unable'),
					unAuthorized: t('error_unauthorized'),
					forbidden: t('error_forbidden'),
					badRequest: t('error_bad_request'),
					default: t('error_default')
				},
				error
			});
		}
	}, [error, isError, t, apiError]);

	const usage = `claude mcp add --transport http upda ${getConfiguration().VITE_API_URL}${ApiVersion.V1}/mcp --header "Authorization: Bearer ${key}"`;

	return (
		<>
			<Collapse
				onChange={(keys) => {
					setCollapseActiveKeys(keys);
				}}
				expandIconPlacement="end"
				bordered={false}
				ghost
				size="small"
				activeKey={collapseActiveKeys}
				items={[
					{
						key: COLLAPSE_KEY,
						showArrow: false,
						label: (
							<Button type="link" icon={<PlusOutlined />}>
								{t('create')}
							</Button>
						),
						children: (
							<>
								<Form
									layout="inline"
									form={form}
									initialValues={{
										role: Role.VIEWER,
										expiresAt: moment().add(90, 'days').format(DATE_FORMAT)
									}}>
									<Form.Item
										label={t('label')}
										tooltip={t('label_help')}
										name="label"
										rules={[
											{ required: true, message: t('label_required') },
											{ min: 1, max: 255, message: t('label_size') }
										]}>
										<Input variant="filled" allowClear placeholder={t('label_placeholder')} />
									</Form.Item>
									<Form.Item label={t('role')} tooltip={t('role_help')} name="role" required={true}>
										<Select
											variant="filled"
											style={{ width: 120 }}
											options={Object.values(Role)
												.filter(hasRole)
												.map((role) => ({ value: role, label: t(`role_${role}`) }))}
										/>
									</Form.Item>
									<Form.Item label={t('expires_at')} tooltip={t('expires_at_help')} name="expiresAt">
										<Input
											type="date"
											variant="filled"
											allowClear
											min={moment().format(DATE_FORMAT)}
										/>
									</Form.Item>
									<Form.Item>
										<Button
											type="primary"
											onClick={() => onSubmit()}
											loading={isLoading}
											disabled={isLoading}>
											{t('submit')}
										</Button>
									</Form.Item>
								</Form>
								<Divider />
							</>
						)
					}
				]}
			/>
			<Modal
				open={!!key}
				title={t('created_title')}
				onCancel={() => setKey(undefined)}
				footer={<Button onClick={() => setKey(undefined)}>{t('close')}</Button>}>
				<Alert type="warning" showIcon title={t('created_message')} />
				<Paragraph copyable={{ text: key }} style={{ marginTop: 16 }}>
					<Text code>{key}</Text>
				</Paragraph>
				<Paragraph>{t('usage')}</Paragraph>
				<Paragraph copyable={{ text: usage }}>
					<Text code>{usage}</Text>
				</Paragraph>
			</Modal>
		</>
	);
};

export default CreateApiKey;
