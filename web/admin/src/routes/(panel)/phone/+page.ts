import { languagesApi, phoneApi } from '#lib/api/index.js';
import { fromApi, requirePermission } from '#lib/api/load.js';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, parent }) => {
	requirePermission((await parent()).admin, 'super_admin');

	const [phone, languages] = await Promise.all([
		fromApi(phoneApi.get(fetch)),
		fromApi(languagesApi.list(fetch))
	]);
	return { phone, languages };
};
