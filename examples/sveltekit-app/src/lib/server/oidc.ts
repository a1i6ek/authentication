import {
	API_AUDIENCE as audience,
	API_SCOPE as scope,
	BASE_URL as base,
	CLIENT_ID as clientId,
	CLIENT_SECRET,
	ISSUER as issuer
} from '$app/env/private';
import * as client from 'openid-client';

export const ISSUER = issuer.replace(/\/+$/, '');
export const CLIENT_ID = clientId;
export const BASE_URL = base.replace(/\/+$/, '');
export const REDIRECT_URI = `${BASE_URL}/callback`;
export const API_AUDIENCE = audience;
export const API_SCOPE = scope;
export const SECURE = BASE_URL.startsWith('https://');

/** The provider's configuration, found once from its discovery document. */
export const config = await client.discovery(
	new URL(ISSUER),
	CLIENT_ID,
	undefined,
	client.ClientSecretBasic(CLIENT_SECRET),
	// Plain http only on a development machine; https everywhere else.
	ISSUER.startsWith('http://') ? { execute: [client.allowInsecureRequests] } : undefined
);
