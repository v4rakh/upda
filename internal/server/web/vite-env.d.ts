/// <reference types="vite/client" />

interface ImportMetaEnv {
	readonly VITE_API_URL: string;
	readonly VITE_TITLE: string;
	readonly VITE_ENABLE_FOOTER: number;
	readonly VITE_MCP_ENABLED: number;
}

interface ImportMeta {
	readonly env: ImportMetaEnv;
}
