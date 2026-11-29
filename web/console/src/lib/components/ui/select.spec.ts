// @vitest-environment jsdom
import { describe, expect, it, vi } from 'vitest';
import { fieldAnchor } from './field';
import { openFromBox, openFromLabel } from './select';

/** A select as Ark renders it: a root holding the field box, its label and its trigger. */
function select(trigger: { disabled?: boolean; readOnly?: boolean } = {}) {
	document.body.innerHTML = `
		<div data-scope="select" data-part="root">
			<div class="field-box">
				<label data-scope="select" data-part="label" for="hidden">Kind</label>
				<button data-scope="select" data-part="trigger" ${trigger.disabled ? 'disabled' : ''}
					${trigger.readOnly ? 'data-readonly' : ''}>Every kind</button>
			</div>
			<select id="hidden" aria-hidden="true"></select>
		</div>`;
	const box = document.querySelector<HTMLElement>('.field-box')!;
	const label = document.querySelector<HTMLElement>('label')!;
	const button = document.querySelector<HTMLButtonElement>('button')!;
	const opened = vi.fn();
	button.addEventListener('click', opened);
	return { box, label, button, opened };
}

function clickOn(element: HTMLElement, handler: (event: MouseEvent) => void): MouseEvent {
	const event = new MouseEvent('click', { bubbles: true, cancelable: true });
	element.addEventListener('click', handler, { once: true });
	element.dispatchEvent(event);
	return event;
}

describe("a select's label", () => {
	it("opens the select's own list, never the hidden native one", () => {
		const { label, opened } = select();
		const event = clickOn(label, openFromLabel);

		expect(event.defaultPrevented).toBe(true);
		expect(opened).toHaveBeenCalledOnce();
	});

	it.each([
		['disabled', { disabled: true }],
		['read-only', { readOnly: true }]
	])('leaves a %s select shut', (_, state) => {
		const { label, opened } = select(state);
		const event = clickOn(label, openFromLabel);

		expect(event.defaultPrevented).toBe(true);
		expect(opened).not.toHaveBeenCalled();
	});
});

describe("a select's box", () => {
	it('opens the list from its padding', () => {
		const { box, opened } = select();
		clickOn(box, openFromBox);

		expect(opened).toHaveBeenCalledOnce();
	});

	it('leaves clicks on what is inside it to them', () => {
		const { box, button, opened } = select();
		box.addEventListener('click', openFromBox);
		button.click();

		expect(opened).toHaveBeenCalledOnce();
	});
});

describe("a field's popup", () => {
	it('is placed from the whole field box, not the trigger inside it', () => {
		const { box, button } = select();
		const rect = new DOMRect(10, 20, 300, 32);
		box.getBoundingClientRect = () => rect;

		expect(fieldAnchor(button)).toBe(rect);
		expect(fieldAnchor(null)).toBeNull();
	});
});
