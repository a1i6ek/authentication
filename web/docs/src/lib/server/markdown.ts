import { Marked, type Tokens } from 'marked';
import { createCssVariablesTheme, createHighlighterCore, type HighlighterCore } from 'shiki/core';
import { createJavaScriptRegexEngine } from 'shiki/engine/javascript';
import type { Heading } from '#lib/content.js';
import type { Text } from '#lib/i18n.js';

/** The grammars a code block may name. Anything else is shown as plain text. */
const GRAMMARS = {
	bash: () => import('shiki/langs/bash.mjs'),
	sh: () => import('shiki/langs/shellscript.mjs'),
	json: () => import('shiki/langs/json.mjs'),
	http: () => import('shiki/langs/http.mjs'),
	go: () => import('shiki/langs/go.mjs'),
	ts: () => import('shiki/langs/typescript.mjs'),
	js: () => import('shiki/langs/javascript.mjs')
} as const;

const LANGUAGE_NAMES: Record<string, string> = {
	bash: 'Shell',
	sh: 'Shell',
	json: 'JSON',
	http: 'HTTP',
	go: 'Go',
	ts: 'TypeScript',
	js: 'JavaScript'
};

const SHIKI_IDS: Record<keyof typeof GRAMMARS, string> = {
	bash: 'bash',
	sh: 'shellscript',
	json: 'json',
	http: 'http',
	go: 'go',
	ts: 'typescript',
	js: 'javascript'
};

let loading: Promise<HighlighterCore> | undefined;

/** One highlighter for the whole build, colouring tokens with the theme's --syntax-* names. */
function highlighter(): Promise<HighlighterCore> {
	loading ??= createHighlighterCore({
		themes: [createCssVariablesTheme({ name: 'docs', variablePrefix: '--syntax-' })],
		langs: Object.values(GRAMMARS).map((load) => load()),
		engine: createJavaScriptRegexEngine()
	});
	return loading;
}

const METHODS = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE'];

/** The callouts a blockquote may open with, as GitHub writes them: `> [!NOTE]`. */
const MESSAGES: Record<string, { kind: string; icon: string }> = {
	NOTE: { kind: 'info', icon: 'ri-information-fill' },
	TIP: { kind: 'success', icon: 'ri-lightbulb-fill' },
	WARNING: { kind: 'warning', icon: 'ri-error-warning-fill' },
	DANGER: { kind: 'danger', icon: 'ri-alarm-warning-fill' }
};

export function escape(text: string): string {
	return text
		.replaceAll('&', '&amp;')
		.replaceAll('<', '&lt;')
		.replaceAll('>', '&gt;')
		.replaceAll('"', '&quot;')
		.replaceAll("'", '&#39;');
}

/** A heading's id: its words, lower-cased and joined by hyphens, in any alphabet. */
export function slugify(text: string): string {
	return (
		text
			.toLowerCase()
			.replace(/<[^>]*>/g, '')
			.replace(/&[a-z#0-9]+;/g, '')
			.replace(/[^\p{L}\p{N}\s_-]/gu, '')
			.trim()
			.replace(/\s+/g, '-')
			.replace(/-+/g, '-') || 'section'
	);
}

/** Text without its tags and entities, as search reads it. */
export function plain(html: string): string {
	return html
		.replace(/<[^>]*>/g, ' ')
		.replace(/&lt;/g, '<')
		.replace(/&gt;/g, '>')
		.replace(/&quot;/g, '"')
		.replace(/&#39;/g, "'")
		.replace(/&amp;/g, '&')
		.replace(/\s+/g, ' ')
		.trim();
}

/**
 * An article's HTML and its headings. Endpoints written as `GET /path` become a method lozenge
 * and the path; code blocks are highlighted and get a copy button; tables scroll on their own;
 * `> [!NOTE]` and its kin become section messages.
 */
export async function render(
	markdown: string,
	text: Text
): Promise<{ html: string; headings: Heading[] }> {
	const shiki = await highlighter();
	const headings: Heading[] = [];
	const taken = new Map<string, number>();

	const marked = new Marked({
		gfm: true,
		renderer: {
			heading({ tokens, depth }) {
				// `## Заголовок {#id}` names its own id, so a translation keeps the anchors of
				// the article it translates.
				const written = this.parser.parseInline(tokens);
				const named = /\s*\{#([a-z0-9_-]+)\}\s*$/.exec(written);
				const inner = named ? written.slice(0, named.index) : written;
				const base = named?.[1] ?? slugify(inner);
				const seen = taken.get(base) ?? 0;
				taken.set(base, seen + 1);
				const id = seen ? `${base}-${seen}` : base;

				if (depth === 2 || depth === 3) headings.push({ depth, id, text: plain(inner) });

				return (
					`<h${depth} id="${id}">${inner}` +
					`<a class="anchor" href="#${id}" aria-label="${escape(text.linkToSection)}">#</a>` +
					`</h${depth}>\n`
				);
			},

			code({ text: source, lang }) {
				const name = (lang ?? '').trim().split(/\s+/)[0] as keyof typeof GRAMMARS;
				const known = name in GRAMMARS;
				// A misspelt language would quietly lose its colours: the build stops instead.
				if (!known && name !== ('text' as string)) {
					throw new Error(
						`a code block in "${name || 'no'}" language: use ${Object.keys(GRAMMARS).join(', ')} or text`
					);
				}
				const body = known
					? shiki.codeToHtml(source, { lang: SHIKI_IDS[name], theme: 'docs' })
					: `<pre class="shiki"><code>${escape(source)}</code></pre>`;
				const label = known ? LANGUAGE_NAMES[name] : 'Text';

				return (
					`<div class="code-block"><div class="code-head"><span>${escape(label)}</span>` +
					`<button type="button" class="copy" data-copy data-copied="${escape(text.copied)}">` +
					`<i class="ri-file-copy-line" aria-hidden="true"></i><span>${escape(text.copy)}</span>` +
					`</button></div>${body}</div>\n`
				);
			},

			codespan({ text: raw }) {
				const code = escape(raw);
				const [method, ...rest] = code.split(' ');
				if (METHODS.includes(method) && rest.length === 1 && rest[0].startsWith('/')) {
					return (
						`<code class="endpoint"><span class="method method-${method.toLowerCase()}">` +
						`${method}</span>${rest[0]}</code>`
					);
				}
				return `<code>${code}</code>`;
			},

			table(token: Tokens.Table) {
				const cell = (value: Tokens.TableCell, tag: 'th' | 'td') =>
					`<${tag}>${this.parser.parseInline(value.tokens)}</${tag}>`;
				const head = token.header.map((value) => cell(value, 'th')).join('');
				const rows = token.rows
					.map((row) => `<tr>${row.map((value) => cell(value, 'td')).join('')}</tr>`)
					.join('\n');

				return (
					`<div class="table-wrap"><table><thead><tr>${head}</tr></thead>` +
					`<tbody>${rows}</tbody></table></div>\n`
				);
			},

			blockquote({ tokens }) {
				const inner = this.parser.parse(tokens);
				const match = /^<p>\[!(NOTE|TIP|WARNING|DANGER)\]\s*/.exec(inner);
				const message = MESSAGES[match?.[1] ?? 'NOTE'];
				const body = match ? `<p>${inner.slice(match[0].length)}` : inner;

				return (
					`<aside class="message message-${message.kind}">` +
					`<i class="${message.icon}" aria-hidden="true"></i><div>${body}</div></aside>\n`
				);
			}
		}
	});

	const html = await marked.parse(markdown);
	return { html, headings };
}
