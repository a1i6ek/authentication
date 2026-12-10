/**
 * The admin panel's brand: its fallback name and mark, its favicon, and every name it builds from the
 * slug. The sign-in pages keep their own (web/id/src/lib/brand.ts) and the server its own
 * (internal/brand); internal/brand's tests hold the three to the same slug and to the cookie names
 * the server reads back.
 *
 * The header carries the company's logo (BrandLogo: the wordmark, and its "A" alone when the sidebar
 * is folded). Page titles and the rest show the organisation's name and logo, set in Settings.
 */
import { page } from '$app/state';
import favicon from '#lib/assets/favicon.svg';

export const BRAND = {
	/** What the panel calls itself before it knows the organisation: its sign-in and setup. */
	name: 'Admin panel',

	/** The company whose logo (BrandLogo) heads the panel, as a screen reader names it. */
	company: 'Avtotet',

	/** What the names below are built from: lower-case letters and digits, as the server's. */
	slug: 'id',

	/** Imported, so Vite builds it into the app and the URL works in production. */
	favicon
} as const;

/** A page's <title>: its parts, most specific first, the empty ones left out, then the
    organisation's name, which the panel's layout loads (BRAND.name before it has). */
export function pageTitle(...parts: (string | null | undefined)[]): string {
	const organization = (page.data as { organization?: { name?: string } }).organization?.name;
	return [...parts, organization || BRAND.name].filter(Boolean).join(' · ');
}

export const COOKIES = {
	/** The API's session. Set by the API itself, HttpOnly: the panel never
	    reads it, it only passes it on from a server load. Over https it is
	    the __Host- one, which no sibling subdomain can plant. */
	session: `${BRAND.slug}_session`,
	secureSession: `__Host-${BRAND.slug}_session`,

	theme: `${BRAND.slug}-theme`,

	sidebar: `${BRAND.slug}-sidebar`,

	branches: `${BRAND.slug}-sidebar-closed`
} as const;

/** The admin API's identifier, the resource a machine client names to call it: as the server's
    brand.AdminAPIIdentifier builds it. */
export const ADMIN_API_IDENTIFIER = `urn:${BRAND.slug}:admin-api`;

/** Where the admin API answers: under this panel's own address. */
export const ADMIN_API_PATH = '/api/v1/admin';
