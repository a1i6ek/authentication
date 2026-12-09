import { applicationsApi } from '#lib/api/index.js';
import { fromApi, requireAnywhere } from '#lib/api/load.js';
import type { PageLoad } from './$types';

const tabs = ['overview', 'connect', 'apis', 'credentials', 'settings', 'activity'] as const;

export type ApplicationTab = (typeof tabs)[number];

export const load: PageLoad = async ({ fetch, params, parent, url }) => {
	requireAnywhere((await parent()).admin, 'applications.read');

	const { application } = await fromApi(applicationsApi.get(encodeURIComponent(params.id), fetch));

	const asked = url.searchParams.get('tab') as ApplicationTab | null;
	const tab: ApplicationTab = asked && tabs.includes(asked) ? asked : 'overview';

	return { application, tab };
};
