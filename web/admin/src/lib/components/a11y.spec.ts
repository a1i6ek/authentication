// @vitest-environment jsdom
import { createRawSnippet } from 'svelte';
import { describe, it } from 'vitest';
import type { Admin, Application } from '#lib/api/index.js';
import { ADMIN_API_IDENTIFIER } from '#lib/brand.js';
import {
	expectAccessible,
	expectAccessibleWithQueries,
	expectDescribed
} from '#lib/testing/a11y.js';
import CountryChecklist from './phone/CountryChecklist.svelte';
import PhoneField from './ui/PhoneField.svelte';
import PhoneChannels from './phone/PhoneChannels.svelte';
import ActivityTable from './activity/ActivityTable.svelte';
import IntrospectorList from './apis/IntrospectorList.svelte';
import ExchangeRuleList from './apis/ExchangeRuleList.svelte';
import ApplicationOverview from './applications/ApplicationOverview.svelte';
import ClientSetup from './applications/ClientSetup.svelte';
import CreatedApplication from './applications/CreatedApplication.svelte';
import ValueList from './applications/ValueList.svelte';
import Disclosure from './ui/Disclosure.svelte';
import MachineSetup from './applications/MachineSetup.svelte';
import QuickstartGuides from './applications/QuickstartGuides.svelte';
import { apiGuides, applicationGuides } from './applications/quickstarts';
import LogoutDeliveryList from './applications/LogoutDeliveryList.svelte';
import ProfilePicker from './applications/ProfilePicker.svelte';
import FlowTable from './flows/FlowTable.svelte';
import PermissionMatrix from './admins/PermissionMatrix.svelte';
import ErrorMessage from './layout/ErrorMessage.svelte';
import GateShell from './layout/GateShell.svelte';
import { NEW_FLOW } from './flows/steps';
import LogoField from './organization/LogoField.svelte';
import RoleCodes from './profile/RoleCodes.svelte';
import DomainProofList from './sso/DomainProofList.svelte';
import SSOSignInTab from './sso/SSOSignInTab.svelte';
import { SSOForm } from './sso/form.svelte';
import Avatar from './ui/Avatar.svelte';
import Button from './ui/Button.svelte';
import Checkbox from './ui/Checkbox.svelte';
import Panel from './ui/Panel.svelte';
import Alert from './ui/Alert.svelte';
import Badge from './ui/Badge.svelte';
import BrandLogo from './ui/BrandLogo.svelte';
import LinkButton from './ui/LinkButton.svelte';
import Note from './ui/Note.svelte';
import Skeleton from './ui/Skeleton.svelte';
import Spinner from './ui/Spinner.svelte';
import DataTable from './ui/DataTable.svelte';
import SessionTable from './sessions/SessionTable.svelte';
import EmptyState from './ui/EmptyState.svelte';
import MultiSelect from './ui/MultiSelect.svelte';
import DatePicker from './ui/DatePicker.svelte';
import IconButton from './ui/IconButton.svelte';
import Input from './ui/Input.svelte';
import SearchInput from './ui/SearchInput.svelte';
import SelectionBar from './ui/SelectionBar.svelte';
import PasswordInput from './ui/PasswordInput.svelte';
import SegmentedControl from './ui/SegmentedControl.svelte';
import Select from './ui/Select.svelte';
import SwitchField from './ui/SwitchField.svelte';
import TabList from './ui/TabList.svelte';
import Textarea from './ui/Textarea.svelte';

// axe walks a checkbox for every country: seconds here, several times that on CI.
const everyCountry = 30_000;

const text = (words: string) => createRawSnippet(() => ({ render: () => `<span>${words}</span>` }));

const admin = {
	id: '1',
	username: 'ada',
	email: 'ada@example.com',
	full_name: 'Ada Lovelace',
	first_name: 'Ada',
	last_name: 'Lovelace',
	avatar_url: '',
	status: 'active',
	roles: ['auditor', 'super_admin'],
	permissions: [],
	scoped_permissions: {},
	is_super_admin: true,
	mfa_enabled: true
} satisfies Admin;

describe('the panel is usable without seeing it', () => {
	it('the company logo: named, and as decoration', async () => {
		await expectAccessible(BrandLogo, { label: 'Avtotet' });
		await expectAccessible(BrandLogo, {});
	});

	for (const status of [404, 403, 500])
		it(`an error page for a ${status}`, () => expectAccessible(ErrorMessage, { status }));

	it("an application's logout notices: delivered, owed and given up", () =>
		expectAccessible(LogoutDeliveryList, {
			deliveries: [
				{
					id: '1',
					session_id: 's1',
					user_id: 'u1',
					status: 'delivered',
					attempts: 1,
					last_error: '',
					created_at: '2026-11-20T10:00:00Z',
					next_try_at: null,
					delivered_at: '2026-11-20T10:00:01Z'
				},
				{
					id: '2',
					session_id: 's2',
					user_id: 'u2',
					status: 'pending',
					attempts: 2,
					last_error: 'the application answered 503',
					created_at: '2026-11-20T10:00:00Z',
					next_try_at: '2026-11-20T10:01:00Z',
					delivered_at: null
				},
				{
					id: '3',
					session_id: 's3',
					user_id: 'u3',
					status: 'failed',
					attempts: 1,
					last_error: 'the application answered 400',
					created_at: '2026-11-20T10:00:00Z',
					next_try_at: null,
					delivered_at: null
				}
			]
		}));

	it("an API's token exchange rules: one rule, and the form to add another", () =>
		expectAccessible(ExchangeRuleList, {
			rules: [{ application_id: 'a', subject_application_id: 'b', scopes: ['orders:read'] }],
			applications: [
				{
					id: 'a',
					name: 'Billing',
					profile: 'machine',
					client_id: 'billing',
					confidential: true,
					listed: false
				},
				{
					id: 'b',
					name: 'Shop',
					profile: 'spa',
					client_id: 'shop',
					confidential: false,
					listed: false
				}
			],
			scopes: ['orders:read', 'orders:write'],
			editable: true,
			saving: false,
			onSave: () => {}
		}));

	it("an API's introspectors: one listed, one not, and a public client left out", () =>
		expectAccessible(IntrospectorList, {
			introspectors: [
				{
					id: '1',
					name: 'Orders backend',
					profile: 'machine',
					client_id: 'a1',
					confidential: true,
					listed: true
				},
				{
					id: '2',
					name: 'Shop',
					profile: 'web',
					client_id: 'b2',
					confidential: true,
					listed: false
				},
				{
					id: '3',
					name: 'Phone app',
					profile: 'native',
					client_id: 'c3',
					confidential: false,
					listed: false
				}
			],
			editable: true,
			saving: null,
			onChange: () => {}
		}));

	it('the logo picker with a logo uploaded', () =>
		expectAccessible(LogoField, {
			version: 'a1b2c3d4e5f60718',
			name: 'Acme',
			editable: true,
			onsaved: () => {}
		}));

	it("the logo picker showing the name's first letter, read only", () =>
		expectAccessible(LogoField, { version: '', name: 'Acme', editable: false, onsaved: () => {} }));

	it('the permissions, each marked granted or not by every role', () =>
		expectAccessible(PermissionMatrix, {
			total: 2,
			permissions: [
				{ name: 'users.read', group: 'Users', description: 'See users', scopable: false },
				{
					name: 'applications.write',
					group: 'Applications',
					description: 'Change applications',
					scopable: true
				}
			],
			roles: [
				{
					id: 'everything',
					name: 'super_admin',
					description: 'Everything',
					permissions: [],
					is_builtin: true,
					admin_count: 1,
					created_at: '',
					updated_at: ''
				},
				{
					id: 'support',
					name: 'support',
					description: '',
					permissions: ['users.read'],
					is_builtin: false,
					admin_count: 0,
					created_at: '',
					updated_at: ''
				}
			]
		}));

	it('the login flows, one with signing in closed', () =>
		expectAccessible(FlowTable, {
			flows: [
				{
					...NEW_FLOW,
					id: '1',
					name: 'Default sign-in',
					slug: 'default',
					is_default: true,
					applications: 0,
					planned: [],
					created_at: '',
					updated_at: ''
				},
				{
					...NEW_FLOW,
					id: '2',
					name: 'Staff',
					slug: 'staff',
					allow_sign_in: false,
					allow_registration: false,
					applications: 2,
					planned: [],
					created_at: '',
					updated_at: ''
				}
			],
			onOpen: () => {},
			empty: 'No flows yet.'
		}));

	it("one user's sessions, each with its own sign out", () =>
		expectAccessible(SessionTable, {
			sessions: [
				{
					id: 's1',
					ip: '203.0.113.7',
					user_agent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 14_0) Chrome/130.0',
					signed_in_at: '2026-12-01T09:00:00Z',
					expires_at: '2026-12-31T09:00:00Z',
					user: { id: 'u1', email: 'ada@example.com', name: 'Ada' }
				}
			],
			empty: 'Not signed in anywhere.',
			onEnd: () => {}
		}));

	it('a text input', () => expectAccessible(Input, { label: 'Name', value: '' }));

	it('a text input looking something up', () =>
		expectAccessible(Input, { label: 'Domain', value: 'example.com', loading: true }));

	it('a search box waiting for its results', () =>
		expectAccessible(SearchInput, { label: 'Search', value: 'ada', loading: true }));

	it('an icon button that is waiting', () =>
		expectAccessible(IconButton, { icon: 'ri-refresh-line', label: 'Refresh', loading: true }));

	it('a menu button, saying whether what it shows is open', async () => {
		// What it controls has to be in the page for aria-controls to name it.
		const sidebar = Object.assign(document.createElement('nav'), { id: 'sidebar' });
		document.body.append(sidebar);
		try {
			for (const expanded of [true, false])
				await expectAccessible(IconButton, {
					icon: 'ri-menu-line',
					label: 'Menu',
					expanded,
					controls: 'sidebar'
				});
		} finally {
			sidebar.remove();
		}
	});

	it('the sign-in frame, under the company logo', () =>
		expectAccessible(
			GateShell,
			{
				title: 'Admin panel',
				description: 'Sign in to the admin panel',
				children: text('The form')
			},
			{ page: true }
		));

	it('the bar over a selection of rows', () =>
		expectAccessible(SelectionBar, {
			count: 3,
			noun: 'user',
			onReset: () => {},
			children: createRawSnippet(() => ({ render: () => '<button type="button">Delete</button>' }))
		}));

	it("a connection's sign-in settings, trusting the provider's second factor", () =>
		expectAccessible(SSOSignInTab, {
			form: Object.assign(new SSOForm(), {
				name: 'Acme',
				domains: ['acme.com'],
				secondFactor: 'provider'
			}),
			readOnly: false
		}));

	it("a SAML connection's authentication contexts", () =>
		expectAccessible(SSOSignInTab, {
			form: Object.assign(new SSOForm(), {
				name: 'Globex',
				protocol: 'saml',
				domains: ['globex.com'],
				secondFactor: 'provider',
				mfaContexts: 'urn:example:mfa'
			}),
			readOnly: false
		}));

	it("a connection's domain proofs: proved and waiting for its record", () =>
		expectAccessible(DomainProofList, {
			proofs: [
				{
					domain: 'acme.com',
					proved: true,
					method: 'dns',
					record_name: '_x-challenge.acme.com',
					record_value: 'x-domain-verification=abc',
					verified_at: '2026-10-01T00:00:00Z',
					checked_at: '2026-10-01T00:00:00Z'
				},
				{
					domain: 'acme.org',
					proved: false,
					method: '',
					record_name: '_x-challenge.acme.org',
					record_value: 'x-domain-verification=def',
					verified_at: null,
					checked_at: null
				}
			],
			canWrite: true,
			oncheck: () => {}
		}));

	it('a text input with a hint and an error', () =>
		expectAccessible(Input, {
			label: 'Slug',
			value: 'a b',
			hint: 'Lower case',
			error: 'Not a slug'
		}));

	it('a password input', () =>
		expectAccessible(PasswordInput, { label: 'Password', value: '', hint: 'At least 10' }));

	it('a switch', () =>
		expectAccessible(SwitchField, {
			label: 'Default role',
			description: 'Given to every new user.',
			checked: true
		}));

	it('a button', () => expectAccessible(Button, { children: text('Save') }));

	it("an administrator's avatar, initials standing in for a picture", () =>
		expectAccessible(Avatar, { name: 'Ada Lovelace' }));

	it('a select of several choices, some on', () =>
		expectAccessible(MultiSelect, {
			label: 'Kind',
			placeholder: 'Every kind',
			clearable: true,
			options: [
				{ value: 'access', label: 'Sign-ins' },
				{ value: 'users', label: 'Users' }
			],
			value: ['access', 'users']
		}));

	it('the log, each entry opened in full', () =>
		expectAccessible(ActivityTable, {
			onOpen: () => {},
			events: [
				{
					id: '1',
					action: 'user.login_failed',
					actor: 'ada@example.com',
					actor_type: 'user',
					ip: '10.0.0.1',
					user_agent: 'Mozilla/5.0 (Macintosh) Chrome/131.0',
					target: { type: 'user', id: 'u-1', name: 'ada@example.com' },
					detail: 'wrong password',
					created_at: '2026-11-26T10:00:00Z'
				}
			]
		}));

	it('a button that is waiting', () =>
		expectAccessible(Button, { loading: true, children: text('Saving') }));

	it('a button in every variant', async () => {
		for (const variant of ['solid', 'subtle', 'outline', 'ghost', 'plain', 'link'] as const)
			await expectAccessible(Button, {
				variant,
				colorPalette: 'danger' as const,
				children: text('Remove')
			});
	});

	it('a link shaped like a button', () =>
		expectAccessible(LinkButton, { href: '/next', block: true, children: text('Continue') }));

	it('a disabled link shaped like a button', () =>
		expectAccessible(LinkButton, { href: '/next', disabled: true, children: text('Continue') }));

	it('a panel with a description, a status and actions', () =>
		expectAccessible(Panel, {
			title: 'Password',
			description: 'Changing it signs you out elsewhere',
			icon: 'ri-lock-line',
			meta: text('On'),
			footer: text('Save'),
			children: text('Fields')
		}));

	it('a panel whose list meets its edges', () =>
		expectAccessible(Panel, { title: 'Sessions', flush: true, children: text('Rows') }));

	it('a checkbox', () =>
		expectAccessible(Checkbox, { checked: true, onChange: () => {}, label: 'Select this row' }));

	it('a spinner that says what it waits for', () =>
		expectAccessible(Spinner, { label: 'Loading', size: 'lg' }));

	it('the phone channels, one stored and one not', { timeout: everyCountry }, () =>
		expectAccessibleWithQueries(PhoneChannels, {
			settings: {
				phone: {
					channels: ['telegram'],
					has_telegram_token: true,
					has_whatsapp_token: false,
					telegram_enabled: true,
					whatsapp_enabled: false,
					whatsapp_language: 'en',
					whatsapp_phone_number_id: '',
					whatsapp_template: '',
					countries: ['KG', 'KZ'],
					default_country: 'KG',
					has_whatsapp_app_secret: true,
					whatsapp_callback_url: 'https://id.example.com/webhooks/whatsapp',
					whatsapp_verify_token: 'b0RCkJm2p3xQ9vTtq1Hk3uK8Zr5Yw2Nn4Lc7Ae6Sd1F',
					whatsapp_reported_at: '2026-12-07T10:00:00Z',
					whatsapp_failure: '131026 Message undeliverable',
					whatsapp_failed_at: '2026-12-07T10:00:00Z',
					whatsapp_template_languages: { ru: 'ru' }
				}
			},
			languages: [
				{ code: 'en', name: 'English', is_default: true },
				{ code: 'ru', name: 'Russian', is_default: false }
			].map((language) => ({
				...language,
				apps: ['id' as const],
				base: false,
				built_in: true,
				coverage: {},
				is_enabled: true,
				missing: {},
				native_name: language.name,
				position: 0,
				updated_at: '2026-12-07T10:00:00Z'
			}))
		})
	);

	it('the countries a number may be from', { timeout: everyCountry }, () =>
		expectAccessible(CountryChecklist, { value: ['KG'] })
	);

	it('a phone number field', () =>
		expectAccessible(PhoneField, { label: 'Phone', value: '+996555123456' }));

	it('the shape of what is loading', () => expectAccessible(Skeleton, { lines: 3 }));

	it('a badge with an icon', () =>
		expectAccessible(Badge, {
			tone: 'success',
			icon: 'ri-check-line',
			children: text('Verified')
		}));

	it('an alert in every tone', async () => {
		for (const tone of ['danger', 'warning', 'info', 'success'] as const)
			await expectAccessible(Alert, { tone, children: text('Something happened') });
	});

	it('a note', () =>
		expectAccessible(Note, { boxed: true, align: 'center', children: text('Hint') }));

	it('tabs', () =>
		expectAccessible(TabList, {
			label: 'Kinds of role',
			value: 'global',
			tabs: [
				{ value: 'global', label: 'Global roles', icon: 'ri-global-line', count: 3 },
				{ value: 'application', label: 'Application roles', icon: 'ri-apps-line', count: 0 }
			]
		}));

	it('an empty state', () =>
		expectAccessible(EmptyState, { icon: 'ri-links-line', title: 'No connections yet' }));

	it("an administrator's roles", () => expectAccessible(RoleCodes, { admin }));
});

describe('a field tells a screen reader what its hint says', () => {
	const hint = 'Space separated.';

	it('a switch', () =>
		expectDescribed(SwitchField, { label: 'Sync roles', description: hint, checked: false }, hint));
	it('an input', () => expectDescribed(Input, { label: 'Scopes', value: '', hint }, hint));
	it('a password', () =>
		expectDescribed(PasswordInput, { label: 'Secret', value: '', hint }, hint));
	it('a text area', () => expectDescribed(Textarea, { label: 'Metadata', value: '', hint }, hint));
	it('a select', () =>
		expectDescribed(
			Select,
			{ label: 'Matching', value: 'link', options: ['link', 'deny'], hint },
			hint
		));
	it('a date', () => expectDescribed(DatePicker, { label: 'Expires', value: '', hint }, hint));
	it("an error, which takes the hint's place", () =>
		expectDescribed(Input, { label: 'Scopes', value: '', hint, error: 'Too many.' }, 'Too many.'));
	it("a select's error", () =>
		expectDescribed(
			Select,
			{ label: 'Matching', value: 'link', options: ['link', 'deny'], hint, error: 'Pick one.' },
			'Pick one.'
		));
	it("a date's error", () =>
		expectDescribed(
			DatePicker,
			{ label: 'Expires', value: '', hint, error: 'Too soon.' },
			'Too soon.'
		));

	const created = {
		id: 'app-1',
		name: 'Shop',
		profile: 'web',
		issuer: 'https://id.example.com',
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
		is_enabled: true,
		created_at: '2026-11-30T10:00:00Z',
		last_used_at: null
	} as unknown as Application;

	it('a new application, with its secret shown once', () =>
		expectAccessible(CreatedApplication, {
			application: created,
			secret: 'a-secret-shown-once',
			generated: null
		}));

	it('a new service, with its private key still to download', () =>
		expectAccessible(CreatedApplication, {
			application: {
				...created,
				profile: 'machine',
				grant_types: ['client_credentials'],
				redirect_uris: [],
				scopes: [],
				token_auth_method: 'private_key_jwt'
			} as unknown as Application,
			secret: '',
			generated: {
				kid: 'k1',
				publicKey: { kty: 'EC', crv: 'P-256', x: 'x', y: 'y', kid: 'k1' },
				privateKey: { kty: 'EC', kid: 'k1' }
			}
		}));

	it("an application's overview", () =>
		expectAccessible(ApplicationOverview, { application: created, onTab: () => {} }));

	it('values to copy', () =>
		expectAccessible(ValueList, {
			values: [
				{ label: 'Client ID', value: 'abc123', copy: 'client ID' },
				{ label: 'Client secret', value: 'shown-once', copy: 'client secret', secret: true }
			]
		}));

	it('advanced options, folded away', () =>
		expectAccessible(Disclosure, {
			title: 'Advanced',
			description: 'Grants and lifetimes',
			children: text('Inside')
		}));

	it('the kinds of application to choose from', () =>
		expectAccessible(ProfilePicker, { value: 'spa', onchange: () => {} }));

	it('what to give a new application, its secret included', () =>
		expectAccessible(ClientSetup, {
			application: {
				name: 'Shop',
				profile: 'web',
				issuer: 'https://id.example.com',
				client_id: 'abc123',
				has_secret: true,
				grant_types: ['authorization_code', 'refresh_token'],
				redirect_uris: ['https://shop.example.com/callback'],
				post_logout_redirect_uris: [],
				allowed_origins: [],
				scopes: ['openid', 'email'],
				token_auth_method: 'client_secret_basic',
				require_pushed_authorization_requests: false
			} as unknown as Application,
			secret: 'a-secret-shown-once'
		}));

	const machine = {
		name: 'Nightly job',
		profile: 'machine',
		issuer: 'https://id.example.com',
		client_id: 'job-1',
		jwks: null,
		jwks_uri: ''
	} as unknown as Application;
	const adminApi = {
		id: 'api-1',
		name: 'Admin API',
		identifier: ADMIN_API_IDENTIFIER,
		authorized: true,
		enforce_roles: false,
		scopes: [{ id: 's-1', name: 'users.read', description: '', allowed: true, is_default: true }]
	};
	const machineCases: {
		name: string;
		access: (typeof adminApi)[] | undefined;
		keyed: boolean;
		secret?: string;
	}[] = [
		{ name: 'how a service connects, with its key and an API', access: [adminApi], keyed: true },
		{ name: 'a service with no key and no API yet', access: [], keyed: false },
		{ name: 'a service while its APIs load', access: undefined, keyed: false },
		{
			name: 'a server with its secret just made',
			access: [adminApi],
			keyed: false,
			secret: 'shown-once'
		}
	];
	for (const tt of machineCases) {
		it(tt.name, () =>
			expectAccessible(MachineSetup, {
				application: tt.keyed
					? ({
							...machine,
							token_auth_method: 'private_key_jwt',
							jwks_uri: 'https://jobs.example.com/jwks.json'
						} as Application)
					: machine,
				secret: tt.secret,
				access: tt.access,
				adminApiUrl: 'https://admin.example.com/api/v1/admin'
			})
		);
	}

	it("an application's quickstart, in every language it fits", () =>
		expectAccessible(QuickstartGuides, {
			guides: applicationGuides({
				profile: 'web',
				issuer: 'https://id.example.com',
				clientId: 'abc123',
				authMethod: 'client_secret_basic',
				redirectUri: 'https://shop.example.com/callback',
				postLogoutUri: '',
				scopes: ['openid', 'email'],
				resource: 'https://api.example.com/orders',
				apiScopes: ['orders:read']
			})
		}));

	it("an API's quickstart", () =>
		expectAccessible(QuickstartGuides, {
			guides: apiGuides({
				issuer: 'https://id.example.com',
				identifier: 'https://api.example.com/orders',
				algorithm: 'RS256',
				scopes: ['orders:read']
			}),
			title: 'Check its tokens'
		}));

	it('an empty list, with what to do next', () =>
		expectAccessible(DataTable, {
			columns: [{ key: 'name', label: 'Name' }],
			rows: [],
			empty: 'No applications yet.',
			emptyHint: 'Register an application to let it sign its users in here.',
			emptyAction: text('New application'),
			row: text('')
		}));

	it('a range to choose, one of a few', () =>
		expectAccessible(SegmentedControl, {
			label: 'Range',
			options: [
				{ value: '7', label: '7 days' },
				{ value: '14', label: '14 days' },
				{ value: '30', label: '30 days', disabled: true }
			],
			value: '14',
			onChange: () => {}
		}));
});
