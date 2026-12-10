import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';

// The docs draw with the admin panel's design system, copied rather than shared (each app is
// independent). These hold the copy to the original, so a change made in one app and not the
// other fails here instead of drifting.

const docs = (path: string) => readFileSync(join(process.cwd(), path), 'utf8');
const admin = (path: string) => readFileSync(join(process.cwd(), '../admin', path), 'utf8');

/** Every custom property a stylesheet's first :root block sets, by name. */
function rootTokens(css: string): Map<string, string> {
	const block = /:root \{([\s\S]*?)\n\}/.exec(css)?.[1] ?? '';
	const withoutComments = block.replace(/\/\*[\s\S]*?\*\//g, '');
	return new Map(
		[...withoutComments.matchAll(/(--[\w-]+):\s*([^;]+);/g)].map(([, name, value]) => [
			name,
			value.replace(/\s+/g, ' ').trim()
		])
	);
}

/** Each rule's declarations, by each of its selectors, wherever it sits (a media query too). */
function rules(css: string): Map<string, string[]> {
	const found = new Map<string, string[]>();
	const plain = css.replace(/\/\*[\s\S]*?\*\//g, '');
	for (const [, selector, body] of plain.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
		const declarations = body.replace(/\s+/g, ' ').trim();
		// A selector list is each of its selectors with the same declarations.
		for (const part of selector.split(',')) {
			const name = part.replace(/\s+/g, ' ').trim();
			found.set(name, [...(found.get(name) ?? []), declarations]);
		}
	}
	return found;
}

describe("the docs keep the admin panel's design system", () => {
	it("sets every one of the panel's tokens to the panel's value", () => {
		const panel = rootTokens(admin('src/lib/styles/themes.css'));
		const ours = rootTokens(docs('src/lib/styles/themes.css'));
		expect(panel.size).toBeGreaterThan(100);

		for (const [name, value] of panel) expect(ours.get(name), name).toBe(value);
	});

	it("draws buttons, tooltips and dialogs with the panel's own rules", () => {
		const panel = rules(admin('src/lib/styles/components.css'));
		const ours = rules(docs('src/lib/styles/components.css'));
		expect(ours.size).toBeGreaterThan(40);

		for (const [selector, bodies] of ours)
			for (const body of bodies) expect(panel.get(selector) ?? [], selector).toContain(body);
	});

	for (const file of ['Tooltip.svelte', 'Kbd.svelte', 'icon.ts'])
		it(`has the panel's ${file} as it is`, () => {
			expect(docs(`src/lib/components/ui/${file}`)).toBe(admin(`src/lib/components/ui/${file}`));
		});
});
