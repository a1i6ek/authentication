/**
 * The sign-in pages' brand: their fallback mark, their favicon, and every name they build from the
 * slug. The admin panel keeps its own (web/admin/src/lib/brand.ts) and the server its own
 * (internal/brand); internal/brand's tests hold the three to the same slug and to the cookie names
 * the server reads back.
 *
 * What people read is the organisation's: its name, logo, terms and privacy links, which an
 * administrator sets in the admin panel. These pages never name a product.
 */
import favicon from '#lib/assets/favicon.svg';

export const BRAND = {
	/** What the names below are built from, and the recovery codes' file name: lower-case letters
	    and digits, as the server's. */
	slug: 'id',

	/** The company whose wordmark (BrandLogo) heads the account pages, as a screen reader names it. */
	company: 'Avtotet',

	/** The mark drawn where there is no logo: a Remix Icon class. */
	icon: 'ri-shield-keyhole-line',

	/** Imported, so Vite builds it into the app and the URL works in production. */
	favicon
} as const;

export const COOKIES = {
	/** The user's session at the server. Set by the API, HttpOnly: this app
	    never reads it; the browser sends it with every API call. Over https
	    it is the __Host- one, which no sibling subdomain can plant. */
	session: `${BRAND.slug}_user_session`,
	secureSession: `__Host-${BRAND.slug}_user_session`,

	theme: `${BRAND.slug}-account-theme`,

	language: `${BRAND.slug}-account-language`
} as const;

export const LANGUAGE_DEPENDENCY = `${BRAND.slug}:language` as const;
