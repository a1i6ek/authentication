<script lang="ts" module>
	import type { SignInMethod } from '#lib/utils/links.js';

	export type Method = SignInMethod;
</script>

<script lang="ts">
	import { useTranslator } from '#lib/i18n/index.js';

	type Props = {
		value: Method;
		onchange: (method: Method) => void;
		disabled?: boolean;
	};

	let { value, onchange, disabled = false }: Props = $props();

	const t = useTranslator();

	const methods: { method: Method; icon: string }[] = [
		{ method: 'email', icon: 'ri-mail-line' },
		{ method: 'phone', icon: 'ri-smartphone-line' }
	];
</script>

<!-- Email or a phone number: two buttons, the chosen one pressed. -->
<div class="tabs" role="group" aria-label={t('login.method')}>
	{#each methods as { method, icon } (method)}
		<button
			type="button"
			class="tab"
			aria-pressed={value === method}
			{disabled}
			onclick={() => value !== method && onchange(method)}
		>
			<i class={icon} aria-hidden="true"></i>
			{t(`login.method_${method}`)}
		</button>
	{/each}
</div>

<style>
	.tabs {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: var(--space-1);
		padding: var(--space-1);
		border-radius: var(--radius-control);
		background: var(--color-secondary);
	}

	.tab {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-2);
		height: var(--control-height);
		padding: 0 var(--space-3);
		border: 0;
		border-radius: var(--radius-control-sm);
		background: transparent;
		color: var(--color-text-hint);
		font: var(--font-heading-sm);
		cursor: pointer;
		transition:
			background var(--speed),
			color var(--speed);
	}

	.tab:hover:not(:disabled, [aria-pressed='true']) {
		color: var(--color-text);
	}

	.tab[aria-pressed='true'] {
		background: var(--color-surface);
		color: var(--color-text);
		box-shadow: var(--ds-shadow-raised);
	}

	.tab:disabled {
		cursor: not-allowed;
	}
</style>
