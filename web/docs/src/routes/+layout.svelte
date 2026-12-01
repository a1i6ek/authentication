<script lang="ts">
	import { page } from '$app/state';
	import { BRAND } from '#lib/brand.js';
	import Header from '#lib/components/Header.svelte';
	import '@scalar/api-reference/style.css';
	import '#lib/styles/app.css';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<link rel="icon" href={BRAND.favicon} type="image/svg+xml" />
</svelte:head>

<Header current={page.params.document} />

{@render children()}
