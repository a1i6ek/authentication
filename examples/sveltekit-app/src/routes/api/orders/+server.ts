import { json } from '@sveltejs/kit';
import { hasScope, verifyAccessToken } from '#lib/server/api.js';

/** The API: only the provider's access token for this API, with the scope it needs. */
export async function GET({ request }) {
	const claims = await verifyAccessToken(request.headers.get('authorization'));
	if (!claims) return json({ error: 'invalid_token' }, { status: 401 });
	if (!hasScope(claims)) return json({ error: 'insufficient_scope' }, { status: 403 });
	return json({
		served_by: 'sveltekit-app',
		for_user: claims.sub,
		by_client: claims.client_id,
		orders: [
			{ id: 1, item: 'Coffee beans' },
			{ id: 2, item: 'Grinder' }
		]
	});
}
