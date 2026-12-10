import { describe, expect, it } from 'vitest';
import { TEXT } from '#lib/i18n.js';
import { plain, render, slugify } from './markdown.js';

const text = TEXT.en;

describe('rendering an article', () => {
	it('shows an endpoint as its method and path', async () => {
		const { html } = await render('`DELETE /api/v1/admin/users/:id`', text);
		expect(html).toContain(
			'<code class="endpoint"><span class="method method-delete">DELETE</span>/api/v1/admin/users/:id</code>'
		);
	});

	it.each([
		['`GET`', '<code>GET</code>'],
		['`GET /a /b`', '<code>GET /a /b</code>'],
		['`FETCH /a`', '<code>FETCH /a</code>'],
		['`a < b`', '<code>a &lt; b</code>']
	])('leaves %s as plain code', async (markdown, expected) => {
		expect((await render(markdown, text)).html).toContain(expected);
	});

	it('gives each heading an id, its own when it names one, and lists the h2 and h3', async () => {
		const { html, headings } = await render(
			'## Getting a token\n### Getting a token\n## Получение токена\n## Свой {#own-id}\n#### Deep',
			text
		);
		expect(headings).toEqual([
			{ depth: 2, id: 'getting-a-token', text: 'Getting a token' },
			{ depth: 3, id: 'getting-a-token-1', text: 'Getting a token' },
			{ depth: 2, id: 'получение-токена', text: 'Получение токена' },
			{ depth: 2, id: 'own-id', text: 'Свой' }
		]);
		expect(html).toContain('<h4 id="deep">');
	});

	it.each([
		['NOTE', 'message-info'],
		['TIP', 'message-success'],
		['WARNING', 'message-warning'],
		['DANGER', 'message-danger']
	])('makes a [!%s] quote a section message', async (kind, style) => {
		const { html } = await render(`> [!${kind}]\n> Read this.`, text);
		expect(html).toContain(`<aside class="message ${style}">`);
		expect(html).not.toContain(`[!${kind}]`);
		expect(html).toContain('Read this.');
	});

	it('colours a code block it knows, with a copy button in the page language', async () => {
		const { html } = await render('```bash\ncurl -s https://id.example.com\n```', TEXT.ru);
		expect(html).toContain('<span>Shell</span>');
		expect(html).toContain('data-copied="Скопировано"');
		expect(html).toContain('--syntax-token-');
	});

	it('escapes a plain text block', async () => {
		const { html } = await render('```text\n<script>\n```', text);
		expect(html).toContain('&lt;script&gt;');
		expect(html).not.toContain('<script>');
	});

	it.each(['```\nx\n```', '```shell\nx\n```'])(
		'refuses a block in no language it knows: %s',
		async (block) => {
			await expect(render(block, text)).rejects.toThrow(/code block/);
		}
	);

	it('wraps a table so it can scroll', async () => {
		const { html } = await render('| a |\n| - |\n| 1 |', text);
		expect(html).toContain('<div class="table-wrap"><table>');
	});
});

describe('slugify', () => {
	it.each([
		['Hello, world!', 'hello-world'],
		['An administrator&#39;s session', 'an-administrators-session'],
		['<code>GET</code> /oauth2/token', 'get-oauth2token'],
		['С закрытым ключом', 'с-закрытым-ключом'],
		['!!!', 'section']
	])('%s → %s', (heading, id) => {
		expect(slugify(heading)).toBe(id);
	});
});

describe('plain', () => {
	it('drops tags and reads entities', () => {
		expect(plain('<p>a &lt;b&gt; &amp; <em>c</em></p>')).toBe('a <b> & c');
	});
});
