<script lang="ts">
	import { resolve } from '$app/paths';
	import { useTranslator } from '#lib/i18n/index.js';
	import { Button, LinkButton, PageTitle } from '../ui/index.js';

	let { status }: { status: number } = $props();

	const t = useTranslator();

	const retry = $derived(status >= 500);
	const kind = $derived(status === 404 ? 'not_found' : retry ? 'failed' : 'refused');
	const title = $derived(t(`page_error.${kind}`));
</script>

<PageTitle parts={[title]} />

<section class="card" aria-labelledby="error-title">
	<p class="number">{status}</p>

	<div class="words">
		<h1 id="error-title">{title}</h1>
		<p>{t(`page_error.${kind}_body`)}</p>
	</div>

	<div class="actions">
		{#if retry}
			<Button block icon="ri-refresh-line" onclick={() => location.reload()}>
				{t('action.try_again')}
			</Button>
		{/if}
		<LinkButton block href={resolve('/(account)')} variant={retry ? 'outline' : 'solid'}>
			{t('action.go_to_account')}
		</LinkButton>
	</div>
</section>

<style>
	.card {
		display: flex;
		flex-direction: column;
		gap: var(--space-5);
		width: 100%;
		padding: var(--space-6) var(--space-5) var(--space-5);
		border: 1px solid var(--color-border);
		border-radius: var(--app-radius);
		background: var(--color-surface);
		box-shadow: var(--shadow-card);
		text-align: center;
	}

	.number {
		color: var(--color-brand);
		font-size: 4.5rem;
		font-weight: 700;
		line-height: 1;
		letter-spacing: -0.04em;
	}

	.words {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		color: var(--color-text-hint);
		font-size: var(--text-lg);
		line-height: var(--line-height);
	}

	h1 {
		color: var(--color-text);
		font-size: 1.5rem;
		font-weight: 700;
		line-height: 1.25;
		letter-spacing: -0.01em;
	}

	.actions {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}

	@media (max-width: 30rem) {
		.card {
			padding: var(--space-2) 0 0;
			border: 0;
			border-radius: 0;
			background: transparent;
			box-shadow: none;
		}
	}
</style>
