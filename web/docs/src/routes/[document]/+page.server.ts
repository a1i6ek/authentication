import { error } from '@sveltejs/kit';
import { findDocument } from '#lib/documents.js';
import { reference } from '#lib/server/reference.js';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params }) => {
	const document = findDocument(params.document);
	if (!document) error(404, 'Not Found');

	return { title: document.title, reference: await reference(document) };
};
