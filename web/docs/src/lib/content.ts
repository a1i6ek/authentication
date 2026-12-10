import type { Section } from '#lib/i18n.js';

/** A heading in an article, for its "On this page" list. */
export type Heading = { depth: 2 | 3; id: string; text: string };

/** What the sidebar, the home page and the neighbours' links need of an article. */
export type PageSummary = {
	slug: string;
	title: string;
	description: string;
	section: Section;
	order: number;
	/** A Remix Icon class, shown on the home page's cards. */
	icon: string;
};

/** An article as a page shows it: its HTML is written at build time. */
export type Page = PageSummary & { html: string; headings: Heading[] };

/** One section of the sidebar, with its articles in order. */
export type NavSection = { section: Section; pages: PageSummary[] };

/** What search looks through for one article. */
export type SearchEntry = {
	slug: string;
	title: string;
	description: string;
	headings: string[];
	text: string;
};
