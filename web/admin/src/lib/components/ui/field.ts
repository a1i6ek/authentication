import type { SelectPositioningOptions } from '@ark-ui/svelte/select';

/**
 * Where a field's popup (a select's list, a date picker's calendar) is placed from: the whole field
 * box, not only its trigger or input, which starts after an inline label. Zag hands over the
 * element it would have used.
 */
export const fieldAnchor: NonNullable<SelectPositioningOptions['getAnchorRect']> = (element) => {
	if (!element) return null;
	const box = element instanceof Element ? element.closest('.field-box') : null;
	return (box ?? element).getBoundingClientRect();
};
