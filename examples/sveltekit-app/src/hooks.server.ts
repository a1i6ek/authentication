import type { Handle } from '@sveltejs/kit/hooks';
import { find } from '#lib/server/sessions.js';

export const handle: Handle = async ({ event, resolve }) => {
	event.locals.session = find(event.cookies.get('sk_session'));
	return resolve(event);
};
