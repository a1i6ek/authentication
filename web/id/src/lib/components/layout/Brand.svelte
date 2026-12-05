<script lang="ts">
	import type { Organization } from '#lib/api/index.js';
	import AppMark from '#lib/components/auth/AppMark.svelte';
	import { useTranslator } from '#lib/i18n/index.js';

	type Props = { organization?: Organization | null };

	let { organization = null }: Props = $props();

	const t = useTranslator();

	const name = $derived(organization?.name ?? '');
</script>

<!-- The organisation's mark and name, as on the sign-in pages, then "Account". -->
<span class="brand">
	<AppMark {name} logo={organization?.logo_url} size={30} />
	{#if name}
		<span class="name">{name}</span>
		<span class="divider" aria-hidden="true"></span>
	{/if}
	<span class="section">{t('account.nav')}</span>
</span>

<style>
	.brand {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
		color: var(--color-text);
	}

	.name {
		overflow: hidden;
		font: var(--font-heading-md);
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.divider {
		width: 1px;
		height: 18px;
		background: var(--color-border);
	}

	.section {
		color: var(--color-text-hint);
		font: var(--font-body-lg);
	}

	/* On a phone the organisation's name is enough. */
	@media (max-width: 40rem) {
		.name + .divider,
		.name ~ .section {
			display: none;
		}
	}
</style>
