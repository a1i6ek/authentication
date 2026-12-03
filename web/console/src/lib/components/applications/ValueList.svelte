<script module lang="ts">
	/** One thing a developer copies into their configuration. */
	export type Value = {
		label: string;
		value: string;
		/** What the copy button says it copies. */
		copy: string;
		/** Shown in full only here and now: a secret. */
		secret?: boolean;
	};
</script>

<script lang="ts">
	import { CopyButton } from '#lib/components/ui/index.js';

	let { values }: { values: Value[] } = $props();
</script>

<dl class="values">
	{#each values as row (row.label + row.value)}
		<div class="row" class:secret={row.secret}>
			<dt>{row.label}</dt>
			<dd>
				<code>{row.value}</code>
				<CopyButton value={row.value} label={row.copy} />
			</dd>
		</div>
	{/each}
</dl>

<style>
	.values {
		display: flex;
		flex-direction: column;
		margin: 0;
		border: 1px solid var(--color-border);
		border-radius: var(--radius-box);
	}

	.row {
		display: grid;
		grid-template-columns: minmax(9rem, 14rem) 1fr;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-2) var(--space-3);
	}

	.row + .row {
		border-top: 1px solid var(--color-border);
	}

	.row.secret {
		background: var(--color-surface-alt);
	}

	dt {
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
		font-weight: var(--font-weight-semibold);
	}

	dd {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		min-width: 0;
		margin: 0;
	}

	code {
		overflow-wrap: anywhere;
		font-family: var(--font-family-mono);
		font-size: var(--font-size-md);
	}

	@media (max-width: 36rem) {
		.row {
			grid-template-columns: 1fr;
			gap: var(--nudge-2);
		}
	}
</style>
