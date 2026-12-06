<script lang="ts">
	import { tick } from 'svelte';
	import { useTranslator } from '#lib/i18n/index.js';
	import {
		countryList,
		exampleOf,
		readStored,
		readTyped,
		startingCountry,
		type Country,
		type CountryCode
	} from '#lib/utils/phone.js';

	type Props = {
		label: string;
		/** The number in E.164 form (+996555123456), "" while nothing is typed. */
		value: string;
		/** Whether what is typed has the length a number from its country can have. */
		ready?: boolean;
		/** The countries the panel lets sign in, in its order; empty for every one. */
		countries?: readonly string[];
		/** The country the field starts on, where the panel picked one. */
		defaultCountry?: string;
		hint?: string;
		error?: string;
		disabled?: boolean;
		name?: string;
	};

	let {
		label,
		value = $bindable(''),
		ready = $bindable(false),
		countries = [],
		defaultCountry = '',
		hint,
		error,
		disabled = false,
		name = 'phone'
	}: Props = $props();

	const t = useTranslator();
	const uid = $props.id();
	const inputId = `phone-${uid}`;
	const noteId = `${inputId}-note`;
	const listId = `${inputId}-countries`;

	const list = $derived(countryList(t.language, countries));
	const single = $derived(list.length === 1);

	const stored = value ? readStored(value) : null;
	// svelte-ignore state_referenced_locally
	let country = $state<CountryCode>(
		stored && list.some((option) => option.code === stored.country)
			? stored.country
			: startingCountry(list, defaultCountry, t.language)
	);
	let text = $state(stored?.display ?? '');

	const chosen = $derived(list.find((option) => option.code === country) ?? list[0]);
	const example = $derived(chosen ? exampleOf(chosen.code) : '');

	let open = $state(false);
	let search = $state('');
	let highlighted = $state(0);
	let box: HTMLDivElement | undefined = $state();
	let trigger: HTMLButtonElement | undefined = $state();
	let searchInput: HTMLInputElement | undefined = $state();
	let numberInput: HTMLInputElement | undefined = $state();

	const matches = $derived.by(() => {
		const query = search.trim().toLowerCase().replace(/^\+/, '');
		if (query === '') return list;
		return list.filter(
			(option) =>
				option.name.toLowerCase().includes(query) ||
				option.code.toLowerCase() === query ||
				option.dial.slice(1).startsWith(query)
		);
	});

	function update(typed: string) {
		const read = readTyped(typed, country);
		// A pasted +7 … names its own country, where that one may be chosen.
		if (read.country && read.country !== country) {
			if (list.some((option) => option.code === read.country)) country = read.country;
		}
		text = read.display;
		value = read.e164;
		ready = read.possible;
	}

	function choose(option: Country) {
		country = option.code;
		close();
		update(text);
		void tick().then(() => numberInput?.focus());
	}

	async function show() {
		if (disabled || single) return;
		open = true;
		search = '';
		highlighted = Math.max(
			matches.findIndex((option) => option.code === country),
			0
		);
		await tick();
		searchInput?.focus();
		scrollToHighlighted();
	}

	function close(returnFocus = false) {
		open = false;
		if (returnFocus) trigger?.focus();
	}

	function scrollToHighlighted() {
		document.getElementById(`${listId}-${highlighted}`)?.scrollIntoView({ block: 'nearest' });
	}

	function onSearchKey(event: KeyboardEvent) {
		switch (event.key) {
			case 'ArrowDown':
				event.preventDefault();
				highlighted = Math.min(highlighted + 1, matches.length - 1);
				scrollToHighlighted();
				break;
			case 'ArrowUp':
				event.preventDefault();
				highlighted = Math.max(highlighted - 1, 0);
				scrollToHighlighted();
				break;
			case 'Enter':
				event.preventDefault();
				if (matches[highlighted]) choose(matches[highlighted]);
				break;
			case 'Escape':
				event.preventDefault();
				close(true);
				break;
			case 'Tab':
				close();
				break;
		}
	}

	function onOutside(event: PointerEvent) {
		if (open && box && !box.contains(event.target as Node)) close();
	}
</script>

<svelte:document onpointerdown={onOutside} />

<div
	class="field-root"
	data-invalid={error ? true : undefined}
	data-disabled={disabled || undefined}
>
	<div class="field-box" bind:this={box}>
		<label data-part="label" for={inputId}>{label}</label>

		<div class="phone" data-open={open || undefined}>
			<button
				bind:this={trigger}
				type="button"
				class="country"
				aria-haspopup="listbox"
				aria-expanded={open}
				aria-controls={open ? listId : undefined}
				aria-label={chosen
					? t('phone.country_chosen', { country: chosen.name, dial: chosen.dial })
					: t('phone.country')}
				disabled={disabled || single}
				onclick={() => (open ? close(true) : show())}
			>
				<span class="flag" aria-hidden="true">{chosen?.flag}</span>
				<span class="dial">{chosen?.dial}</span>
				{#if !single}<i class="ri-arrow-down-s-line" aria-hidden="true"></i>{/if}
			</button>

			<input
				bind:this={numberInput}
				id={inputId}
				data-part="input"
				type="tel"
				{name}
				autocomplete="tel-national"
				inputmode="tel"
				placeholder={example}
				value={text}
				{disabled}
				aria-invalid={error ? 'true' : undefined}
				aria-describedby={error || hint ? noteId : undefined}
				oninput={(event) => update(event.currentTarget.value)}
			/>
		</div>

		{#if open}
			<div class="popup">
				<div class="search">
					<i class="ri-search-line" aria-hidden="true"></i>
					<input
						bind:this={searchInput}
						type="text"
						role="combobox"
						aria-label={t('phone.search')}
						aria-expanded="true"
						aria-controls={listId}
						aria-autocomplete="list"
						aria-activedescendant={matches[highlighted] ? `${listId}-${highlighted}` : undefined}
						placeholder={t('phone.search')}
						autocomplete="off"
						spellcheck={false}
						bind:value={search}
						oninput={() => (highlighted = 0)}
						onkeydown={onSearchKey}
					/>
				</div>

				<ul id={listId} role="listbox" aria-label={t('phone.country')}>
					{#each matches as option, index (option.code)}
						<li
							id="{listId}-{index}"
							role="option"
							aria-selected={option.code === country}
							data-highlighted={index === highlighted || undefined}
							onpointermove={() => (highlighted = index)}
							onclick={() => choose(option)}
							onkeydown={() => {}}
						>
							<span class="flag" aria-hidden="true">{option.flag}</span>
							<span class="name">{option.name}</span>
							<span class="code">{option.dial}</span>
							{#if option.code === country}<i class="ri-check-line" aria-hidden="true"></i>{/if}
						</li>
					{:else}
						<li class="none" role="presentation">{t('phone.no_country')}</li>
					{/each}
				</ul>
			</div>
		{/if}
	</div>

	{#if error}
		<p id={noteId} class="note" data-part="error-text">{error}</p>
	{:else if hint}
		<p id={noteId} class="note" data-part="helper-text">{hint}</p>
	{/if}
</div>

<style>
	/* The box is the field's own: the country button and the number share
	   its border, and it takes the focus ring when either has focus. */
	.phone {
		display: flex;
		align-items: stretch;
		height: var(--field-height);
		border: var(--ds-border-width) solid var(--color-input-border);
		border-radius: var(--radius-field);
		background: var(--color-field);
		transition:
			background-color var(--speed-fast),
			border-color var(--speed-fast),
			box-shadow var(--speed-fast);
	}

	.phone:hover {
		background: var(--color-field-hover);
	}

	.phone:focus-within,
	.phone[data-open] {
		border-color: var(--color-focus);
		background: var(--color-field-focus);
		box-shadow: inset 0 0 0 var(--ds-border-width) var(--color-focus);
	}

	[data-invalid] .phone {
		border-color: var(--color-danger);
		box-shadow: inset 0 0 0 var(--ds-border-width) var(--color-danger);
	}

	[data-disabled] .phone {
		border-color: var(--ds-background-disabled);
		background: var(--ds-background-disabled);
		color: var(--color-text-disabled);
	}

	.country {
		display: inline-flex;
		flex-shrink: 0;
		align-items: center;
		gap: var(--space-1);
		margin: var(--nudge-3);
		padding: 0 var(--space-2);
		border: 0;
		border-radius: var(--radius-control-sm);
		background: transparent;
		color: var(--color-text);
		font-variant-numeric: tabular-nums;
		cursor: pointer;
	}

	.country:hover:not(:disabled) {
		background: var(--color-secondary);
	}

	.country:disabled {
		cursor: default;
	}

	.country:focus-visible {
		outline: 2px solid var(--color-focus);
		outline-offset: 0;
	}

	.country i {
		color: var(--color-text-hint);
	}

	.flag {
		font-size: var(--font-size-lg);
		line-height: 1;
	}

	/* The number inside the shared box: no border or ring of its own. */
	.phone [data-part='input'] {
		flex: 1;
		min-width: 0;
		height: auto;
		padding-left: var(--space-1);
		border: 0;
		background: transparent;
		box-shadow: none;
		font-variant-numeric: tabular-nums;
	}

	.phone [data-part='input']:hover,
	.phone [data-part='input']:focus {
		border: 0;
		background: transparent;
		box-shadow: none;
	}

	.popup {
		position: absolute;
		top: calc(100% + var(--space-1));
		right: 0;
		left: 0;
		z-index: 20;
		display: flex;
		flex-direction: column;
		overflow: hidden;
		border: 1px solid var(--popover-border);
		border-radius: var(--radius-popover);
		background: var(--popover-surface);
		box-shadow: var(--shadow-md);
	}

	.search {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		padding: 0 var(--space-3);
		border-bottom: 1px solid var(--popover-border);
		color: var(--color-text-hint);
	}

	.search input {
		flex: 1;
		min-width: 0;
		height: var(--field-height);
		border: 0;
		background: transparent;
		color: var(--color-text);
		outline: none;
	}

	ul {
		max-height: 17rem;
		margin: 0;
		padding: var(--space-1) 0;
		overflow-y: auto;
		list-style: none;
		overscroll-behavior: contain;
	}

	li {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--control-height);
		padding: var(--space-1) var(--space-3);
		cursor: pointer;
	}

	li[data-highlighted] {
		background: var(--popover-row-hover);
	}

	li[aria-selected='true'] {
		color: var(--color-link);
		font-weight: var(--font-weight-medium);
	}

	.name {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.code {
		color: var(--color-text-hint);
		font-variant-numeric: tabular-nums;
	}

	.none {
		color: var(--color-text-hint);
		cursor: default;
	}

	.note {
		margin: 0;
		padding: 0 var(--nudge-12);
		font-size: var(--font-size-sm);
		line-height: 1.45;
	}
</style>
