<script lang="ts">
	import type { IconName } from './icon';
	import type { HTMLInputAttributes } from 'svelte/elements';
	import { Field as ArkField } from '@ark-ui/svelte/field';
	import CopyButton from './CopyButton.svelte';
	import Field from './Field.svelte';
	import Spinner from './Spinner.svelte';

	type Props = Omit<HTMLInputAttributes, 'value' | 'size'> & {
		label: string;
		value: string;
		icon?: IconName;
		hint?: string;
		error?: string;
		required?: boolean;
		disabled?: boolean;
		readOnly?: boolean;
		copyable?: boolean;
		suffix?: string;
		compact?: boolean;
		/** Something is being looked up for this field: a spinner at its end. */
		loading?: boolean;
	};

	let {
		label,
		value = $bindable(''),
		icon,
		hint,
		error,
		required,
		disabled,
		readOnly,
		copyable = false,
		suffix,
		compact = false,
		loading = false,
		...input
	}: Props = $props();
</script>

<Field {label} {icon} {hint} {error} {required} {disabled} {readOnly} {compact}>
	{#if copyable || suffix || loading}
		<div class="adorned" class:copyable class:loading class:suffixed={suffix !== undefined}>
			<ArkField.Input bind:value readonly={readOnly} aria-busy={loading || undefined} {...input} />
			{#if suffix}
				<span class="suffix">{suffix}</span>
			{/if}
			{#if loading}
				<span class="action spinning"><Spinner /></span>
			{:else if copyable}
				<span class="action"><CopyButton {value} {label} /></span>
			{/if}
		</div>
	{:else}
		<ArkField.Input bind:value readonly={readOnly} {...input} />
	{/if}
</Field>

<style>
	.adorned {
		position: relative;
	}

	.copyable :global([data-part='input']),
	.loading :global([data-part='input']) {
		padding-right: calc(var(--space-6) + var(--nudge-6));
	}

	.suffixed :global([data-part='input']) {
		padding-right: 5.5rem;
	}

	.action {
		position: absolute;
		top: 50%;
		right: 6px;
		z-index: 2;
		transform: translateY(-50%);
	}

	/* In the copy button's slot, centred in it. */
	.spinning {
		display: flex;
		align-items: center;
		justify-content: center;
		width: var(--control-height-sm);
		height: var(--control-height-sm);
		color: var(--color-text-hint);
		pointer-events: none;
	}

	.suffix {
		position: absolute;
		top: 50%;
		right: 14px;
		z-index: 2;
		transform: translateY(-50%);
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
		pointer-events: none;
	}

	.copyable.suffixed .suffix,
	.loading.suffixed .suffix {
		right: 46px;
	}
</style>
