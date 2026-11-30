import { redirect } from '@sveltejs/kit';
import * as client from 'openid-client';
import { BASE_URL, config } from '#lib/server/oidc.js';
import { end } from '#lib/server/sessions.js';

/** Ends the session here, then at the provider, which sends the person back home. */
export async function POST({ cookies, locals }) {
	end(cookies.get('sk_session'));
	cookies.delete('sk_session', { path: '/' });
	if (!locals.session) redirect(303, '/');
	redirect(
		303,
		client.buildEndSessionUrl(config, {
			id_token_hint: locals.session.idToken,
			post_logout_redirect_uri: `${BASE_URL}/`
		}).href,
		{ external: true }
	);
}
