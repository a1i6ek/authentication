import type { Application } from '#lib/api/index.js';
import { credentialName, profiles } from './applications';
import type { Value } from './ValueList.svelte';

const DEVICE_GRANT = 'urn:ietf:params:oauth:grant-type:device_code';

/** What a developer copies to start: the application's own values, never an example's. A secret
    is given only when it was just made, since only its hash is kept. */
export function connectionValues(application: Application, secret = ''): Value[] {
	const issuer = application.issuer.replace(/\/+$/, '');
	const signsIn = application.grant_types.includes('authorization_code');
	const values: Value[] = [
		{ label: 'Type', value: profiles[application.profile].label, copy: 'type' },
		{ label: 'Client ID', value: application.client_id, copy: 'client ID' }
	];

	if (secret) {
		values.push({ label: 'Client secret', value: secret, copy: 'client secret', secret: true });
	}

	values.push(
		{ label: 'Issuer', value: issuer, copy: 'issuer' },
		{
			label: 'Discovery URL',
			value: `${issuer}/.well-known/openid-configuration`,
			copy: 'discovery URL'
		}
	);

	if (application.profile === 'machine') {
		values.push({
			label: 'Token endpoint',
			value: `${issuer}/oauth2/token`,
			copy: 'token endpoint'
		});
	}
	if (signsIn) {
		for (const uri of application.redirect_uris) {
			values.push({ label: 'Redirect URI', value: uri, copy: 'redirect URI' });
		}
	}
	if (application.grant_types.includes(DEVICE_GRANT)) {
		values.push({
			label: 'Device sign-in',
			value: `${issuer}/oauth2/device_authorization`,
			copy: 'device authorization endpoint'
		});
	}
	if (application.scopes.length > 0) {
		values.push({ label: 'Scopes', value: application.scopes.join(' '), copy: 'scopes' });
	}

	values.push({
		label: 'Authentication',
		value: `${credentialName(application.token_auth_method)} (${application.token_auth_method})`,
		copy: 'authentication method'
	});

	return values;
}

/** What the application proves who it is with, as it stands: shown on its Overview. */
export function credentialStatus(application: Application): {
	label: string;
	tone: 'success' | 'warning' | 'neutral';
} {
	switch (application.token_auth_method) {
		case 'none':
			return { label: 'No credential: PKCE', tone: 'neutral' };
		case 'private_key_jwt': {
			const keys = application.jwks?.keys.length ?? 0;
			if (application.jwks_uri) return { label: 'Keys at its own address', tone: 'success' };
			if (keys === 0) return { label: 'No key yet: it cannot get tokens', tone: 'warning' };
			return {
				label: keys === 1 ? 'One key registered' : `${keys} keys registered`,
				tone: 'success'
			};
		}
		default:
			if (!application.has_secret) return { label: 'No secret yet', tone: 'warning' };
			return {
				label: application.previous_secret_until
					? `Secret ••••${application.secret_hint}, the old one still working`
					: `Secret ••••${application.secret_hint}`,
				tone: application.previous_secret_until ? 'warning' : 'success'
			};
	}
}
