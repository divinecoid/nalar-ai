export type Dimension = { key: string; score: number; max: number; feedback: string };
export type Evaluation = { total: number; label: string; dimensions: Dimension[]; missing: string[]; suggestions: string[] };
export type Analysis = { intent: string; domain: string; complexity: string; ambiguities: string[]; missing_info: string[]; assumptions: string[] };
export type ImproveResult = {
	id?: string;
	original: string;
	improved: string;
	analysis?: Analysis;
	before: Evaluation;
	after: Evaluation;
	iterations: number;
	provider: string;
	usage?: { input_tokens: number; output_tokens: number; calls: number; cost_usd: number | null };
};
export type User = { id: string; email: string; name: string; org_id: string; role: string };
export type AIProvider = 'anthropic' | 'openai';
export type ProviderStatus = { configured: boolean; provider?: AIProvider; hint?: string; model?: string; updated_at?: string };

export class ApiError extends Error {
	constructor(
		public code: string,
		message: string,
		public status: number
	) {
		super(message);
	}
}

// NOTE: the session token lives in localStorage (simple for the MVP). Move to an httpOnly
// cookie before handling sensitive enterprise data. The provider key is never stored client-side.
const TOKEN = 'nalar_token';
const USER = 'nalar_user';
const hasStorage = () => typeof localStorage !== 'undefined'; // false while prerendering
export const getToken = () => (hasStorage() ? localStorage.getItem(TOKEN) : null);
export const getUser = (): User | null => {
	const s = hasStorage() ? localStorage.getItem(USER) : null;
	return s ? (JSON.parse(s) as User) : null;
};
export function logout() {
	localStorage.removeItem(TOKEN);
	localStorage.removeItem(USER);
}

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
	const token = getToken();
	const res = await fetch(`/api/v1${path}`, {
		method,
		headers: {
			...(body ? { 'Content-Type': 'application/json' } : {}),
			...(token ? { Authorization: `Bearer ${token}` } : {})
		},
		body: body ? JSON.stringify(body) : undefined
	});
	const json = await res.json().catch(() => ({ error: { code: 'bad_response', message: 'Respons server tidak valid' } }));
	if (res.status === 401 && token) logout();
	if (!res.ok || json.error) throw new ApiError(json.error?.code ?? 'error', json.error?.message ?? 'Request gagal', res.status);
	return json.data as T;
}

async function authenticate(path: string, body: object) {
	const d = await call<{ token: string; user: User }>('POST', path, body);
	localStorage.setItem(TOKEN, d.token);
	localStorage.setItem(USER, JSON.stringify(d.user));
	return d.user;
}

export const login = (email: string, password: string) => authenticate('/auth/login', { email, password });
export const register = (email: string, password: string, name: string) => authenticate('/auth/register', { email, password, name });
export type PromptSummary = { id: string; title: string; before_total: number | null; after_total: number; provider: string; created_by: string; created_at: string };
export type PromptDetail = {
	id: string;
	original: string;
	improved: string;
	provider: string;
	iterations: number;
	analysis: Analysis | null;
	before: Evaluation | null;
	after: Evaluation;
	created_by: string;
	created_at: string;
};
export type SkillSummary = { id: string; name: string; description: string; latest_version: string; versions: number; contains_scripts: boolean; updated_at: string };

export const listPrompts = (offset = 0) => call<{ items: PromptSummary[]; limit: number; offset: number }>('GET', `/prompts?limit=20&offset=${offset}`);
export const getPrompt = (id: string) => call<PromptDetail>('GET', `/prompts/${encodeURIComponent(id)}`);
export const deletePrompt = (id: string) => call<{ deleted: boolean }>('DELETE', `/prompts/${encodeURIComponent(id)}`);
export const listSkills = () => call<{ items: SkillSummary[] }>('GET', '/skills');
export const saveSkill = (name: string, description: string, prompt_id: string) =>
	call<{ id: string; name: string; version: string }>('POST', '/skills', { name, description, prompt_id });

// Download needs the Authorization header, so fetch as a blob instead of a plain link.
export async function downloadSkill(id: string, fallbackName: string) {
	const res = await fetch(`/api/v1/skills/${encodeURIComponent(id)}/export`, { headers: { Authorization: `Bearer ${getToken()}` } });
	if (!res.ok) throw new ApiError('export_failed', 'Gagal mengunduh Skill', res.status);
	const cd = res.headers.get('Content-Disposition') ?? '';
	const filename = /filename="([^"]+)"/.exec(cd)?.[1] ?? `${fallbackName}.zip`;
	const url = URL.createObjectURL(await res.blob());
	const a = Object.assign(document.createElement('a'), { href: url, download: filename });
	a.click();
	URL.revokeObjectURL(url);
}

export type McpToken = { id: string; name: string; hint: string; created_at: string; expires_at: string; last_used_at: string | null };
export const listMcpTokens = () => call<{ items: McpToken[] }>('GET', '/settings/mcp-tokens');
export const createMcpToken = (name: string) => call<{ token: string; item: McpToken }>('POST', '/settings/mcp-tokens', { name });
export const revokeMcpToken = (id: string) => call<{ revoked: boolean }>('DELETE', `/settings/mcp-tokens/${encodeURIComponent(id)}`);

export type UsageTotals = { improves: number; calls: number; input_tokens: number; output_tokens: number; cost_usd: number; unpriced_calls: number; failed_improves: number };
export type UsageReport = {
	scope: 'organization' | 'user';
	avg_cost_per_improve_usd: number;
	price_version: string;
	summary: {
		days: number;
		totals: UsageTotals;
		by_model: { model: string; calls: number; input_tokens: number; output_tokens: number; cost_usd: number }[];
		by_day: { day: string; improves: number; cost_usd: number }[];
	};
};
export const getUsage = (days = 30) => call<UsageReport>('GET', `/usage?days=${days}`);

export const improve = (prompt: string) => call<ImproveResult>('POST', '/prompts/improve', { prompt });
export const getProvider = () => call<ProviderStatus>('GET', '/settings/ai-provider');
export const saveProviderKey = (api_key: string, provider: AIProvider) => call<ProviderStatus>('PUT', '/settings/ai-provider', { api_key, provider });
export const deleteProviderKey = (provider: AIProvider) => call<ProviderStatus>('DELETE', `/settings/ai-provider?provider=${provider}`);
