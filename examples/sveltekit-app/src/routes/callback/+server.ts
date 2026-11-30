import { error, redirect } from '@sveltejs/kit';
import * as client from 'openid-client';
import { SECURE, config } from '#lib/server/oidc.js';
import { create } from '#lib/server/sessions.js';

export async function GET({ url, cookies }) {
	const pkce = cookies.get('sk_pkce');
	const state = cookies.get('sk_state');
	const nonce = cookies.get('sk_nonce');
	if (!pkce || !state || !nonce) error(400, 'The sign-in was not started here.');
	for (const name of ['sk_pkce', 'sk_state', 'sk_nonce']) cookies.delete(name, { path: '/' });

	// Checks state, exchanges the code with the verifier and the client secret, and verifies the
	// ID token (signature, issuer, audience, nonce).
	const tokens = await client.authorizationCodeGrant(config, url, {
		pkceCodeVerifier: pkce,
		expectedState: state,
		expectedNonce: nonce,
		idTokenExpected: true
	});
	const claims = tokens.claims()!;
	const expiresIn = tokens.expiresIn() ?? 600;

	const id = create({
		email: String(claims.email ?? claims.sub),
		accessToken: tokens.access_token,
		idToken: tokens.id_token!,
		expires: Date.now() + expiresIn * 1000
	});
	cookies.set('sk_session', id, { path: '/', httpOnly: true, secure: SECURE, sameSite: 'lax', maxAge: expiresIn });
	redirect(303, '/');
}
