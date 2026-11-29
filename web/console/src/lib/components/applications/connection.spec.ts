import { describe, expect, it } from 'vitest';
import type { Application } from '#lib/api/index.js';
import { starter } from './applications';
import { connectionValues, credentialStatus } from './connection';
import { detailOf } from './ApplicationActivity.svelte';

function app(overrides: Partial<Application> = {}): Application {
	return {
		name: 'Shop',
		profile: 'web',
		issuer: 'https://id.example.com/',
		client_id: 'abc123',
		has_secret: true,
		secret_hint: 'wxyz',
		previous_secret_until: null,
		grant_types: ['authorization_code', 'refresh_token'],
		redirect_uris: ['https://shop.example.com/callback'],
		scopes: ['openid', 'profile', 'email'],
		token_auth_method: 'client_secret_basic',
		jwks: null,
		jwks_uri: '',
		...overrides
	} as Application;
}

const labels = (values: { label: string }[]) => values.map((value) => value.label);

describe('what a new application sends', () => {
	it('a kind, a name and where it sends people back: nothing else', () =>
		expect(starter('web', ' Shop ', ' https://shop.example.com/cb ')).toEqual({
			profile: 'web',
			name: 'Shop',
			redirect_uris: ['https://shop.example.com/cb']
		}));

	it('a service sends no redirect URI, and its public key', () => {
		const keys = { keys: [{ kty: 'EC', crv: 'P-256', x: 'x', y: 'y' }] };
		expect(starter('machine', 'Worker', 'https://ignored.example.com', keys)).toEqual({
			profile: 'machine',
			name: 'Worker',
			jwks: keys
		});
	});
});

describe('what a developer copies', () => {
	it("a web application's own values, the secret only when just made", () => {
		expect(labels(connectionValues(app()))).toEqual([
			'Type',
			'Client ID',
			'Issuer',
			'Discovery URL',
			'Redirect URI',
			'Scopes',
			'Authentication'
		]);
		const values = connectionValues(app(), 'shown-once');
		expect(values.find((value) => value.label === 'Client secret')).toMatchObject({
			value: 'shown-once',
			secret: true
		});
		expect(values.find((value) => value.label === 'Discovery URL')?.value).toBe(
			'https://id.example.com/.well-known/openid-configuration'
		);
	});

	it('a service: its token endpoint, no redirect and no scopes', () => {
		const values = labels(
			connectionValues(
				app({
					profile: 'machine',
					grant_types: ['client_credentials'],
					redirect_uris: [],
					scopes: [],
					token_auth_method: 'private_key_jwt'
				})
			)
		);
		expect(values).toContain('Token endpoint');
		expect(values).not.toContain('Redirect URI');
		expect(values).not.toContain('Client secret');
	});

	it('a desktop app that signs in with a code is told where', () =>
		expect(
			labels(
				connectionValues(
					app({
						profile: 'desktop',
						token_auth_method: 'none',
						grant_types: [
							'authorization_code',
							'refresh_token',
							'urn:ietf:params:oauth:grant-type:device_code'
						]
					})
				)
			)
		).toContain('Device sign-in'));
});

describe('what it proves itself with', () => {
	it.each([
		[app({ token_auth_method: 'none', has_secret: false }), 'neutral'],
		[app(), 'success'],
		[app({ previous_secret_until: '2026-12-01T00:00:00Z' }), 'warning'],
		[app({ has_secret: false }), 'warning'],
		[app({ token_auth_method: 'private_key_jwt' }), 'warning'],
		[
			app({
				token_auth_method: 'private_key_jwt',
				jwks: { keys: [{ kty: 'EC', crv: 'P-256', x: 'x', y: 'y' }] }
			}),
			'success'
		]
	])('%#', (given, tone) => expect(credentialStatus(given).tone).toBe(tone));
});

describe('an application log entry, in words', () => {
	const entry = (action: string, metadata: Record<string, unknown>) => ({
		id: '1',
		action,
		actor: 'ada@example.com',
		ip: '',
		metadata,
		created_at: '2026-11-30T10:00:00Z'
	});

	it.each([
		[
			'application.api_revoked',
			{ api: 'https://api.example.com' },
			'May no longer call https://api.example.com'
		],
		['application.secret_rotated', { overlap_seconds: 0 }, 'The old secret stopped at once'],
		[
			'application.secret_rotated',
			{ overlap_seconds: 86400 },
			'The old secret kept working for 1 day(s)'
		],
		[
			'application.auth_method_changed',
			{ from: 'client_secret_basic', to: 'private_key_jwt' },
			'From client_secret_basic to private_key_jwt'
		],
		['application.updated', {}, '']
	])('%s', (action, metadata, want) => expect(detailOf(entry(action, metadata))).toBe(want));
});
