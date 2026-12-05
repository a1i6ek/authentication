<script lang="ts">
	import { resolve } from '$app/paths';
	import { organizationApi, type Admin, type OrganizationBrand } from '#lib/api/index.js';
	import { IconButton, Logo, ThemeToggle } from '#lib/components/ui/index.js';
	import { useShell } from '#lib/state/shell.svelte.js';
	import AccountMenu from './AccountMenu.svelte';
	import CommandPalette from './CommandPalette.svelte';

	type Props = { admin: Admin; organization: OrganizationBrand };

	let { admin, organization }: Props = $props();

	const shell = useShell();

	// The organisation's app logo, or nothing, in which case the header
	// draws the first letter of its name.
	const logo = $derived(organizationApi.logoUrl(organization.logo_version));

	const label = $derived(`${organization.name}, admin console`);
</script>

<header class:mini={shell.collapsed}>
	<div class="menu-control">
		<IconButton
			icon={shell.menuOpen ? 'ri-close-line' : 'ri-menu-line'}
			label={shell.menuOpen ? 'Close the menu' : 'Open the menu'}
			placement="right"
			onclick={() => shell.setMenu(!shell.menuOpen)}
		/>
	</div>

	<div class="brand-column">
		<a class="brand" href={resolve('/(panel)')} aria-label={label}>
			<Logo src={logo} name={organization.name} size="sm" />

			<span class="title" title={organization.name}>{organization.name}</span>
		</a>
	</div>

	<div class="fold-control">
		<IconButton
			icon={shell.collapsed ? 'ri-sidebar-unfold-line' : 'ri-sidebar-fold-line'}
			label={shell.collapsed ? 'Expand the sidebar' : 'Collapse the sidebar'}
			onclick={shell.toggle}
		/>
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
		padding-right: var(--page-gutter);
		border-bottom: 1px solid var(--color-border);
		background: var(--color-surface);
		overscroll-behavior: none;
	}

	.brand-column {
		display: flex;
		flex-shrink: 0;
		align-items: center;
		align-self: stretch;
		width: var(--sidebar-width);
		min-width: 0;
		overflow: hidden;
		border-right: 1px solid var(--color-border);
		background: var(--nav-surface);
	}

	.brand {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
		height: 100%;

		/* Centres the 34px logo in a folded, 56px sidebar, so it stays put. */
		padding: 0 var(--space-2) 0 var(--nudge-11);
		color: var(--color-text);
		text-decoration: none;
		white-space: nowrap;
	}

	.brand:focus-visible {
		outline: 2px solid var(--color-info);
		outline-offset: -4px;
	}

	/* The organisation's name, cut short with an ellipsis when it is long. */
	.title {
		min-width: 0;
		overflow: hidden;
		color: var(--color-text);
		font: var(--font-heading-md);
		letter-spacing: -0.01em;
		text-overflow: ellipsis;
		white-space: nowrap;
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

	@media (min-width: 55.0625rem) {
		.menu-control {
			display: none;
		}

		.mini .title {
			opacity: 0;
		}
	}

	@media (max-width: 55rem) {
		header {
			gap: var(--space-1);
			padding-left: var(--space-2);
		}

		.fold-control {
			display: none;
		}

		.brand-column {
			width: auto;
			flex-shrink: 1;
			border-right-color: transparent;
			background: none;
		}

		.brand {
			gap: var(--space-2);
			padding: 0 var(--space-1);
		}

		.rule {
			margin: 0 var(--space-1);
		}
	}
</style>
