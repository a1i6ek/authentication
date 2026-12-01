/** An API description this app shows. */
export type ApiDocument = {
	slug: 'account' | 'admin';
	title: string;
	path: string;
};

/**
 * Every description, the first one shown at `/`. These paths are all this app ever asks of the
 * API: what is in an address only picks one of them, and never becomes part of a request.
 */
export const DOCUMENTS: readonly [ApiDocument, ...ApiDocument[]] = [
	{ slug: 'account', title: 'Account API', path: '/api/v1/account/openapi.json' },
	{ slug: 'admin', title: 'Admin API', path: '/api/v1/admin/openapi.json' }
];

export function findDocument(slug: string): ApiDocument | undefined {
	return DOCUMENTS.find((document) => document.slug === slug);
}
