<script lang="ts">
	import type { Heading } from '#lib/content.js';
	import type { Text } from '#lib/i18n.js';

	let { headings, text }: { headings: Heading[]; text: Text } = $props();

	let active = $state('');

	// The heading last scrolled past is the one marked; a browser without an observer marks none.
	$effect(() => {
		if (typeof IntersectionObserver === 'undefined') return;
		const targets = headings
			.map((heading) => document.getElementById(heading.id))
			.filter((element): element is HTMLElement => element !== null);

		const observer = new IntersectionObserver(
			(seen) => {
				const visible = seen.filter((entry) => entry.isIntersecting);
				if (visible.length > 0) active = visible[0].target.id;
			},
			{ rootMargin: '0px 0px -70% 0px' }
		);
		for (const target of targets) observer.observe(target);

		return () => observer.disconnect();
	});
</script>

{#if headings.length > 0}
	<nav aria-labelledby="toc-title">
		<h2 id="toc-title">{text.onThisPage}</h2>
		<ul>
			{#each headings as heading (heading.id)}
				<li class:nested={heading.depth === 3}>
					<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- a fragment on this page -->
					<a href="#{heading.id}" aria-current={heading.id === active ? 'location' : undefined}
						>{heading.text}</a
					>
				</li>
			{/each}
		</ul>
	</nav>
{/if}

<style>
	nav {
		position: sticky;
		top: var(--header-height);
		max-height: calc(100dvh - var(--header-height));
		overflow-y: auto;
		padding: var(--space-5) 0 var(--space-6);
		overscroll-behavior: contain;
	}

	h2 {
		margin: 0 0 var(--space-2);
		color: var(--color-text-hint);
		font: var(--font-heading-xs);
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}

	ul {
		margin: 0;
		padding: 0;
		border-left: var(--nudge-1) solid var(--color-border);
		list-style: none;
	}

	a {
		display: block;
		margin-left: calc(-1 * var(--nudge-1));
		padding: var(--nudge-4) var(--space-3);
		border-left: var(--nudge-2) solid transparent;
		color: var(--color-text-hint);
		font: var(--font-body-sm);
		text-decoration: none;
	}

	.nested a {
		padding-left: var(--space-5);
	}

	a:hover {
		color: var(--color-text);
		text-decoration: none;
	}

	a[aria-current] {
		border-left-color: var(--color-brand);
		color: var(--color-text);
		font-weight: var(--font-weight-medium);
	}
</style>
