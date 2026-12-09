<script lang="ts">
	import type { Snippet } from 'svelte';
	import { fly } from 'svelte/transition';

	import IconButton from './IconButton.svelte';

	type Props = {
		count: number;
		/** What a row is, singular: "user" reads "3 users selected". */
		noun?: string;
		plural?: string;
		onReset: () => void;
		/** The actions on the selection; a destructive one goes last. */
		children: Snippet;
	};

	let { count, noun = 'record', plural = `${noun}s`, onReset, children }: Props = $props();

	// Escape clears the selection, unless something above the page (a dialog,
	// an open menu) or a field being typed in is what it was meant for. A
	// row's own checkbox, where focus is left after ticking it, is not.
	const typing =
		'textarea, select, [contenteditable], input:not([type="checkbox"], [type="radio"], [type="button"])';

	function onkeydown(event: KeyboardEvent) {
		if (count === 0 || event.key !== 'Escape' || event.defaultPrevented) return;
		const target = event.target as HTMLElement | null;
		if (target?.closest(`${typing}, [role="dialog"], [role="menu"]`)) return;
		if (document.querySelector('[role="dialog"][data-state="open"], [role="alertdialog"]')) return;
		onReset();
	}
</script>

<svelte:window {onkeydown} />

{#if count > 0}
	<div
		class="bar"
		role="region"
		aria-label="Selected rows"
		transition:fly={{ y: 12, duration: 160 }}
	>
		<div class="summary">
			<IconButton icon="ri-close-line" label="Clear selection (Esc)" onclick={onReset} />
			<span class="count" role="status">
				<strong>{count}</strong>
				{count === 1 ? noun : plural} selected
			</span>
		</div>

		<span class="divider" aria-hidden="true"></span>

		<div class="actions">
			{@render children()}
		</div>
	</div>
{/if}

<style>
	.bar {
		position: sticky;
		bottom: var(--space-4);
		z-index: 20;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2) var(--space-3);
		width: fit-content;
		max-width: calc(100% - var(--page-gutter) * 2);
		margin: var(--space-4) auto 0;
		padding: var(--space-2);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-box);
		background: var(--color-surface);
		box-shadow: var(--shadow-md);
	}

	.summary {
		display: flex;
		align-items: center;
		gap: var(--space-1);
	}

	.count {
		padding-right: var(--space-1);
		color: var(--color-text-hint);
		font: var(--font-body);
		white-space: nowrap;
		font-variant-numeric: tabular-nums;
	}

	.count strong {
		color: var(--color-text);
		font-weight: var(--font-weight-semibold);
	}

	.divider {
		align-self: stretch;
		width: 1px;
		margin-block: var(--space-1);
		background: var(--color-border);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}

	/* On a narrow screen the actions take a row of their own, under the
	   count, with no divider between rows. */
	@media (max-width: 40rem) {
		.divider {
			display: none;
		}
	}
</style>
