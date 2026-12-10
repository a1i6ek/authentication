<script lang="ts">
	import { page } from '$app/state';
	import Header from '#lib/components/Header.svelte';
	import { TEXT } from '#lib/i18n.js';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();

	const text = $derived(TEXT[data.language]);
</script>

<a class="skip" href="#content">{text.skipToContent}</a>

<Header language={data.language} {text} slug={page.params.slug} />

{@render children()}

<style>
	.skip {
		position: absolute;
		top: var(--space-2);
		left: var(--space-2);
		z-index: 30;
		padding: var(--space-2) var(--space-3);
		border-radius: var(--radius-md);
		background: var(--color-brand);
		color: var(--color-brand-text);
		transform: translateY(-200%);
	}

	.skip:focus {
		transform: none;
	}
</style>
