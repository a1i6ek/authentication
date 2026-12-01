<script lang="ts">
	import { resolve } from '$app/paths';
	import { BRAND } from '#lib/brand.js';
	import { DOCUMENTS } from '#lib/documents.js';

	/** The slug of the description being read, if one is. */
	let { current }: { current?: string } = $props();
</script>

<header>
	<a class="brand" href={resolve('/')}>
		<img src={BRAND.favicon} alt="" width="34" height="34" />
		<span>{BRAND.name} docs</span>
	</a>

	<nav aria-label="APIs">
		{#each DOCUMENTS as { slug, title } (slug)}
			<a
				href={resolve('/[document]', { document: slug })}
				aria-current={slug === current ? 'page' : undefined}
			>
				{title}
			</a>
		{/each}
	</nav>
</header>

<style>
	header {
		position: sticky;
		top: 0;
		z-index: 100;
		box-sizing: border-box;
		display: flex;
		align-items: center;
		gap: 1rem;
		height: var(--scalar-custom-header-height);
		padding-inline: 0.75rem;
		border-bottom: 1px solid var(--scalar-border-color);
		background: var(--scalar-background-1);
		white-space: nowrap;
	}

	a {
		border-radius: 0.375rem;
		color: var(--scalar-color-2);
		text-decoration: none;
	}

	a:focus-visible {
		outline: 2px solid var(--scalar-focus-color);
		outline-offset: 2px;
	}

	.brand {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		font-size: var(--scalar-micro);
		font-weight: 700;
		letter-spacing: 0.08em;
		text-transform: uppercase;
	}

	nav {
		display: flex;
		gap: 0.25rem;
	}

	nav a {
		padding: 0.375rem 0.75rem;
		font-size: var(--scalar-paragraph);
		font-weight: 500;
	}

	nav a:hover {
		background: var(--scalar-sidebar-item-hover-background);
		color: var(--scalar-color-1);
	}

	nav a[aria-current] {
		background: var(--scalar-sidebar-item-active-background);
		color: var(--scalar-sidebar-color-active);
	}

	@media (max-width: 30rem) {
		.brand span {
			position: absolute;
			overflow: hidden;
			width: 1px;
			height: 1px;
			clip-path: inset(50%);
		}
	}
</style>
