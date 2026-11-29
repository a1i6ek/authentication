import type {
	Application,
	ApplicationInput,
	ApplicationSettings,
	GrantType,
	Scope
} from '#lib/api/index.js';
import { androidApps, androidLines, blank, lines, profiles } from './applications';

const MINUTE = 60;
const DAY = 24 * 60 * MINUTE;

/** An application's Settings tab. Lists and lifetimes are edited as text (one URI a line, minutes
    and days) and turned back into the API's shape by `toInput`. How the application proves who it
    is belongs to its Credentials tab, and is never sent from here. */
export class ApplicationForm {
	input = $state<ApplicationSettings>(blank('web'));
	redirects = $state('');
	logoutRedirects = $state('');
	/** The origins a browser may call from for it, one a line. */
	origins = $state('');
	iosAppIds = $state('');
	android = $state('');
	accessMinutes = $state('60');
	idMinutes = $state('60');
	refreshDays = $state('30');
	refreshIdleDays = $state('14');
	kind = $derived(profiles[this.input.profile]);
	/** A machine client has no user: nothing to redirect and no ID token. */
	machine = $derived(this.input.profile === 'machine');
	/** A service in strict mode: it signs, and its tokens are bound to a key (ADR 0012). */
	strict = $derived(this.machine && this.input.token_auth_method === 'private_key_jwt');
	ready = $derived(this.input.name.trim() !== '');

	fill(from: Application | ApplicationSettings | null): void {
		const input = settingsOf(from);

		this.input = {
			...input,
			grant_types: [...input.grant_types],
			scopes: [...input.scopes],
			redirect_uris: [...input.redirect_uris],
			post_logout_redirect_uris: [...input.post_logout_redirect_uris]
		};
		this.redirects = input.redirect_uris.join('\n');
		this.logoutRedirects = input.post_logout_redirect_uris.join('\n');
		this.origins = (input.allowed_origins ?? []).join('\n');
		this.iosAppIds = (input.ios_app_ids ?? []).join('\n');
		this.android = androidLines(input.android_apps ?? []);
		this.accessMinutes = String(Math.round(input.access_token_lifetime / MINUTE));
		this.idMinutes = String(Math.round(input.id_token_lifetime / MINUTE));
		this.refreshDays = String(Math.round(input.refresh_token_lifetime / DAY));
		this.refreshIdleDays = String(Math.round(input.refresh_token_idle_lifetime / DAY));
	}

	setGrant(grant: GrantType, on: boolean): void {
		this.input.grant_types = toggled(this.input.grant_types, grant, on);
	}

	setScope(scope: Scope, on: boolean): void {
		this.input.scopes = toggled(this.input.scopes, scope, on);
	}

	/** What a save sends: every setting, and nothing of its credentials. */
	toInput(): ApplicationInput {
		const settings: ApplicationInput = { ...this.input };
		delete settings.token_auth_method;
		delete settings.jwks;
		delete settings.jwks_uri;
		delete settings.profile;
		return {
			...settings,
			name: this.input.name.trim(),
			description: this.input.description.trim(),
			backchannel_logout_uri: this.input.backchannel_logout_uri.trim(),
			redirect_uris: lines(this.redirects),
			post_logout_redirect_uris: lines(this.logoutRedirects),
			allowed_origins: this.machine ? [] : lines(this.origins),
			ios_app_ids: lines(this.iosAppIds),
			android_apps: androidApps(this.android),
			access_token_lifetime: Number(this.accessMinutes) * MINUTE,
			id_token_lifetime: Number(this.idMinutes) * MINUTE,
			refresh_token_lifetime: Number(this.refreshDays) * DAY,
			refresh_token_idle_lifetime: Number(this.refreshIdleDays) * DAY
		};
	}
}

function toggled<T extends string>(list: T[], value: T, on: boolean): T[] {
	if (on) return list.includes(value) ? list : [...list, value];
	return list.filter((item) => item !== value);
}

/** An application's settings and nothing else of it (its id, client ID, secret hint): what the form
    holds, and so all a save can send. */
function settingsOf(from: Application | ApplicationSettings | null): ApplicationSettings {
	const settings = blank(from?.profile ?? 'web');
	if (!from) return settings;
	for (const key of Object.keys(settings) as (keyof ApplicationSettings)[]) {
		if (from[key] !== undefined) (settings as Record<string, unknown>)[key] = from[key];
	}
	settings.login_flow_id = from.login_flow_id ?? '';
	return settings;
}
