/**
 * The account API's types: what it answers, and what it is sent. The server's tests
 * (types_test.go) hold each answer to the fields its type has here, so change both together.
 */
import type { PublicKeyCredentialRequestOptionsJSON } from '@simplewebauthn/browser';

export type Application = {
	allow_registration: boolean;
	logo_url: string;
	name: string;
	privacy_url: string;
	terms_url: string;
	website_url: string;
};

export type Organization = {
	/** The app logo, on this app's own origin; "" while there is none. */
	logo_url: string;
	name: string;
	privacy_url: string;
	support_email: string;
	support_phone: string;
	terms_url: string;
	timezone: string;
};

export type LoginStep =
	'identifier' | 'password' | 'social' | 'email_code' | 'phone_code' | 'totp' | 'terms' | 'consent';

/**
 * What these pages may offer, from the application's login flow or the default. The server
 * enforces it regardless.
 */
export type LoginOptions = {
	allow_email_change: boolean;
	allow_password_reset: boolean;
	allow_registration: boolean;
	allow_remember_me: boolean;
	allow_sign_in: boolean;
	/** How a code can be sent to a phone, in the order to offer them; empty without the phone step. */
	phone_channels: PhoneChannel[];
	/** The countries (ISO codes, such as KG) whose numbers may sign in; empty for every one. */
	phone_countries: string[];
	/** The country the number field starts on; "" to let the page choose. */
	phone_default_country: string;
	steps: LoginStep[];
};

export type PhoneChannel = 'telegram' | 'whatsapp';

/** A sign-in waiting for the code sent to a phone number. */
export type PhoneChallenge = {
	attempts_left: number;
	/** How the code went. */
	channel: PhoneChannel;
	/** The ways another code may be asked for instead. */
	channels: PhoneChannel[];
	expires_at: string;
	/** Names the sign-in; the code alone is no use without it. */
	handle: string;
	/** Masked: enough to recognise one's own number. */
	phone: string;
	resend_after: number;
};

export type PublicLanguage = {
	code: string;
	name: string;
	native_name: string;
};

export type SocialProvider = {
	kind: string;
	name: string;
	slug: string;
};

export type SSOConnection = {
	name: string;
	protocol: 'oidc' | 'saml';
	slug: string;
};

export type SignInRequest = {
	application: Application;
	expires_at: string;
	login_hint: string;
};

export type CodeChallenge = {
	attempts_left: number;
	email: string;
	expires_at: string;
	/**
	 * Names the sign-in. The page keeps it and sends it back with the code; the code alone is no
	 * use without it.
	 */
	handle: string;
	resend_after: number;
};

export type SignedIn = {
	code?: CodeChallenge;
	password_change_required?: boolean;
	/** Shown once, with a first factor set up while signing in. */
	recovery_codes?: string[];
	redirect_to?: string;
	reset_token?: string;
	/** The sign-in waits for the user's second factor, on the second-factor page. */
	second_factor?: boolean;
};

export type SecondFactorMethod = 'totp' | 'passkey' | 'recovery_code';

/** What the second-factor page offers. The sign-in itself is named by a cookie the page never sees. */
export type SecondFactorChallenge = {
	/** The application, when no sign-in request names it: a device being allowed. */
	application?: Application;
	/**
	 * The account has no second factor and the application requires one: `methods` are what may be
	 * set up, and setting one up finishes the sign-in.
	 */
	enrol: boolean;
	expires_at: string;
	methods: SecondFactorMethod[];
	passkey?: PublicKeyCredentialRequestOptionsJSON;
	/** A signed-in person asked for a second factor in the session they have. */
	step_up: boolean;
};

export type SecondFactorAnswer =
	| {
			code: string;
	  }
	| {
			passkey: unknown;
	  };

export type Factor = {
	added_at: string;
	id: string;
	label: string;
	last_used_at: string | null;
};

export type TwoStep = {
	/** Whether removing a factor, or new recovery codes, ask for the password. */
	asks_password: boolean;
	authenticator: Factor | null;
	enabled: boolean;
	/** Whether factors may be added here; one already on can always be removed. */
	offered: boolean;
	passkeys: Factor[];
	recovery_codes_left: number;
};

/** Recovery codes, the one time they are shown; empty when none were made. */
export type RecoveryCodes = {
	recovery_codes: string[] | null;
};

/** An authenticator being set up: the key, and the address its QR code draws. */
export type AuthenticatorSecret = {
	secret: string;
	uri: string;
};

export type User = {
	created_at: string;
	email: string;
	email_verified: boolean;
	first_name: string;
	id: string;
	last_login_at: string | null;
	last_name: string;
	/** In international form, "" for none. An account has an email, a phone, or both. */
	phone: string;
	phone_verified: boolean;
	/** A handle others see, never signed in with; "" for none. */
	username: string;
};

export type Session = {
	current: boolean;
	expires_at: string;
	id: string;
	ip: string;
	signed_in_at: string;
	user_agent: string;
};

export type ConnectedApplication = {
	authorized_at: string;
	client_id: string;
	last_used_at: string;
	logo_url: string;
	name: string;
	scopes: string[];
	website_url: string;
};

/**
 * One thing an application asks for. A standard scope is described by the page; an API's scope
 * comes with the API's own words.
 */
export type RequestedScope = {
	api?: string;
	description: string;
	name: string;
};

export type ConsentPage = {
	application: Application;
	scopes: RequestedScope[];
};

/**
 * A device waiting to be allowed; `agreements` when allowing it also accepts the organization's
 * terms, which its application's flow asks for.
 */
export type DevicePage = {
	agreements: boolean;
	application: Application;
	requested_from: DeviceOrigin;
	scopes: RequestedScope[];
};

/** The Agreements or Consent page's answer, for the sign-in it names. */
export type StepAnswer = {
	request: string;
	yes: boolean;
};

export type RegisterInput = {
	accept_terms: boolean;
	email: string;
	password: string;
	remember: boolean;
	/**
	 * The application sign-in under way; left out on the account's own sign-in page, where the
	 * default login flow decides.
	 */
	request?: string;
};

/**
 * Where a device asked to be signed in from: its address, the user agent it sent, and when. Shown
 * so a code somebody else started reads as somebody else's.
 */
export type DeviceOrigin = {
	at: string;
	ip: string;
	user_agent: string;
};
