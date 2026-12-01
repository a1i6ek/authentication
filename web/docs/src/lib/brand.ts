/**
 * The documentation's brand: what it calls the product, and its favicon. The other apps and the
 * server keep their own; internal/brand's tests hold them all to the same slug, and
 * `make rename` renames them.
 */
import favicon from '#lib/assets/favicon.svg';

export const BRAND = {
	name: 'Vard',
	slug: 'vard',

	/** Imported, so Vite builds it into the app and the URL works in production. */
	favicon
} as const;

/** A page's <title>: what it is, then the product. */
export function pageTitle(title: string): string {
	return `${title} · ${BRAND.name}`;
}
