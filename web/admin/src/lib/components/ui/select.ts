import type { SelectPositioningOptions } from '@ark-ui/svelte/select';
import { fieldAnchor } from './field';
import type { IconName } from './icon';

export type SelectOption<Value extends string = string> = {
	value: Value;
	label?: string;
	description?: string;
	icon?: IconName;
	disabled?: boolean;
};

/**
 * A select's label points at the hidden native select that carries its value in forms, so a click on
 * it would open the browser's own list. It opens the select's own list instead, as a click on the
 * field does. Ark focuses the trigger first; a disabled or read-only select stays shut.
 */
export function openFromLabel(event: MouseEvent): void {
	event.preventDefault();
	openFrom(event.currentTarget as HTMLElement);
}

/**
 * A click on a select's box around its label and trigger (its padding) opens it too, so the whole
 * box is one target. Keyboard users reach the trigger itself.
 */
export function openFromBox(event: MouseEvent): void {
	if (event.target === event.currentTarget) openFrom(event.currentTarget as HTMLElement);
}

function openFrom(element: HTMLElement): void {
	const root = element.closest('[data-scope="select"][data-part="root"]');
	const trigger = root?.querySelector<HTMLButtonElement>(
		'[data-scope="select"][data-part="trigger"]'
	);
	if (!trigger || trigger.disabled || trigger.dataset.readonly !== undefined) return;
	trigger.click();
}

/**
 * Where a select's list opens: below its whole field, as wide as it, not only the trigger, which
 * starts after an inline label.
 */
export const listPositioning: SelectPositioningOptions = {
	sameWidth: true,
	gutter: 4,
	getAnchorRect: fieldAnchor
};
