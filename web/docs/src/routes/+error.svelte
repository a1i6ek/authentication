<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { DEFAULT_LANGUAGE, isLanguage, TEXT } from '#lib/i18n.js';

	const language = $derived(
		isLanguage(page.params.lang ?? '') ? page.params.lang! : DEFAULT_LANGUAGE
	);
	const text = $derived(TEXT[language as keyof typeof TEXT]);
</script>

<svelte:head>
	<title>{text.notFoundTitle} · {text.title}</title>
</svelte:head>

<main>
	<p class="status">{page.status}</p>
	<h1>{text.notFoundTitle}</h1>
	<p>{text.notFoundText}</p>
	<a href={resolve('/[lang=lang]', { lang: language })}>{text.home}</a>
</main>

<style>
	main {
		max-width: var(--article-max-width);
		margin: 0 auto;
		padding: var(--space-8) var(--page-gutter);
	}

	.status {
		margin: 0;
		color: var(--color-text-hint);
		font: var(--font-heading-md);
	}

	h1 {
		margin: var(--space-2) 0;
		font: var(--font-display);
	}
</style>
