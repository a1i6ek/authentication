<script lang="ts">
	import { page } from '$app/state';
	import { pageTitle } from '#lib/brand.js';

	const title = $derived(
		page.status === 404 ? 'Page not found' : 'The documentation could not be loaded'
	);
</script>

<svelte:head>
	<title>{pageTitle(title)}</title>
</svelte:head>

<main>
	<p>Error {page.status}</p>
	<h1>{title}</h1>
	<p>
		{#if page.status === 404}
			Choose an API above.
		{:else}
			Check that the API is running, then reload the page.
		{/if}
	</p>
</main>

<style>
	main {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 0.5rem;
		padding: 6rem 1rem;
		color: var(--scalar-color-2);
		text-align: center;
	}

	h1,
	p {
		margin: 0;
	}

	h1 {
		color: var(--scalar-color-1);
		font-size: var(--scalar-heading-1);
	}
</style>
