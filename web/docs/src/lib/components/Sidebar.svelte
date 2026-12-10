<script lang="ts">
	import { resolve } from '$app/paths';
	import type { NavSection } from '#lib/content.js';
	import type { Language, Text } from '#lib/i18n.js';

	let {
		language,
		text,
		navigation,
		current
	}: { language: Language; text: Text; navigation: NavSection[]; current: string } = $props();
</script>

<!-- A closed disclosure on narrow screens, always open beside the article on wide ones:
     the wide screen's styles show what it holds whether or not it is open. -->
<nav aria-label={text.navigation}>
	<details>
		<summary>{text.menu}</summary>
		{#each navigation as group (group.section)}
			<h2>{text.sections[group.section]}</h2>
			<ul>
				{#each group.pages as page (page.slug)}
					<li>
						<a
							href={resolve('/[lang=lang]/[slug]', { lang: language, slug: page.slug })}
							aria-current={page.slug === current ? 'page' : undefined}>{page.title}</a
						>
					</li>
				{/each}
			</ul>
		{/each}
	</details>
</nav>

<style>
	nav {
		position: sticky;
		top: var(--header-height);
		max-height: calc(100dvh - var(--header-height));
		overflow-y: auto;
		padding: var(--space-5) var(--space-3) var(--space-6) 0;
	}

	summary {
		display: none;
	}

	@media (min-width: 64.01rem) {
		details::details-content {
			block-size: auto;
			content-visibility: visible;
		}
	}

	h2 {
		margin: var(--space-4) 0 var(--space-1);
		padding: 0 var(--space-3);
		color: var(--color-text-hint);
		font: var(--font-heading-xs);
	}

	h2:first-of-type {
		margin-top: 0;
	}

	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}

	a {
		display: block;
		padding: var(--space-1) var(--space-3);
		border-left: var(--nudge-2) solid transparent;
		border-radius: 0 var(--radius-sm) var(--radius-sm) 0;
		color: var(--color-text);
		font: var(--font-body);
		text-decoration: none;
	}

	a:hover {
		background: var(--color-hover);
	}

	a[aria-current='page'] {
		border-left-color: var(--color-selected-border);
		background: var(--color-selected);
		color: var(--color-selected-text);
		font-weight: var(--font-weight-medium);
	}

	@media (max-width: 64rem) {
		nav {
			position: static;
			max-height: none;
			padding: var(--space-3) 0 0;
		}

		summary {
			display: flex;
			align-items: center;
			gap: var(--space-2);
			padding: var(--space-2) var(--space-3);
			border: var(--nudge-1) solid var(--color-border);
			border-radius: var(--radius-md);
			font: var(--font-heading-sm);
			cursor: pointer;
		}

		details[open] summary {
			margin-bottom: var(--space-3);
		}
	}
</style>
