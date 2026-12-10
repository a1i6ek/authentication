import { redirect } from '@sveltejs/kit';
import { resolve } from '$app/paths';
import { DEFAULT_LANGUAGE } from '#lib/i18n.js';

// The bare address opens the default language; the header switches to the other.
export function load(): never {
	redirect(308, resolve('/[lang=lang]', { lang: DEFAULT_LANGUAGE }));
}
