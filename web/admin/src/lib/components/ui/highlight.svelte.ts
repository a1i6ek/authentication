import type { HighlighterCore } from 'shiki/core';

let loading: Promise<HighlighterCore> | undefined;

function load(): Promise<HighlighterCore> {
	loading ??= (async () => {
		const [{ createCssVariablesTheme, createHighlighterCore }, { createJavaScriptRegexEngine }] =
			await Promise.all([import('shiki/core'), import('shiki/engine/javascript')]);

		return createHighlighterCore({
			themes: [createCssVariablesTheme({ name: 'panel', variablePrefix: '--syntax-' })],
			langs: [import('shiki/langs/json.mjs')],
			engine: createJavaScriptRegexEngine()
		});
	})();
	return loading;
}

/** The grammars a code block may use, each loaded the first time it is shown. */
const grammars = {
	json: () => import('shiki/langs/json.mjs'),
	java: () => import('shiki/langs/java.mjs'),
	go: () => import('shiki/langs/go.mjs'),
	python: () => import('shiki/langs/python.mjs'),
	javascript: () => import('shiki/langs/javascript.mjs'),
	typescript: () => import('shiki/langs/typescript.mjs'),
	tsx: () => import('shiki/langs/tsx.mjs'),
	svelte: () => import('shiki/langs/svelte.mjs'),
	yaml: () => import('shiki/langs/yaml.mjs'),
	shellscript: () => import('shiki/langs/shellscript.mjs'),
	groovy: () => import('shiki/langs/groovy.mjs'),
	properties: () => import('shiki/langs/properties.mjs')
} as const;

export type CodeLanguage = keyof typeof grammars;

async function highlight(code: string, lang: CodeLanguage): Promise<string> {
	try {
		const highlighter = await load();
		if (!highlighter.getLoadedLanguages().includes(lang)) {
			await highlighter.loadLanguage(grammars[lang]());
		}
		return highlighter.codeToHtml(code, { lang, theme: 'panel' });
	} catch {
		return '';
	}
}

export function highlighted(
	source: () => string,
	language: () => CodeLanguage = () => 'json'
): { readonly html: string } {
	let html = $state('');

	$effect(() => {
		const code = source();
		const lang = language();
		let current = true;

		const frame = requestAnimationFrame(() => {
			void highlight(code, lang).then((result) => {
				if (current) html = result;
			});
		});

		return () => {
			current = false;
			cancelAnimationFrame(frame);
		};
	});

	return {
		get html() {
			return html;
		}
	};
}
