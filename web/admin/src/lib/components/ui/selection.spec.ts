// @vitest-environment jsdom
import '#lib/testing/a11y.js';
import { createRawSnippet, flushSync, mount, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import SelectionBar from './SelectionBar.svelte';

let mounted: Record<string, unknown> | undefined;

afterEach(() => {
	if (mounted) unmount(mounted);
	mounted = undefined;
	document.body.innerHTML = '';
});

const actions = createRawSnippet(() => ({ render: () => '<button type="button">Delete</button>' }));

function bar(count: number, noun?: string) {
	const onReset = vi.fn();
	mounted = mount(SelectionBar, {
		target: document.body,
		props: { count, noun, onReset, children: actions }
	});
	flushSync();
	return { onReset, status: () => document.querySelector('[role="status"]')?.textContent };
}

const escape = (target: EventTarget = document.body) =>
	target.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));

describe('the selection bar', () => {
	it('is not shown while nothing is selected', () => {
		bar(0, 'user');
		expect(document.querySelector('[role="region"]')).toBeNull();
	});

	it.each([
		[1, 'user', '1 user selected'],
		[3, 'user', '3 users selected'],
		[2, undefined, '2 records selected']
	])('counts %i %s as "%s"', (count, noun, sentence) => {
		expect(bar(count, noun).status()?.replace(/\s+/g, ' ').trim()).toBe(sentence);
	});

	it('clears the selection from its close button', () => {
		const { onReset } = bar(2, 'user');
		document.querySelector<HTMLButtonElement>('[aria-label="Clear selection (Esc)"]')!.click();
		expect(onReset).toHaveBeenCalledOnce();
	});

	it('clears the selection on Escape', () => {
		const { onReset } = bar(2, 'user');
		escape();
		expect(onReset).toHaveBeenCalledOnce();
	});

	it('clears the selection on Escape from the checkbox just ticked', () => {
		const { onReset } = bar(2, 'user');
		const checkbox = document.body.appendChild(document.createElement('input'));
		checkbox.type = 'checkbox';
		escape(checkbox);
		expect(onReset).toHaveBeenCalledOnce();
	});

	it('leaves Escape to a field being typed in, or a dialog that is open', () => {
		const { onReset } = bar(2, 'user');
		const input = document.body.appendChild(document.createElement('input'));
		escape(input);
		const dialog = document.body.appendChild(document.createElement('div'));
		dialog.setAttribute('role', 'dialog');
		dialog.dataset.state = 'open';
		escape();
		expect(onReset).not.toHaveBeenCalled();
	});
});
