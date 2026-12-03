<script module lang="ts">
	import type { IconName } from '../ui/icon';

	type Section = { path: '' | 'security' | 'applications'; key: string; icon: IconName };

	const sections: Section[] = [
		{ path: '', key: 'account.profile', icon: 'ri-user-line' },
		{ path: 'security', key: 'account.security', icon: 'ri-lock-line' },
		{ path: 'applications', key: 'account.applications', icon: 'ri-apps-line' }
	];
</script>

<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { useTranslator } from '#lib/i18n/index.js';

	const t = useTranslator();
</script>

<!-- The account's sections: a tab bar fixed along the bottom on a phone or
     tablet, a column beside the page from 56rem. -->
<nav aria-label={t('account.nav')}>
	{#each sections as section (section.path)}
		<a
			href={resolve(section.path)}
			aria-current={page.url.pathname === resolve(section.path) ? 'page' : undefined}
		>
			<i class={section.icon} aria-hidden="true"></i>
			<span>{t(section.key)}</span>
		</a>
	{/each}
</nav>

<style>
	nav {
		position: fixed;
		right: 0;
		bottom: 0;
		left: 0;
		z-index: 10;
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		height: calc(var(--tab-bar-height) + env(safe-area-inset-bottom));
		padding: 0 env(safe-area-inset-right) env(safe-area-inset-bottom) env(safe-area-inset-left);
		border-top: 1px solid var(--color-border);
		background: color-mix(in srgb, var(--color-surface), transparent 6%);
		backdrop-filter: blur(12px);
	}

	a {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		min-width: 0;
		color: var(--color-text-hint);
		font-size: var(--font-size-sm);
		font-weight: var(--font-weight-medium);
		-webkit-tap-highlight-color: transparent;
	}

	a span {
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	a i {
		font-size: var(--font-size-2xl);
		line-height: 1;
	}

	a:hover {
		color: var(--color-text);
		text-decoration: none;
	}

	a[aria-current='page'] {
		color: var(--color-primary);
		font-weight: var(--font-weight-semibold);
	}

	@media (min-width: 56rem) {
		nav {
			position: sticky;
			top: calc(var(--bar-height) + var(--space-6));
			display: flex;
			flex-direction: column;
			gap: var(--nudge-2);
			height: auto;
			padding: 0;
			border: 0;
			background: none;
			backdrop-filter: none;
		}

		a {
			flex-direction: row;
			justify-content: flex-start;
			gap: var(--space-2);
			height: var(--control-height-lg);
			padding: 0 var(--space-3);
			border-radius: var(--radius-control);
			font-size: var(--font-size-md);
			transition:
				background-color var(--speed-fast),
				color var(--speed-fast);
		}

		a i {
			font-size: var(--icon-size);
		}

		a:hover {
			background: var(--color-field);
		}

		a[aria-current='page'] {
			background: var(--color-field);
			color: var(--color-text);
		}

		a[aria-current='page'] i {
			color: var(--color-primary);
		}
	}
</style>
