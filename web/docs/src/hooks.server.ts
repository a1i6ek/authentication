import type { Handle } from '@sveltejs/kit/hooks';
import { DEFAULT_LANGUAGE, isLanguage } from '#lib/i18n.js';

// Runs as each page is prerendered: <html lang> is the language its address names, so a
// screen reader reads a Russian page as Russian.
export const handle: Handle = ({ event, resolve }) => {
	const first = event.url.pathname.split('/')[1] ?? '';
	const language = isLanguage(first) ? first : DEFAULT_LANGUAGE;

	return resolve(event, {
		transformPageChunk: ({ html }) => html.replace('%lang%', language)
	});
};
