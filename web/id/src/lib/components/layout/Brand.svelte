<script lang="ts">
	import { BRAND } from '#lib/brand.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import BrandLogo from './BrandLogo.svelte';

	const t = useTranslator();
</script>

<!-- The company's logo, then "Account". -->
<span class="brand">
	<BrandLogo height={28} label={BRAND.company} />
	<span class="divider" aria-hidden="true"></span>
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

	.divider {
		width: 1px;
		height: 18px;
		background: var(--color-border);
	}

	.section {
		color: var(--color-text-hint);
		font: var(--font-body-lg);
	}

	/* On a phone the wordmark is enough. */
	@media (max-width: 40rem) {
		.divider,
		.section {
			display: none;
		}
	}
</style>
