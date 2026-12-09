<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = {
		title: string;
		/** What is inside, in a line, so it can be found without opening it. */
		description?: string;
		open?: boolean;
		children: Snippet;
	};

	let { title, description, open = $bindable(false), children }: Props = $props();
</script>

<!-- A native details element: the browser makes it a button that says whether it is open. -->
<details class="disclosure" bind:open>
	<summary>
		<i class="ri-arrow-right-s-line chevron" aria-hidden="true"></i>
		<span class="text">
			<strong>{title}</strong>
			{#if description}<span class="description">{description}</span>{/if}
		</span>
	</summary>
	<div class="body">
		{@render children()}
	</div>
</details>

<style>
	.disclosure {
		margin-top: var(--space-3);
		border-top: 1px solid var(--color-border);
	}

	summary {
		display: flex;
		align-items: flex-start;
		gap: var(--space-2);
		padding: var(--space-3) 0;
		cursor: pointer;
		list-style: none;
	}

	summary::-webkit-details-marker {
		display: none;
	}

	summary:focus-visible {
		outline: 2px solid var(--color-focus);
		outline-offset: 2px;
		border-radius: var(--radius-sm);
	}

	.chevron {
		color: var(--color-text-hint);
		font-size: var(--font-size-lg);
		line-height: 1.2;
		transition: transform 120ms ease;
	}

	details[open] .chevron {
		transform: rotate(90deg);
	}

	.text {
		display: flex;
		flex-direction: column;
		gap: var(--nudge-2);
	}

	.description {
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
	}

	.body {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		padding-bottom: var(--space-4);
	}

	@media (prefers-reduced-motion: reduce) {
		.chevron {
			transition: none;
		}
	}
</style>
