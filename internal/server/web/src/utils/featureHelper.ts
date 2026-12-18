import getConfiguration from '../getConfiguration';

export const footerEnabled = (): boolean => {
	return !!(getConfiguration().VITE_ENABLE_FOOTER && getConfiguration().VITE_ENABLE_FOOTER > 0);
};

export const mcpEnabled = (): boolean => {
	return !!(getConfiguration().VITE_MCP_ENABLED && getConfiguration().VITE_MCP_ENABLED > 0);
};
