import { isRedirect } from '@sveltejs/kit';
import { account } from '#lib/api/index.js';
import { asUser } from '#lib/session.js';
import type { PageLoad } from './$types';

/** A badge that could not be read is left out, not the page with it; a
    session that has ended still goes to sign in. */
async function orNull<T>(read: Promise<T>): Promise<T | null> {
	try {
		return await read;
	} catch (err) {
		if (isRedirect(err)) throw err;
		return null;
	}
}

export const load: PageLoad = async ({ fetch, url }) => {
	const twoStep = await orNull(
		asUser(() => account.twoStep(fetch), url).then((body) => body.two_step)
	);

	return { twoStep };
};
