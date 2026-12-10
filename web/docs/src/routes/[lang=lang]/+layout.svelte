<script lang="ts">
	import { afterNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import Header from '#lib/components/Header.svelte';
	import Sidebar from '#lib/components/Sidebar.svelte';
	import { TEXT } from '#lib/i18n.js';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();

	const text = $derived(TEXT[data.language]);

	// The sidebar as a panel, on a narrow screen: closed by going anywhere, Escape or the
	// page around it, and the page behind does not scroll while it is open.
	let menuOpen = $state(false);

	afterNavigate(() => {
		menuOpen = false;
	});

	$effect(() => {
		if (!menuOpen) return;
		const root = document.documentElement;
		const before = root.style.overflow;
		root.style.overflow = 'hidden';
		return () => {
			root.style.overflow = before;
		};
	});

	function dismiss(event: KeyboardEvent) {
		if (event.key === 'Escape' && menuOpen) menuOpen = false;
	}
</script>

<svelte:window onkeydowncapture={dismiss} />

<a class="skip" href="#content">{text.skipToContent}</a>

<Header
	language={data.language}
	{text}
	navigation={data.navigation}
	slug={page.params.slug}
	{menuOpen}
	onMenu={() => (menuOpen = !menuOpen)}
/>

<Sidebar
	language={data.language}
	{text}
	navigation={data.navigation}
	current={page.params.slug}
	open={menuOpen}
	onClose={() => (menuOpen = false)}
/>

<div class="frame">
	{@render children()}
</div>

<style>
	.frame {
		min-height: 100dvh;
		padding: var(--header-height) 0 0 var(--docs-sidebar-width);
	}

	.skip {
		position: fixed;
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

	@media (max-width: 55rem) {
		.frame {
			padding-left: 0;
		}
	}
</style>
