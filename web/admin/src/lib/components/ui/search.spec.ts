// @vitest-environment jsdom
import '#lib/testing/a11y.js';
import { flushSync, mount, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import SearchInput from './SearchInput.svelte';

let mounted: Record<string, unknown> | undefined;

afterEach(() => {
	if (mounted) unmount(mounted);
	mounted = undefined;
	document.body.innerHTML = '';
});

function search(value: string) {
	const oninput = vi.fn();
	mounted = mount(SearchInput, {
		target: document.body,
		props: { label: 'Search', value, oninput }
	});
	flushSync();
	const input = document.querySelector<HTMLInputElement>('input')!;
	const clearButton = () =>
		document.querySelector<HTMLButtonElement>('[aria-label="Clear search"]');
	return { input, clearButton, oninput };
}

describe('a search box', () => {
	it('offers no clear button while it is empty', () => {
		expect(search('').clearButton()).toBeNull();
	});

	it('empties itself with its clear button, as typing would, and keeps the cursor', () => {
		const { input, clearButton, oninput } = search('ada');
		clearButton()!.click();
		flushSync();

		expect(input.value).toBe('');
		expect(oninput).toHaveBeenCalledOnce();
		expect(document.activeElement).toBe(input);
		expect(clearButton()).toBeNull();
	});

	it('empties itself with Escape', () => {
		const { input, oninput } = search('ada');
		input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
		flushSync();

		expect(input.value).toBe('');
		expect(oninput).toHaveBeenCalledOnce();
	});
});
