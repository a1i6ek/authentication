import { error } from '@sveltejs/kit';
import { entries as articles, page } from '#lib/server/content.js';
import type { EntryGenerator, PageServerLoad } from './$types';

export const entries: EntryGenerator = () => articles();

export const load: PageServerLoad = async ({ params }) => {
	const article = page(params.lang, params.slug);
	if (!article) error(404, 'Not found');

	return { page: await article };
};
