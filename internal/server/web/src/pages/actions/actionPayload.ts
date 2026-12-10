import { ActionPayload, ActionType } from '../../types';

export interface ActionInputEntry {
	key: string;
	value: string;
}

// yafe inputs are a list in the form because antd's Form.List cannot edit an object
export interface ActionPayloadFormValues {
	urls?: string[];
	body?: string;
	url?: string;
	apiKey?: string;
	flow?: string;
	inputs?: ActionInputEntry[];
}

export const toActionPayload = (type: ActionType, values: ActionPayloadFormValues): ActionPayload =>
	ActionType.YAFE === type
		? {
				url: values.url ?? '',
				apiKey: values.apiKey || undefined,
				flow: values.flow ?? '',
				inputs: Object.fromEntries((values.inputs ?? []).map((e) => [e.key, e.value ?? '']))
			}
		: { urls: values.urls ?? [], body: values.body ?? '' };

export const toActionFormValues = (payload?: ActionPayload): ActionPayloadFormValues | undefined =>
	payload && 'flow' in payload
		? { ...payload, inputs: Object.entries(payload.inputs ?? {}).map(([key, value]) => ({ key, value })) }
		: payload;
