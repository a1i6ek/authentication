import { createRemoteJWKSet, jwtVerify, type JWTPayload } from 'jose';
import { API_AUDIENCE, API_SCOPE, ISSUER } from './oidc.js';

const keys = createRemoteJWKSet(new URL(`${ISSUER}/.well-known/jwks.json`));

/** The claims of a request's access token for this API, or null: an RFC 9068 token (typ
    at+jwt, so an ID token is refused), from the issuer, for this API, unexpired. */
export async function verifyAccessToken(authorization: string | null): Promise<JWTPayload | null> {
	const [scheme, token] = (authorization ?? '').split(' ');
	if (scheme !== 'Bearer' || !token) return null;
	try {
		const { payload } = await jwtVerify(token, keys, {
			issuer: ISSUER,
			audience: API_AUDIENCE,
			typ: 'at+jwt',
			algorithms: ['RS256']
		});
		return payload;
	} catch {
		return null;
	}
}

export const hasScope = (claims: JWTPayload, scope = API_SCOPE) =>
	String(claims.scope ?? '')
		.split(' ')
		.includes(scope);
