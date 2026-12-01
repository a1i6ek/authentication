import type { Handle } from '@sveltejs/kit/hooks';

import { setPageHeaders } from '#lib/server/headers.js';

export const handle: Handle = async ({ event, resolve }) => {
	const response = await resolve(event);
	setPageHeaders(response.headers, event.url);

	return response;
};
