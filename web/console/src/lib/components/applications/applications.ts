import type { IconName } from '#lib/components/ui/index.js';
import type {
	AndroidApp,
	ApplicationInput,
	ApplicationProfile,
	ApplicationSettings,
	JsonWebKeySet,
	AuthMethod,
	GrantType,
	Scope
} from '#lib/api/index.js';

/** The five kinds of client (ADR 0005, 0013), in the words of whoever builds one. Nothing here
    names a grant or a lifetime: the server decides those from the kind. */
export const profiles: Record<
	ApplicationProfile,
	{
		label: string;
		description: string;
		examples: string;
		/** What it is given to prove who it is. */
		credential: string;
		/** How people sign in to it, or that nobody does. */
		signIn: string;
		icon: IconName;
		public: boolean;
	}
> = {
	web: {
		label: 'Web application',
		description: 'A site with its own server, which signs people in and keeps their session.',
		examples: 'Next.js, Rails, Django, Laravel, ASP.NET, Spring Boot',
		credential: 'Client ID and secret',
		signIn: 'Its server signs people in',
		icon: 'ri-computer-line',
		public: false
	},
	spa: {
		label: 'Single-page app',
		description: 'A front end that runs entirely in the browser and calls APIs from there.',
		examples: 'React, Vue, Svelte, Angular',
		credential: 'Client ID only, no secret',
		signIn: 'People sign in in the browser',
		icon: 'ri-apps-line',
		public: true
	},
	native: {
		label: 'Mobile app',
		description: 'An iPhone or Android app that signs people in through the system browser.',
		examples: 'iOS, Android, React Native, Flutter, Expo',
		credential: 'Client ID only, no secret',
		signIn: 'People sign in in the system browser',
		icon: 'ri-smartphone-line',
		public: true
	},
	desktop: {
		label: 'Desktop or command line',
		description: 'A desktop app or a CLI, or a TV that signs in with a code shown on screen.',
		examples: 'macOS, Windows, Linux, CLI tools, TV apps',
		credential: 'Client ID only, no secret',
		signIn: 'In the browser, or with a code on another device',
		icon: 'ri-terminal-box-line',
		public: true
	},
	machine: {
		label: 'Server or service',
		description: 'A service with no user that calls your APIs as itself.',
		examples: 'Workers, payment services, scheduled jobs, AI agents',
		credential: 'Client ID and a private key file',
		signIn: 'Nobody signs in',
		icon: 'ri-server-line',
		public: false
	}
};

/** Where a new application sends people back, the one thing beside its name it is asked for.
    Null for a service, which sends nobody anywhere. */
export const redirectField: Record<
	ApplicationProfile,
	{ label: string; placeholder: string; hint: string; initial: string } | null
> = {
	web: {
		label: 'Callback URL',
		placeholder: 'https://app.example.com/auth/callback',
		hint: 'The address on your server that finishes signing in. https, or http on localhost while you develop. It must match exactly.',
		initial: ''
	},
	spa: {
		label: 'Callback URL',
		placeholder: 'https://app.example.com/callback',
		hint: 'The page of your app that finishes signing in. https, or http on localhost while you develop. It must match exactly.',
		initial: ''
	},
	native: {
		label: 'Callback URL',
		placeholder: 'com.example.app:/callback',
		hint: 'Your app’s own scheme (com.example.app:/callback) or a Universal Link or App Link it claims (https://…). Never a loopback address.',
		initial: ''
	},
	desktop: {
		label: 'Callback URL',
		placeholder: 'http://127.0.0.1/callback',
		hint: 'Your app listens on 127.0.0.1 (or [::1]) on whatever port is free: any port matches. A device without a browser can sign in with a code instead.',
		initial: 'http://127.0.0.1/callback'
	},
	machine: null
};

/** What creating an application sends: its kind, its name and where it sends people back. The
    server gives it the rest of its profile's settings. */
export function starter(
	profile: ApplicationProfile,
	name: string,
	redirect: string,
	keys: JsonWebKeySet | null = null
): ApplicationInput {
	const input: ApplicationInput = { profile, name: name.trim() };
	if (redirectField[profile] && redirect.trim()) input.redirect_uris = [redirect.trim()];
	if (keys) input.jwks = keys;
	return input;
}

/** What a client is given, in words, for its method. */
export function credentialName(method: AuthMethod): string {
	switch (method) {
		case 'none':
			return 'None: PKCE on every sign-in';
		case 'private_key_jwt':
			return 'Signed with its private key';
		case 'client_secret_post':
			return 'Client secret, in the request body';
		default:
			return 'Client secret';
	}
}

/** How a web application's server proves who it is: a secret by default, or its own key. */
export const authMethods: { value: AuthMethod; label: string; description: string }[] = [
	{
		value: 'client_secret_basic',
		label: 'Client secret (recommended)',
		description: 'Sent in an HTTP Basic header, which every library does by default'
	},
	{
		value: 'client_secret_post',
		label: 'Client secret, in the body',
		description: 'For a library that cannot send a Basic header'
	},
	{
		value: 'private_key_jwt',
		label: 'Private key',
		description: 'It signs each request with a key only it holds: no shared secret'
	}
];

/** How a server proves who it is (ADR 0012, 0013): its own key by default, or a secret. */
export const machineAuthMethods: { value: AuthMethod; label: string; description: string }[] = [
	{
		value: 'private_key_jwt',
		label: 'Private key (recommended)',
		description: 'It signs with a key only it holds, and every token is bound to that key (DPoP)'
	},
	{
		value: 'client_secret_basic',
		label: 'Client secret',
		description:
			'A shared secret sent with each token request, for a bearer token of fifteen minutes'
	}
];

export const grants: { value: GrantType; description: string }[] = [
	{ value: 'authorization_code', description: 'Sign users in with a redirect and a code' },
	{ value: 'refresh_token', description: 'Get new tokens without asking the user again' },
	{ value: 'client_credentials', description: 'Act as the application itself, with no user' },
	{
		value: 'urn:ietf:params:oauth:grant-type:device_code',
		description: 'Sign users in on a TV or a command line: they enter a short code on their phone'
	}
];

/** The grants that get tokens for a user. */
export const userGrants: GrantType[] = [
	'authorization_code',
	'urn:ietf:params:oauth:grant-type:device_code'
];

export const scopes: { value: Scope; description: string }[] = [
	{ value: 'openid', description: 'Sign in with OpenID Connect and get an ID token' },
	{ value: 'profile', description: "The user's name" },
	{ value: 'email', description: "The user's address and whether it is verified" },
	{ value: 'offline_access', description: 'A refresh token, to stay signed in' },
	{ value: 'roles', description: "The user's roles in this application" }
];

/** The settings a new application of a type starts with: the choices RFC
    9700 recommends, so the form is right before anything is changed. */
export function blank(profile: ApplicationProfile): ApplicationSettings {
	const machine = profile === 'machine';
	return {
		name: '',
		description: '',
		profile,
		logo_url: '',
		website_url: '',
		privacy_url: '',
		terms_url: '',
		token_auth_method: profiles[profile].public
			? 'none'
			: machine
				? 'private_key_jwt'
				: 'client_secret_basic',
		grant_types: machine
			? ['client_credentials']
			: profile === 'desktop'
				? ['authorization_code', 'refresh_token', 'urn:ietf:params:oauth:grant-type:device_code']
				: ['authorization_code', 'refresh_token'],
		redirect_uris: [],
		post_logout_redirect_uris: [],
		allowed_origins: [],
		allow_development_redirects: false,
		ios_app_ids: [],
		android_apps: [],
		backchannel_logout_uri: '',
		jwks: null,
		jwks_uri: '',
		id_token_signed_response_alg: 'RS256',
		dpop_bound_access_tokens: profile === 'spa' || profile === 'native' || machine,
		scopes: machine ? [] : ['openid', 'profile', 'email'],
		require_pushed_authorization_requests: false,
		access_token_lifetime: machine ? 15 * 60 : 60 * 60,
		id_token_lifetime: 60 * 60,
		refresh_token_lifetime: 30 * 24 * 60 * 60,
		refresh_token_idle_lifetime: 14 * 24 * 60 * 60,
		assert_roles: true,
		require_role_assignment: false,
		is_enabled: true,
		allow_registration: !machine,
		login_flow_id: ''
	};
}

/** Android builds as typed, one per line: the package, then its certificates' fingerprints. */
export function androidApps(text: string): AndroidApp[] {
	return lines(text).map((line) => {
		const [package_name = '', ...fingerprints] = line.split(/[\s,]+/).filter(Boolean);
		return { package_name, sha256_cert_fingerprints: fingerprints.map((f) => f.toUpperCase()) };
	});
}

export function androidLines(apps: AndroidApp[]): string {
	return apps
		.map((app) => [app.package_name, ...app.sha256_cert_fingerprints].join(' '))
		.join('\n');
}

export function lines(text: string): string[] {
	return text
		.split('\n')
		.map((line) => line.trim())
		.filter((line) => line !== '');
}

export const ADMIN_CLI = 'admin-cli';
