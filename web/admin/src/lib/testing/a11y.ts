import axe from 'axe-core';
import { mount, tick, unmount, type Component } from 'svelte';
import { expect } from 'vitest';

// jsdom has no matchMedia, which the theme reads as soon as its module loads; a test page
// prefers nothing. Imported before the components, so it is there when they load.
window.matchMedia ??= (query: string) =>
	({
		matches: false,
		media: query,
		onchange: null,
		addEventListener: () => {},
		removeEventListener: () => {},
		dispatchEvent: () => false
	}) as unknown as MediaQueryList;

// Nor ResizeObserver, which a table watches for its edges; jsdom lays nothing out, so nothing
// would ever be reported.
globalThis.ResizeObserver ??= class {
	observe() {}
	unobserve() {}
	disconnect() {}
};

// axe runs one scan at a time. A test that times out leaves its scan going, and the next
// would fail on that rather than on its own component, so each scan waits for the last.
let lastScan: Promise<unknown> = Promise.resolve();

function scan(target: HTMLElement): Promise<axe.AxeResults> {
	const run = lastScan.then(() =>
		axe.run(target, { rules: { 'color-contrast': { enabled: false } } })
	);
	lastScan = run.catch(() => {});
	return run;
}

/**
 * Mounts a component in the test's document and fails on anything axe finds. Colour contrast
 * is left out: jsdom lays nothing out, so it cannot be measured here. A component sits in a
 * page's main landmark, unless it is the page's frame (`page`), which draws its own.
 */
export async function expectAccessible<Props extends Record<string, unknown>>(
	component: Component<Props>,
	props: Props,
	{ page = false }: { page?: boolean } = {}
): Promise<void> {
	const target = document.createElement(page ? 'div' : 'main');
	document.body.append(target);
	const mounted = mount(component, { target, props });

	try {
		const { violations } = await scan(target);
		const found = violations.map(
			(violation) =>
				`${violation.id}: ${violation.help} (${violation.nodes.map((node) => node.html).join(', ')})`
		);
		expect(found, `axe found:\n${found.join('\n')}`).toEqual([]);
	} finally {
		await unmount(mounted);
		target.remove();
	}
}

const controls =
	'input:not([type="hidden"]):not([aria-hidden="true"]), textarea, select:not([aria-hidden="true"]), [role="combobox"], [role="switch"]';

/**
 * Mounts a component and fails unless every control in it is described by the text: a hint
 * or description a screen reader is never told about is only seen (WCAG 2.2 1.3.1, 4.1.2).
 */
export async function expectDescribed<Props extends Record<string, unknown>>(
	component: Component<Props>,
	props: Props,
	text: string
): Promise<void> {
	const target = document.createElement('main');
	document.body.append(target);
	const mounted = mount(component, { target, props });
	// A part may learn after mounting which others are there (Ark's field its helper text).
	await tick();
	await new Promise((settled) => setTimeout(settled, 0));

	try {
		const found = [...target.querySelectorAll<HTMLElement>(controls)];
		expect(found.length, 'no control to describe').toBeGreaterThan(0);
		for (const control of found) {
			const description = (control.getAttribute('aria-describedby') ?? '')
				.split(/\s+/)
				.filter(Boolean)
				.map((id) => document.getElementById(id)?.textContent?.trim() ?? '')
				.join(' ');
			expect(description, `${control.outerHTML.slice(0, 120)} is not described`).toContain(text);
		}
	} finally {
		await unmount(mounted);
		target.remove();
	}
}

/** expectAccessible for a component that reads the query client, given one as the panel's
    layout gives it. */
export async function expectAccessibleWithQueries<Props extends Record<string, unknown>>(
	component: Component<Props>,
	props: Props
): Promise<void> {
	const { default: WithQueryClient } = await import('./WithQueryClient.svelte');
	return expectAccessible(WithQueryClient, {
		component: component as unknown as Component<Record<string, unknown>>,
		props
	});
}
