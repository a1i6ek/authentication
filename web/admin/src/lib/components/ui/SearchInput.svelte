<script lang="ts">
	import type { Size } from './control';
	import IconButton from './IconButton.svelte';
	import Spinner from './Spinner.svelte';

	type Props = {
		value: string;
		label: string;
		placeholder?: string;
		size?: Exclude<Size, 'lg'>;
		onsubmit?: () => void;
		id?: string;
		name?: string;
		oninput?: (event: Event) => void;
		onkeydown?: (event: KeyboardEvent) => void;
		/** The results are on their way: a spinner in place of the glass. */
		loading?: boolean;
	};

	let {
		value = $bindable(''),
		label,
		placeholder,
		size = 'md',
		onsubmit,
		id,
		name,
		oninput,
		onkeydown,
		loading = false
	}: Props = $props();

	const uid = $props.id();

	let input = $state<HTMLInputElement>();

	/** Empties the box as typing would, so whoever listens to it hears, and
	    leaves the cursor in it for the next search. */
	function clear() {
		if (!input) return;
		input.value = '';
		input.dispatchEvent(new Event('input', { bubbles: true }));
		input.focus();
	}

	function keydown(event: KeyboardEvent) {
		onkeydown?.(event);
		if (event.key === 'Escape' && value !== '' && !event.defaultPrevented) {
			event.preventDefault();
			event.stopPropagation();
			clear();
		}
	}
</script>

{#snippet field()}
	{#if loading}
		<Spinner />
	{:else}
		<i class="ri-search-line" aria-hidden="true"></i>
	{/if}
	<input
		id={id ?? uid}
		{name}
		type="search"
		{placeholder}
		bind:this={input}
		bind:value
		{oninput}
		onkeydown={keydown}
		aria-label={label}
		aria-busy={loading || undefined}
	/>
	{#if value !== ''}
		<span class="clear">
			<IconButton icon="ri-close-line" label="Clear search" size="sm" onclick={clear} />
		</span>
	{/if}
{/snippet}

{#if onsubmit}
	<form
		class="search"
		data-size={size}
		role="search"
		onsubmit={(event) => {
			event.preventDefault();
			onsubmit();
		}}
	>
		{@render field()}
	</form>
{:else}
	<div class="search" data-size={size}>
		{@render field()}
	</div>
{/if}

<style>
	.search {
		--search-height: var(--control-height);

		flex: 1 1 auto;
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
		height: var(--search-height);
		max-height: var(--search-height);
		padding: 0 var(--space-2);
		border: var(--ds-border-width) solid var(--color-input-border);
		border-radius: var(--radius-field);
		background: var(--color-field);
		color: var(--color-text-hint);
		transition:
			background-color var(--speed-fast),
			border-color var(--speed-fast),
			box-shadow var(--speed-fast);
	}

	.search:hover {
		border-color: var(--color-input-border-hover);
		background: var(--color-field-hover);
	}

	.search:focus-within {
		border-color: var(--color-focus);
		background: var(--color-field-focus);
		box-shadow: inset 0 0 0 var(--ds-border-width) var(--color-focus);
	}

	.search[data-size='sm'] {
		--search-height: var(--control-height-sm);

		padding: 0 var(--space-2);
	}

	input {
		flex: 1;
		min-width: 0;
		border: none;
		background: transparent;
		color: var(--color-text);
		font: inherit;
		font-size: var(--font-size-md);
	}

	input::placeholder {
		color: var(--color-placeholder);
	}

	.search[data-size='sm'] input {
		font-size: var(--font-size-md);
	}

	input:focus {
		outline: none;
	}

	/* Hugs the box's end, the way the glass hugs its start. */
	.clear {
		display: flex;
		margin-right: calc(var(--space-1) * -1);
	}

	.search[data-size='sm'] .clear :global(.control) {
		width: var(--control-height-sm);
		height: calc(var(--control-height-sm) - var(--space-1));
	}
</style>
