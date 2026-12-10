import { json } from '@sveltejs/kit';
import { LANGUAGES } from '#lib/i18n.js';
import { searchIndex } from '#lib/server/content.js';
import type { EntryGenerator, RequestHandler } from './$types';

export const prerender = true;

export const entries: EntryGenerator = () => LANGUAGES.map((lang) => ({ lang }));

/** Every article's text, fetched once the reader starts a search. */
export const GET: RequestHandler = async ({ params }) => json(await searchIndex(params.lang));
