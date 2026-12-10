<script lang="ts">
	import { resolve } from '$app/paths';
	import type { PageSummary } from '#lib/content.js';
	import type { Language, Text } from '#lib/i18n.js';

	let {
		language,
		text,
		previous,
		next
	}: {
		language: Language;
		text: Text;
		previous?: PageSummary;
		next?: PageSummary;
	} = $props();
</script>

{#if previous || next}
	<nav class="neighbours" aria-label={text.moreArticles}>
		{#if previous}
			<a
				class="previous"
				href={resolve('/[lang=lang]/[slug]', { lang: language, slug: previous.slug })}
				rel="prev"
			>
				<span class="label"
					><i class="ri-arrow-left-line" aria-hidden="true"></i>{text.previous}</span
				>
				<span class="title">{previous.title}</span>
			</a>
		{/if}
		{#if next}
			<a
				class="next"
				href={resolve('/[lang=lang]/[slug]', { lang: language, slug: next.slug })}
				rel="next"
			>
				<span class="label">{text.next}<i class="ri-arrow-right-line" aria-hidden="true"></i></span>
				<span class="title">{next.title}</span>
			</a>
		{/if}
	</nav>
{/if}

<style>
	.neighbours {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: var(--space-4);
		margin-top: var(--space-7);
	}

	a {
		display: grid;
		gap: var(--space-1);
		padding: var(--space-3) var(--space-4);
		border: var(--nudge-1) solid var(--color-border);
		border-radius: var(--radius-lg);
		text-decoration: none;
	}

	a:hover {
		border-color: var(--color-selected-border);
	}

	.next {
		grid-column: 2;
		text-align: right;
	}

	.label {
		display: inline-flex;
		gap: var(--space-1);
		align-items: center;
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	.next .label {
		justify-content: flex-end;
	}

	.title {
		color: var(--color-link);
		font: var(--font-heading-sm);
	}
</style>
