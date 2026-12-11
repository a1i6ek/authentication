import axe from 'axe-core';
import { mount, unmount, type Component } from 'svelte';
import { expect } from 'vitest';

// jsdom has no matchMedia, which the theme toggle reads; a test page prefers nothing.
window.matchMedia ??= (query: string) =>
	({
		matches: false,
		media: query,
		onchange: null,
		addEventListener: () => {},
		removeEventListener: () => {},
		dispatchEvent: () => false
	}) as unknown as MediaQueryList;

// Nor IntersectionObserver, which the contents watch for the heading in view.
globalThis.IntersectionObserver ??= class {
	readonly root = null;
	readonly rootMargin = '';
	readonly thresholds = [];
	observe() {}
	unobserve() {}
	disconnect() {}
	takeRecords() {
		return [];
	}
} as unknown as typeof IntersectionObserver;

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
 * is left out: jsdom lays nothing out, so it cannot be measured here.
 */
export async function expectAccessible<Props extends Record<string, unknown>>(
	component: Component<Props>,
	props: Props
): Promise<void> {
	const target = document.createElement('main');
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
