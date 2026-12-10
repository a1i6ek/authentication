import type { NavSection, Page, PageSummary, SearchEntry } from '#lib/content.js';
import { isLanguage, LANGUAGES, SECTIONS, TEXT, type Language, type Section } from '#lib/i18n.js';
import { plain, render } from './markdown.js';

/** Every article, by its path: src/content/<language>/<slug>.md. Read when the docs are built. */
const SOURCES = import.meta.glob('/src/content/*/*.md', {
	query: '?raw',
	import: 'default',
	eager: true
}) as Record<string, string>;

type Source = PageSummary & { language: Language; body: string };

/** The front matter between the first two `---` lines: `key: value`, one a line. */
export function parseFrontMatter(raw: string): { fields: Record<string, string>; body: string } {
	const match = /^---\n([\s\S]*?)\n---\n?/.exec(raw);
	if (!match) return { fields: {}, body: raw };

	const fields: Record<string, string> = {};
	for (const line of match[1].split('\n')) {
		const at = line.indexOf(':');
		if (at > 0) fields[line.slice(0, at).trim()] = unquote(line.slice(at + 1).trim());
	}
	return { fields, body: raw.slice(match[0].length) };
}

/** A value as YAML may quote it, for a colon inside: 'Admin API: users'. */
function unquote(value: string): string {
	const quoted = /^(['"])(.*)\1$/.exec(value);
	return quoted ? quoted[2].replace(quoted[1] === "'" ? /''/g : /\\"/g, quoted[1]) : value;
}

function isSection(value: string): value is Section {
	return (SECTIONS as readonly string[]).includes(value);
}

function read(): Source[] {
	return Object.entries(SOURCES).map(([path, raw]) => {
		const [, language, slug] = /\/src\/content\/([^/]+)\/([^/]+)\.md$/.exec(path) ?? [];
		const { fields, body } = parseFrontMatter(raw);
		const section = fields.section ?? '';

		if (!isLanguage(language)) throw new Error(`${path}: no such language`);
		if (!fields.title || !fields.description) throw new Error(`${path}: no title or description`);
		if (!isSection(section)) throw new Error(`${path}: section "${section}" is not in SECTIONS`);

		return {
			language,
			slug,
			title: fields.title,
			description: fields.description,
			section,
			order: Number(fields.order ?? 0),
			icon: fields.icon ?? 'ri-file-text-line',
			body
		};
	});
}

const sources = read();

const summary = ({ slug, title, description, section, order, icon }: Source): PageSummary => ({
	slug,
	title,
	description,
	section,
	order,
	icon
});

/** A language's articles, in the sidebar's order. */
export function pages(language: Language): PageSummary[] {
	return sources
		.filter((source) => source.language === language)
		.sort(
			(a, b) =>
				SECTIONS.indexOf(a.section) - SECTIONS.indexOf(b.section) ||
				a.order - b.order ||
				a.slug.localeCompare(b.slug)
		)
		.map(summary);
}

/** The sidebar: each section with its articles. */
export function navigation(language: Language): NavSection[] {
	const all = pages(language);
	return SECTIONS.map((section) => ({
		section,
		pages: all.filter((page) => page.section === section)
	})).filter((group) => group.pages.length > 0);
}

/** Every language and slug there is an article for, which the build prerenders. */
export function entries(): { lang: Language; slug: string }[] {
	return LANGUAGES.flatMap((lang) => pages(lang).map(({ slug }) => ({ lang, slug })));
}

const rendered = new Map<string, Promise<Page>>();

/** An article, rendered once per build; undefined when there is none. */
export function page(language: Language, slug: string): Promise<Page> | undefined {
	const source = sources.find((s) => s.language === language && s.slug === slug);
	if (!source) return undefined;

	const key = `${language}/${slug}`;
	let result = rendered.get(key);
	if (!result) {
		result = render(source.body, TEXT[language]).then(({ html, headings }) => ({
			...summary(source),
			html,
			headings
		}));
		rendered.set(key, result);
	}
	return result;
}

/** What search looks through, for every article of a language. */
export async function searchIndex(language: Language): Promise<SearchEntry[]> {
	return Promise.all(
		pages(language).map(async ({ slug }) => {
			const article = (await page(language, slug))!;
			return {
				slug,
				title: article.title,
				description: article.description,
				headings: article.headings.map((heading) => heading.text),
				text: plain(article.html.replace(/<div class="code-head">.*?<\/div>/g, ''))
			};
		})
	);
}
