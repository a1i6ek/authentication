<script lang="ts" generics="Value extends string">
	import { createListCollection, Select as ArkSelect } from '@ark-ui/svelte/select';
	import { Portal } from '@ark-ui/svelte/portal';
	import type { IconName } from './icon';
	import FieldText from './FieldText.svelte';
	import { listPositioning, openFromBox, openFromLabel, type SelectOption } from './select';

	// Select's field, for several choices: the list stays open while they are
	// ticked, and the field names the first and counts the rest.
	type Props = {
		label: string;
		value: Value[];
		options: readonly (Value | SelectOption<Value>)[];
		placeholder?: string;
		icon?: IconName;
		hint?: string;
		disabled?: boolean;
		clearable?: boolean;
		compact?: boolean;
		name?: string;
		id?: string;
		onChange?: (value: Value[]) => void;
	};

	let {
		label,
		value = $bindable(),
		options,
		placeholder = 'Select…',
		icon,
		hint,
		disabled,
		clearable = false,
		compact = false,
		name,
		id,
		onChange
	}: Props = $props();

	const uid = $props.id();

	const items = $derived(
		options.map((option) => (typeof option === 'string' ? { value: option } : option))
	);

	const collection = $derived(
		createListCollection({
			items,
			itemToValue: (item) => item.value,
			itemToString: (item) => item.label ?? item.value,
			isItemDisabled: (item) => item.disabled === true
		})
	);

	// In the list's order, whatever order they were ticked in.
	const chosen = $derived(items.filter((item) => value.includes(item.value)));

	const summary = $derived(
		chosen.length === 0
			? placeholder
			: (chosen[0].label ?? chosen[0].value) + (chosen.length > 1 ? ` +${chosen.length - 1}` : '')
	);

	const gutter = $derived(items.some((item) => item.icon));

	const canClear = $derived(clearable && value.length > 0 && !disabled);

	let open = $state(false);
</script>

<ArkSelect.Root
	class="field-root"
	data-disabled={disabled || undefined}
	multiple
	closeOnSelect={false}
	{id}
	{collection}
	{name}
	{disabled}
	value={[...value]}
	positioning={listPositioning}
	onOpenChange={(details) => (open = details.open)}
	onValueChange={(details) => {
		value = details.value as Value[];
		onChange?.(value);
	}}
>
	<!-- The box's padding opens it too; the trigger inside is what keyboards reach. -->
	<div
		class="field-box"
		role="presentation"
		data-open={open || undefined}
		data-compact={compact || undefined}
		onclick={openFromBox}
	>
		<ArkSelect.Label onclick={openFromLabel}><FieldText {label} {icon} /></ArkSelect.Label>

		<ArkSelect.Control>
			<ArkSelect.Trigger
				aria-describedby={hint ? `${uid}-hint` : undefined}
				title={chosen.length > 1
					? chosen.map((item) => item.label ?? item.value).join(', ')
					: undefined}
			>
				<ArkSelect.ValueText>{summary}</ArkSelect.ValueText>
				<ArkSelect.Indicator>
					<i class="ri-arrow-down-s-line" aria-hidden="true"></i>
				</ArkSelect.Indicator>
			</ArkSelect.Trigger>

			{#if canClear}
				<ArkSelect.ClearTrigger aria-label="Clear {label}">
					<i class="ri-close-line" aria-hidden="true"></i>
				</ArkSelect.ClearTrigger>
			{/if}
		</ArkSelect.Control>
	</div>

	<Portal>
		<ArkSelect.Positioner>
			<ArkSelect.Content>
				<ArkSelect.List>
					{#each items as item (item.value)}
						<ArkSelect.Item {item}>
							{#if item.icon}
								<i class={item.icon} aria-hidden="true"></i>
							{:else if gutter}
								<span data-part="item-gutter"></span>
							{/if}

							<span data-part="item-body">
								<ArkSelect.ItemText>{item.label ?? item.value}</ArkSelect.ItemText>
								{#if item.description}
									<span data-part="item-description">{item.description}</span>
								{/if}
							</span>

							<ArkSelect.ItemIndicator>
								<i class="ri-check-line" aria-hidden="true"></i>
							</ArkSelect.ItemIndicator>
						</ArkSelect.Item>
					{:else}
						<p data-part="empty">Nothing to choose from</p>
					{/each}
				</ArkSelect.List>
			</ArkSelect.Content>
		</ArkSelect.Positioner>
	</Portal>

	<ArkSelect.HiddenSelect />

	{#if hint}
		<span id="{uid}-hint" data-part="helper-text">{hint}</span>
	{/if}
</ArkSelect.Root>
