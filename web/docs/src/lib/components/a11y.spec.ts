// @vitest-environment jsdom
import { describe, it } from 'vitest';
import type { NavSection, PageSummary } from '#lib/content.js';
import { TEXT } from '#lib/i18n.js';
import { expectAccessible } from '#lib/testing/a11y.js';
import BrandLogo from './BrandLogo.svelte';
import Header from './Header.svelte';
import Neighbours from './Neighbours.svelte';
import SearchDialog from './SearchDialog.svelte';
import Sidebar from './Sidebar.svelte';
import ThemeToggle from './ThemeToggle.svelte';
import Toc from './Toc.svelte';

const tokens: PageSummary = {
	slug: 'tokens',
	title: 'Getting a token',
	description: 'Every way to get an access token.',
	section: 'auth',
	order: 1,
	icon: 'ri-key-2-line'
};
const sessions: PageSummary = { ...tokens, slug: 'sessions', title: 'Sessions', order: 2 };
const navigation: NavSection[] = [{ section: 'auth', pages: [tokens, sessions] }];

describe('every component is accessible', () => {
	it('the company logo: named, and as decoration', async () => {
		await expectAccessible(BrandLogo, { label: 'Avtotet' });
		await expectAccessible(BrandLogo, {});
	});

	for (const language of ['en', 'ru'] as const) {
		const text = TEXT[language];

		it(`the header, in ${language}`, () =>
			expectAccessible(Header, {
				language,
				text,
				navigation,
				slug: 'tokens',
				menuOpen: false,
				onMenu: () => {}
			}));
		it(`the theme toggle, in ${language}`, () => expectAccessible(ThemeToggle, { text }));
		it(`the search, in ${language}`, () =>
			expectAccessible(SearchDialog, { language, text, navigation }));
		it(`the sidebar, closed and open as a panel, in ${language}`, async () => {
			await expectAccessible(Sidebar, {
				language,
				text,
				navigation,
				current: 'tokens',
				open: false,
				onClose: () => {}
			});
			await expectAccessible(Sidebar, {
				language,
				text,
				navigation,
				open: true,
				onClose: () => {}
			});
		});
		it(`the contents, in ${language}`, () =>
			expectAccessible(Toc, {
				text,
				headings: [
					{ depth: 2, id: 'before-you-start', text: 'Before you start' },
					{ depth: 3, id: 'refreshing-a-token', text: 'Refreshing a token' }
				]
			}));
		it(`the neighbours, in ${language}`, () =>
			expectAccessible(Neighbours, { language, text, previous: tokens, next: sessions }));
	}
});
