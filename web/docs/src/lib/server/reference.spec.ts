import { afterEach, describe, expect, it, vi } from 'vitest';
import { DOCUMENTS, findDocument, type ApiDocument } from '#lib/documents.js';

vi.mock('$app/env/private', () => ({
	API_URL: 'http://api.test',
	ID_URL: 'https://id.test',
	CONSOLE_URL: 'https://console.test'
}));

const { configure, inScript, reference } = await import('./reference');

const described = (summary: string) =>
	JSON.stringify({
		openapi: '3.1.0',
		info: { title: 'Orders', version: '1' },
		servers: [{ url: '/' }],
		paths: { '/orders': { get: { summary, responses: { 200: { description: 'OK' } } } } }
	});

/** Has the API answer with each of these in turn, the last one for good. */
function answers(...bodies: string[]) {
	const fetch = vi.fn(async (url: URL, init?: RequestInit) => {
		void [url, init];
		return new Response(bodies.length > 1 ? bodies.shift() : bodies[0]);
	});
	vi.stubGlobal('fetch', fetch);
	return fetch;
}

const [account, admin] = DOCUMENTS as readonly ApiDocument[];

afterEach(() => vi.unstubAllGlobals());

describe('reference', () => {
	it('has what the description says before any script runs', async () => {
		answers(described('List every order'));

		const [html] = (await reference(account)).split('<script type="application/json" id=');
		expect(html).toContain('List every order');
	});

	it("gives each API's own address, not this app's", async () => {
		answers(described('Where each API is'));

		expect(await reference(account)).toContain('https://id.test');
		expect(await reference(admin)).toContain('https://console.test');
	});

	it('is rendered again only when the description has changed', async () => {
		answers(described('First'), described('First'), described('Second'));

		const first = await reference(account);
		expect(await reference(account)).toBe(first);
		expect(await reference(account)).toContain('Second');
	});

	it("asks for the description alone, with nothing of the reader's", async () => {
		const fetch = answers(described('Asked for'));
		await reference(admin);

		expect(fetch).toHaveBeenCalledOnce();
		const [url, init] = fetch.mock.calls[0];
		expect(String(url)).toBe('http://api.test/api/v1/admin/openapi.json');
		expect(init?.headers).toBeUndefined();
		expect(init?.redirect).toBe('error');
	});

	it('answers 503 when the API refuses, and when it cannot be reached', async () => {
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('no', { status: 500 })));
		await expect(reference(account)).rejects.toMatchObject({ status: 503 });

		vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('fetch failed')));
		await expect(reference(account)).rejects.toMatchObject({ status: 503 });
	});

	it('works again after a description it could not read', async () => {
		answers('not JSON', described('Back again'));

		await expect(reference(account)).rejects.toThrow();
		expect(await reference(account)).toContain('Back again');
	});

	it('cannot have its configuration end the script it is in', async () => {
		answers(described('</script><script>alert(1)</script>'));

		const [, data] = (await reference(account)).split('id="configuration">');
		expect(data.match(/<\/?script/g)).toEqual(['</script']);
	});
});

describe('configure', () => {
	it('turns off what would send the description or a request anywhere', () =>
		expect(configure({}, 'https://id.test')).toMatchObject({
			agent: { disabled: true },
			telemetry: false,
			showDeveloperTools: 'never',
			hideClientButton: true,
			hideTestRequestButton: true
		}));

	it("puts each path's methods in the order they are read", () => {
		const operations = { delete: {}, get: {}, patch: {}, post: {}, put: {} };
		const { content } = configure({ paths: { '/orders': operations } }, '') as {
			content: { paths: Record<string, object> };
		};
		expect(Object.keys(content.paths['/orders'])).toEqual([
			'get',
			'post',
			'put',
			'patch',
			'delete'
		]);
	});

	it('names no proxy', () =>
		expect(configure({}, 'https://id.test')).not.toHaveProperty('proxyUrl'));
});

describe('inScript', () => {
	it('keeps the value', () => {
		const value = { text: '</script><!-- \u2028 & "quoted"' };
		expect(inScript(value)).not.toContain('<');
		expect(JSON.parse(inScript(value))).toEqual(value);
	});
});

describe('findDocument', () => {
	for (const slug of ['', 'nope', '..', 'admin/', '__proto__', 'http://elsewhere.test'])
		it(`has nothing for "${slug}"`, () => expect(findDocument(slug)).toBeUndefined());

	it('finds each description', () => {
		for (const document of DOCUMENTS) expect(findDocument(document.slug)).toBe(document);
	});
});
