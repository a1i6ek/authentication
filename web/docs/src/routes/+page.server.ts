import { redirect } from '@sveltejs/kit';
import { resolve } from '$app/paths';
import { DOCUMENTS } from '#lib/documents.js';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = () => {
	redirect(307, resolve('/[document]', { document: DOCUMENTS[0].slug }));
};
