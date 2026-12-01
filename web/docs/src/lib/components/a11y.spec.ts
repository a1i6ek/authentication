// @vitest-environment jsdom
import { describe, it } from 'vitest';
import { expectAccessible } from '#lib/testing/a11y.js';
import Header from './Header.svelte';

describe('the documentation is usable without seeing it', () => {
	it('the header, on an API', () => expectAccessible(Header, { current: 'admin' }));

	it('the header, on no API', () => expectAccessible(Header, {}));
});
