<script lang="ts">
	import { resolve } from '$app/paths';
	import { MediaQuery } from 'svelte/reactivity';
	import type { Admin } from '#lib/api/index.js';
	import { BRAND } from '#lib/brand.js';
	import { BrandLogo, IconButton, ThemeToggle } from '#lib/components/ui/index.js';
	import { useShell } from '#lib/state/shell.svelte.js';
	import AccountMenu from './AccountMenu.svelte';
	import CommandPalette from './CommandPalette.svelte';

	type Props = { admin: Admin };

	let { admin }: Props = $props();

	const shell = useShell();

	// The width at which the sidebar turns into a slide-in panel (Sidebar.svelte).
	const narrow = new MediaQuery('max-width: 55rem');

	// One menu button: on a wide screen it folds and unfolds the sidebar, on a
	// narrow one it opens and closes the panel. The header stays as it is.
	const expanded = $derived(narrow.current ? shell.menuOpen : !shell.collapsed);

	function toggleMenu() {
		if (narrow.current) shell.setMenu(!shell.menuOpen);
		else shell.toggle();
	}
</script>

<header>
	<div class="start">
		<IconButton
			icon="ri-menu-line"
			label="Menu"
			placement="right"
			{expanded}
			controls="sidebar"
			onclick={toggleMenu}
		/>

		<a class="brand" href={resolve('/(panel)')} aria-label="{BRAND.company}, admin panel">
			<BrandLogo height={26} />
		</a>
	</div>

	<div class="end">
		<CommandPalette />
		<ThemeToggle variant="ghost" />
		<span class="rule" aria-hidden="true"></span>
		<AccountMenu {admin} />
	</div>
</header>

<style>
	header {
		position: fixed;
		top: 0;
		left: 0;
		right: 0;
		z-index: 10;
		display: flex;
		align-items: center;
		gap: var(--space-2);
		height: var(--header-height);
		padding: 0 var(--page-gutter) 0 var(--space-3);
		border-bottom: 1px solid var(--color-border);
		background: var(--color-surface);
		overscroll-behavior: none;
	}

	.start {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
	}

	.brand {
		display: flex;
		align-items: center;
		min-width: 0;
		padding: var(--space-1);
		border-radius: var(--radius-md);
	}

	.brand:focus-visible {
		outline: 2px solid var(--color-info);
		outline-offset: 2px;
	}

	.end {
		display: flex;
		flex-shrink: 0;
		align-items: center;
		gap: var(--nudge-2);
		margin-left: auto;
	}

	.rule {
		width: 1px;
		height: 20px;
		margin: 0 var(--space-2);
		background: var(--color-border);
	}

	@media (max-width: 55rem) {
		header {
			gap: var(--space-1);
			padding-left: var(--space-2);
		}

		.start {
			gap: var(--space-1);
		}

		.rule {
			margin: 0 var(--space-1);
		}
	}
</style>
