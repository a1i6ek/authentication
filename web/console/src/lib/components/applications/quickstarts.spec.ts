import { describe, expect, it } from 'vitest';
import type { ApplicationProfile } from '#lib/api/index.js';
import { apiGuides, applicationGuides, type AppSetup } from './quickstarts';

const setup = (profile: ApplicationProfile, change: Partial<AppSetup> = {}): AppSetup => ({
	profile,
	issuer: 'https://id.example.com/',
	clientId: 'client-123',
	authMethod: profile === 'web' || profile === 'machine' ? 'client_secret_basic' : 'none',
	redirectUri: {
		web: 'https://shop.example.com/auth/callback',
		spa: 'https://shop.example.com/callback',
		native: 'com.example.shop:/callback',
		desktop: 'http://127.0.0.1/callback',
		machine: ''
	}[profile],
	postLogoutUri: '',
	scopes: profile === 'machine' ? [] : ['openid', 'email'],
	resource: 'https://api.example.com/orders',
	...change
});

const text = (profile: ApplicationProfile, change?: Partial<AppSetup>) =>
	applicationGuides(setup(profile, change))
		.map((guide) => [guide.install, ...guide.files.map((file) => file.code)].join('\n'))
		.join('\n');

describe('applicationGuides', () => {
	const languages: { profile: ApplicationProfile; want: string[] }[] = [
		{ profile: 'web', want: ['spring', 'go', 'python', 'javascript', 'sveltekit'] },
		{ profile: 'spa', want: ['javascript', 'sveltekit'] },
		{ profile: 'native', want: ['react-native', 'expo'] },
		{ profile: 'desktop', want: ['go', 'python', 'javascript'] },
		{ profile: 'machine', want: ['spring', 'go', 'python', 'javascript', 'sveltekit'] }
	];
	for (const tt of languages) {
		it(`a ${tt.profile} application gets the languages it fits`, () => {
			expect(applicationGuides(setup(tt.profile)).map((guide) => guide.language)).toEqual(tt.want);
		});
	}

	for (const profile of ['spa', 'native', 'desktop'] as const) {
		it(`a ${profile} application, a public client, is never shown a secret`, () => {
			expect(text(profile)).not.toMatch(/client_secret|CLIENT_SECRET|ClientSecret/);
		});
	}

	for (const profile of ['web', 'machine'] as const) {
		it(`a ${profile} application reads its secret from the environment`, () => {
			expect(text(profile)).toContain('CLIENT_SECRET');
		});
	}

	for (const profile of ['web', 'spa', 'native', 'desktop', 'machine'] as const) {
		it(`a ${profile} application's guides name its own client, issuer and API`, () => {
			const all = text(profile);
			expect(all).toContain('client-123');
			expect(all).toContain('https://id.example.com');
			expect(all).not.toContain('https://id.example.com//');
			expect(all).toContain('https://api.example.com/orders');
		});

		it(`a ${profile} application with no API asks for none`, () => {
			expect(text(profile, { resource: undefined })).not.toContain('api.example.com/orders');
		});
	}

	it('every sign-in uses PKCE with S256', () => {
		for (const profile of ['web', 'spa', 'desktop'] as const) {
			for (const guide of applicationGuides(setup(profile))) {
				const code = guide.files.map((file) => file.code).join('\n');
				expect(code, `${profile} ${guide.language}`).toMatch(
					/S256|withPkce|usePKCE|code_challenge|UserManager/
				);
			}
		}
	});

	it('a callback is served at the registered redirect path', () => {
		const web = applicationGuides(setup('web'));
		for (const guide of web) {
			expect(guide.files.map((file) => file.name + file.code).join('\n'), guide.language).toContain(
				'/auth/callback'
			);
		}
	});

	it('a mobile app lets its library exchange the code, and sends no proof', () => {
		for (const guide of applicationGuides(setup('native'))) {
			const code = guide.files.map((file) => file.code).join('\n');
			expect(guide.files.map((file) => file.name)).not.toContain('dpop.ts');
			expect(code).not.toMatch(/dpop/i);
			expect(code).toMatch(/authorize\(config\)|exchangeCodeAsync/);
		}
	});

	it('every guide sends bearer tokens, never a DPoP proof', () => {
		for (const profile of ['web', 'spa', 'native', 'desktop', 'machine'] as const) {
			expect(text(profile), profile).not.toMatch(/dpop/i);
		}
	});

	it('a Go web app listens on the port its redirect URI names', () => {
		const go = applicationGuides(
			setup('web', { redirectUri: 'http://localhost:4000/callback' })
		).find((guide) => guide.language === 'go')!;
		expect(go.files[0].code).toContain('http.ListenAndServe(":4000", nil)');
	});

	it('signing out returns only to a registered address', () => {
		for (const profile of ['web', 'spa'] as const) {
			expect(text(profile, { postLogoutUri: '' }), profile).not.toMatch(
				/post_logout_redirect_uri:|setPostLogoutRedirectUri/
			);
			expect(text(profile, { postLogoutUri: 'https://shop.example.com/bye' }), profile).toContain(
				'https://shop.example.com/bye'
			);
		}
	});

	it('a server signing with its key is told the examples send a secret instead', () => {
		const [first] = applicationGuides(setup('machine', { authMethod: 'private_key_jwt' }));
		expect(first.notes[0]).toContain('signs with its own key');
	});
});

describe('apiGuides', () => {
	const guides = apiGuides({
		issuer: 'https://id.example.com',
		identifier: 'https://api.example.com/orders',
		algorithm: 'RS256',
		scopes: ['orders:read']
	});

	it('covers each server language', () => {
		expect(guides.map((guide) => guide.language)).toEqual([
			'spring',
			'go',
			'python',
			'javascript',
			'sveltekit'
		]);
	});

	for (const guide of guides) {
		it(`${guide.language} checks typ, issuer, audience and the scope`, () => {
			const code = guide.files.map((file) => file.code).join('\n');
			expect(code).toContain('at+jwt');
			expect(code).toContain('https://id.example.com');
			expect(code).toContain('https://api.example.com/orders');
			expect(code).toContain('orders:read');
		});
	}
});
