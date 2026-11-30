import { redirect } from '@sveltejs/kit';
import * as client from 'openid-client';
import { API_AUDIENCE, API_SCOPE, REDIRECT_URI, SECURE, config } from '#lib/server/oidc.js';

export async function GET({ cookies }) {
	const verifier = client.randomPKCECodeVerifier();
	const state = client.randomState();
	const nonce = client.randomNonce();
	const options = { path: '/', httpOnly: true, secure: SECURE, sameSite: 'lax', maxAge: 600 } as const;
	cookies.set('sk_pkce', verifier, options);
	cookies.set('sk_state', state, options);
	cookies.set('sk_nonce', nonce, options);

	redirect(
		302,
		client.buildAuthorizationUrl(config, {
			redirect_uri: REDIRECT_URI,
			scope: `openid profile email ${API_SCOPE}`,
			code_challenge: await client.calculatePKCECodeChallenge(verifier),
			code_challenge_method: 'S256',
			state,
			nonce,
			resource: API_AUDIENCE
		}).href,
		{ external: true }
	);
}
