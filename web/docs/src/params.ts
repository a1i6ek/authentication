import { defineParams } from '@sveltejs/kit/params';
// Loaded by Node as the build starts, before Vite resolves #lib: a relative path, as written.
import { isLanguage } from './lib/i18n.ts';

export const params = defineParams({
	/** /en/…, /ru/…: a language the docs are written in. */
	lang: (param) => (isLanguage(param) ? param : undefined)
});
