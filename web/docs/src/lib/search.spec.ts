import { describe, expect, it } from 'vitest';
import type { SearchEntry } from '#lib/content.js';
import { search } from './search.js';

const entry = (slug: string, fields: Partial<SearchEntry>): SearchEntry => ({
	slug,
	title: slug,
	description: '',
	headings: [],
	text: '',
	...fields
});

const index = [
	entry('tokens', { title: 'Getting a token', text: 'The refresh token rotates on each use.' }),
	entry('sessions', { headings: ['Signing out'], text: 'A session is a browser signed in.' }),
	entry('roles', { description: 'Roles in tokens', text: 'Give users roles.' })
];

describe('search', () => {
	it('finds nothing for nothing', () => {
		expect(search(index, '   ')).toEqual([]);
	});

	it('ranks a title above a description above the text', () => {
		expect(search(index, 'token').map((result) => result.slug)).toEqual(['tokens', 'roles']);
	});

	it('needs every word', () => {
		expect(search(index, 'refresh rotates').map((result) => result.slug)).toEqual(['tokens']);
		expect(search(index, 'refresh signed')).toEqual([]);
	});

	it('ignores case and finds headings', () => {
		expect(search(index, 'SIGNING').map((result) => result.slug)).toEqual(['sessions']);
	});

	it('shows the text around the first word, or the description', () => {
		expect(search(index, 'rotates')[0].snippet).toBe('The refresh token rotates on each use.');
		expect(search(index, 'tokens', 1)[0].snippet).toBe('Roles in tokens');
	});

	it('cuts a long snippet at whole words', () => {
		const long = entry('long', {
			text: `${'alpha beta gamma '.repeat(10)}needle ${'delta epsilon zeta '.repeat(20)}`
		});
		const [result] = search([long], 'needle');
		expect(result.snippet).toMatch(/^…(alpha|beta|gamma) /);
		expect(result.snippet).toMatch(/ (delta|epsilon|zeta)…$/);
		expect(result.snippet).toContain('needle');
	});

	it('answers the same when asked again', () => {
		expect(search(index, 'token')).toEqual(search(index, 'token'));
	});
});
