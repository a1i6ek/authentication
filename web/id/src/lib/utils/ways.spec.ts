import { describe, expect, it } from 'vitest';
import type { LoginOptions, LoginStep } from '#lib/api/index.js';
import { waysIn } from './ways';

function flow(steps: LoginStep[], more: Partial<LoginOptions> = {}): LoginOptions {
	return {
		allow_email_change: false,
		allow_password_reset: true,
		allow_registration: true,
		allow_sign_in: true,
		phone_channels: [],
		phone_countries: [],
		phone_default_country: '',
		steps,
		...more
	};
}

describe('the ways in', () => {
	it('offers the code first and the password instead, by default', () => {
		const ways = waysIn(flow(['identifier', 'email_code', 'password', 'social']), null);
		expect(ways).toMatchObject({ code: true, password: true, email: true, social: true });
		expect(ways.phone).toBe(false);
		expect(ways.passkey).toBe(false);
	});

	it('asks for an address with a code alone, or a password alone', () => {
		expect(waysIn(flow(['identifier', 'email_code']), null).email).toBe(true);
		expect(waysIn(flow(['identifier', 'password']), null).email).toBe(true);
		expect(waysIn(flow(['identifier', 'social']), null).email).toBe(false);
	});

	it('offers a phone only where a channel can send the code', () => {
		expect(waysIn(flow(['identifier', 'phone_code']), null).phone).toBe(false);
		expect(
			waysIn(flow(['identifier', 'phone_code'], { phone_channels: ['telegram'] }), null).phone
		).toBe(true);
	});

	it('offers passkeys where two-step verification is', () => {
		expect(waysIn(flow(['identifier', 'password', 'totp']), null).passkey).toBe(true);
	});
});

describe('signing up', () => {
	it('signs a new address up by its code, with no sign-up link', () => {
		const ways = waysIn(flow(['identifier', 'email_code', 'password']), null);
		expect(ways.signsUpByCode).toBe(true);
		expect(ways.signUpLink).toBe(false);
	});

	it('signs a new number up by its code', () => {
		const ways = waysIn(
			flow(['identifier', 'password', 'phone_code'], { phone_channels: ['whatsapp'] }),
			null
		);
		expect(ways.signsUpByCode).toBe(true);
		expect(ways.signUpLink).toBe(false);
	});

	it('links to the sign-up page where a password is the only way in', () => {
		const ways = waysIn(flow(['identifier', 'password']), null);
		expect(ways.signsUpByCode).toBe(false);
		expect(ways.signUpLink).toBe(true);
	});

	it.each([
		[
			'the flow',
			flow(['identifier', 'email_code', 'password'], { allow_registration: false }),
			null
		],
		[
			'the application',
			flow(['identifier', 'email_code', 'password']),
			{ allow_registration: false }
		],
		[
			'the flow, for a password alone',
			flow(['identifier', 'password'], { allow_registration: false }),
			null
		]
	])('offers no sign-up when %s closes it', (_, options, app) => {
		const ways = waysIn(options, app);
		expect(ways.signsUpByCode).toBe(false);
		expect(ways.signUpLink).toBe(false);
	});
});
