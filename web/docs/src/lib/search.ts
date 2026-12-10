import type { SearchEntry } from '#lib/content.js';

export type SearchResult = { slug: string; title: string; snippet: string };

const WEIGHTS = { title: 10, heading: 5, description: 3, text: 1 };

/** How far either side of the first match a snippet reaches. */
const SNIPPET_REACH = 60;

/**
 * The articles holding every word of the query, best first: a word in the title counts most,
 * then in a heading, the description and the text. Each result has a snippet of the text around
 * its first word, or its description when the text does not hold it.
 */
export function search(index: SearchEntry[], query: string, limit = 8): SearchResult[] {
	const words = query.toLowerCase().split(/\s+/).filter(Boolean);
	if (words.length === 0) return [];

	const scored = index.flatMap((entry) => {
		const title = entry.title.toLowerCase();
		const headings = entry.headings.map((heading) => heading.toLowerCase());
		const description = entry.description.toLowerCase();
		const text = entry.text.toLowerCase();

		let score = 0;
		for (const word of words) {
			const found =
				(title.includes(word) ? WEIGHTS.title : 0) +
				(headings.some((heading) => heading.includes(word)) ? WEIGHTS.heading : 0) +
				(description.includes(word) ? WEIGHTS.description : 0) +
				(text.includes(word) ? WEIGHTS.text : 0);
			if (found === 0) return [];
			score += found;
		}

		return [{ entry, score, at: text.indexOf(words[0]) }];
	});

	return scored
		.sort((a, b) => b.score - a.score || a.entry.title.localeCompare(b.entry.title))
		.slice(0, limit)
		.map(({ entry, at }) => ({
			slug: entry.slug,
			title: entry.title,
			snippet: at < 0 ? entry.description : snippet(entry.text, at)
		}));
}

function snippet(text: string, at: number): string {
	const start = Math.max(0, at - SNIPPET_REACH);
	const end = Math.min(text.length, at + SNIPPET_REACH * 2);
	return `${start > 0 ? '…' : ''}${text.slice(start, end).trim()}${end < text.length ? '…' : ''}`;
}
