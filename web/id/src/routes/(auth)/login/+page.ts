import { nextUnlessSignedIn } from '#lib/session.js';
import { methodOf } from '#lib/utils/links.js';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ url, fetch }) => ({
	next: await nextUnlessSignedIn(fetch, url),
	method: methodOf(url)
});
