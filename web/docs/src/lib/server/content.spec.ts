import { describe, expect, it } from 'vitest';
import { LANGUAGES, SECTIONS, type Language } from '#lib/i18n.js';
import { navigation, page, pages, parseFrontMatter } from './content.js';

const [first, ...others] = LANGUAGES;

describe('the articles', () => {
	it.each(others)('are written in %s for every one in English, and nothing more', (language) => {
		expect(pages(language).map((p) => p.slug)).toEqual(pages(first).map((p) => p.slug));
	});

	it.each(others)('sit in the same place in %s as in English', (language) => {
		const place = (lang: Language) =>
			pages(lang).map(({ slug, section, order, icon }) => ({ slug, section, order, icon }));
		expect(place(language)).toEqual(place(first));
	});

	it.each(LANGUAGES)('fill every section of the sidebar in %s', (language) => {
		expect(navigation(language).map((group) => group.section)).toEqual([...SECTIONS]);
	});

	it.each(LANGUAGES)('in %s link only to articles and headings that exist', async (language) => {
		const broken: string[] = [];
		for (const { slug } of pages(language)) {
			const { html } = (await page(language, slug))!;
			for (const [, target, anchor] of html.matchAll(/href="\/([^"#]+)(?:#([^"]+))?"/g)) {
				const [lang, linked] = target.split('/');
				const article = lang === language ? await page(language, linked) : undefined;
				if (!article) broken.push(`${slug} → /${target}`);
				else if (anchor && !article.headings.some((heading) => heading.id === anchor)) {
					broken.push(`${slug} → /${target}#${anchor}`);
				}
			}
			for (const [, anchor] of html.matchAll(/href="#([^"]+)"/g)) {
				if (!html.includes(`id="${anchor}"`)) broken.push(`${slug} → #${anchor}`);
			}
		}
		expect(broken).toEqual([]);
	});

	it.each(LANGUAGES)('render in %s', async (language) => {
		for (const { slug } of pages(language)) {
			await expect(page(language, slug), slug).resolves.toBeDefined();
		}
	});
});

describe('front matter', () => {
	it.each([
		['title: Overview', 'Overview'],
		["title: 'Admin API: users'", 'Admin API: users'],
		['title: "Admin API: users"', 'Admin API: users'],
		["title: 'It''s here'", "It's here"]
	])('reads %s', (line, title) => {
		expect(parseFrontMatter(`---\n${line}\n---\nbody`).fields.title).toBe(title);
	});

	it('leaves a file without it as its body', () => {
		expect(parseFrontMatter('# Hello')).toEqual({ fields: {}, body: '# Hello' });
	});
});
