<script lang="ts">
	import { resolve } from '$app/paths';
	import { LANGUAGES, TEXT, type Language, type Text } from '#lib/i18n.js';
	import Search from './Search.svelte';
	import ThemeToggle from './ThemeToggle.svelte';

	let {
		language,
		text,
		slug
	}: {
		language: Language;
		text: Text;
		/** The article open, so switching language keeps it; none on the home page. */
		slug?: string;
	} = $props();
</script>

<header>
	<div class="bar">
		<a class="home" href={resolve('/[lang=lang]', { lang: language })}>
			<span class="mark" aria-hidden="true"><i class="ri-book-open-line"></i></span>
			<span class="name">{text.title}</span>
		</a>

		<div class="search">
			<Search {language} {text} />
		</div>

		<nav class="languages" aria-label={text.language}>
			{#each LANGUAGES as lang (lang)}
				<a
					href={slug
						? resolve('/[lang=lang]/[slug]', { lang, slug })
						: resolve('/[lang=lang]', { lang })}
					hreflang={lang}
					{lang}
					aria-current={lang === language ? 'true' : undefined}
					title={TEXT[lang].languageName}>{lang.toUpperCase()}</a
				>
			{/each}
		</nav>

		<ThemeToggle {text} />
	</div>
</header>

<style>
	header {
		position: sticky;
		top: 0;
		z-index: 10;
		border-bottom: var(--nudge-1) solid var(--color-border);
		background: var(--color-surface);
	}

	.bar {
		display: flex;
		align-items: center;
		gap: var(--space-4);
		max-width: var(--content-max-width);
		height: var(--header-height);
		margin: 0 auto;
		padding: 0 var(--page-gutter);
	}

	.home {
		display: flex;
		flex: none;
		align-items: center;
		gap: var(--space-2);
		color: var(--color-text);
		text-decoration: none;
	}

	.mark {
		display: grid;
		place-items: center;
		width: var(--control-height);
		height: var(--control-height);
		border-radius: var(--radius-md);
		background: var(--color-brand);
		color: var(--color-brand-text);
		font-size: var(--icon-lg);
	}

	.name {
		font: var(--font-heading-md);
	}

	.search {
		display: flex;
		flex: 1;
		justify-content: flex-end;
		min-width: 0;
	}

	.languages {
		display: flex;
		flex: none;
		gap: var(--nudge-2);
		padding: var(--nudge-2);
		border-radius: var(--radius-md);
		background: var(--color-neutral);
	}

	.languages a {
		padding: var(--space-1) var(--space-2);
		border-radius: var(--radius-sm);
		color: var(--color-text-hint);
		font: var(--font-heading-xs);
		text-decoration: none;
	}

	.languages a:hover {
		color: var(--color-text);
	}

	.languages a[aria-current] {
		background: var(--color-surface);
		color: var(--color-selected-text);
		box-shadow: var(--shadow-raised);
	}

	@media (max-width: 40rem) {
		.name {
			display: none;
		}
	}
</style>
