import { apisApi } from '#lib/api/index.js';
import { fromApi, requireAnywhere } from '#lib/api/load.js';
import type { PageLoad } from './$types';

const tabs = ['overview', 'scopes', 'applications', 'validation', 'advanced', 'logs'] as const;

/** Older links name the tabs as they were. */
const renamed: Record<string, ApiTab> = { quickstart: 'validation', settings: 'advanced' };

export type ApiTab = (typeof tabs)[number];

export const load: PageLoad = async ({ fetch, params, parent, url }) => {
	requireAnywhere((await parent()).admin, 'apis.read');

	const { api } = await fromApi(apisApi.get(encodeURIComponent(params.id), fetch));

	const raw = url.searchParams.get('tab');
	const asked = (raw && renamed[raw]) || (raw as ApiTab | null);
	const tab: ApiTab = asked && tabs.includes(asked) ? asked : 'overview';

	return { api, tab };
};
