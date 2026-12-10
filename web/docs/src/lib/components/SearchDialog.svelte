<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { Dialog } from '@ark-ui/svelte/dialog';
	import { Portal } from '@ark-ui/svelte/portal';
	import type { NavSection, SearchEntry } from '#lib/content.js';
	import { format, type Language, type Text } from '#lib/i18n.js';
	import { search } from '#lib/search.js';
	import Kbd from './ui/Kbd.svelte';
	import Tooltip from './ui/Tooltip.svelte';

	let { language, text, navigation }: { language: Language; text: Text; navigation: NavSection[] } =
		$props();

	type Item = { slug: string; title: string; snippet: string };

	let open = $state(false);
	let query = $state('');
	let active = $state(0);
	let index = $state<SearchEntry[]>([]);
	let list = $state<HTMLElement | null>(null);
	let loading: Promise<void> | undefined;
	const id = $props.id();

	// The index is fetched the first time search is about to be used, not with every page.
	function load(): void {
		loading ??= fetch(resolve('/[lang=lang]/search.json', { lang: language }))
			.then((response) => (response.ok ? response.json() : []))
			.then((entries: SearchEntry[]) => {
				index = entries;
			})
			.catch(() => {
				loading = undefined;
			});
	}

	const sectionOf = $derived(
		new Map(
			navigation.flatMap((group) => group.pages.map((page) => [page.slug, group.section] as const))
		)
	);

	// Nothing typed: every article, as the sidebar lists them. Something typed: what matches.
	const items = $derived<Item[]>(
		query.trim() === ''
			? navigation.flatMap((group) =>
					group.pages.map((page) => ({
						slug: page.slug,
						title: page.title,
						snippet: page.description
					}))
				)
			: search(index, query)
	);

	const grouped = $derived(
		query.trim() === ''
			? navigation.map((group) => ({
					name: text.sections[group.section],
					items: group.pages.map((page) => ({
						item: items.find((item) => item.slug === page.slug)!,
						at: items.findIndex((item) => item.slug === page.slug)
					}))
				}))
			: [{ name: '', items: items.map((item, at) => ({ item, at })) }]
	);

	function show() {
		load();
		query = '';
		active = 0;
		open = true;
	}

	/** Whether a key pressed is somebody typing, which the shortcut leaves alone. */
	function typing(target: EventTarget | null): boolean {
		if (!(target instanceof HTMLElement)) return false;
		return (
			target.isContentEditable ||
			['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName) ||
			target.closest('[role="dialog"]') !== null
		);
	}

	function onKeydown(event: KeyboardEvent) {
		const slash =
			event.key === '/' &&
			!event.metaKey &&
			!event.ctrlKey &&
			!event.altKey &&
			!typing(event.target);
		const commandK = event.key.toLowerCase() === 'k' && (event.metaKey || event.ctrlKey);
		if (!slash && !commandK) return;

		event.preventDefault();
		if (open && commandK) open = false;
		else if (!open) show();
	}

	function onInputKeydown(event: KeyboardEvent) {
		if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
			event.preventDefault();
			const count = items.length;
			if (count === 0) return;
			active = (active + (event.key === 'ArrowDown' ? 1 : -1) + count) % count;
			requestAnimationFrame(() => {
				list?.querySelector('[data-active="true"]')?.scrollIntoView({ block: 'nearest' });
			});
			return;
		}

		if (event.key === 'Enter') {
			event.preventDefault();
			const item = items[active];
			if (!item) return;
			open = false;
			void goto(resolve('/[lang=lang]/[slug]', { lang: language, slug: item.slug }));
		}
	}
</script>

<svelte:window onkeydown={onKeydown} />

<Tooltip label={text.searchOpen}>
	{#snippet children(trigger)}
		<button
			{...trigger()}
			type="button"
			class="control trigger"
			data-size="md"
			data-variant="subtle"
			data-palette="neutral"
			aria-label={text.searchOpen}
			onclick={show}
			onpointerenter={load}
		>
			<i class="ri-search-line" aria-hidden="true"></i>
			<span class="placeholder">{text.searchShort}</span>
			<span class="key"><Kbd>/</Kbd></span>
		</button>
	{/snippet}
</Tooltip>

<Dialog.Root bind:open lazyMount unmountOnExit>
	<Portal>
		<Dialog.Backdrop class="search-backdrop" />
		<Dialog.Positioner class="search-positioner">
			<Dialog.Content class="search-content" aria-label={text.searchLabel}>
				<div class="field">
					<i class="ri-search-line" aria-hidden="true"></i>
					<!-- svelte-ignore a11y_autofocus -->
					<input
						id="{id}-query"
						role="combobox"
						aria-label={text.searchLabel}
						aria-controls="{id}-results"
						aria-expanded="true"
						aria-haspopup="listbox"
						aria-autocomplete="list"
						aria-activedescendant={items[active] ? `${id}-option-${active}` : undefined}
						autofocus
						type="text"
						autocomplete="off"
						spellcheck="false"
						placeholder={text.searchPlaceholder}
						bind:value={query}
						oninput={() => (active = 0)}
						onkeydown={onInputKeydown}
					/>
				</div>

				<p class="visually-hidden" aria-live="polite">
					{format(text.searchCount, { count: items.length })}
				</p>

				<div
					id="{id}-results"
					class="results"
					role="listbox"
					aria-label={text.searchLabel}
					bind:this={list}
				>
					{#each grouped as group, groupIndex (groupIndex)}
						<div
							class="group"
							role="group"
							aria-labelledby={group.name ? `${id}-group-${groupIndex}` : undefined}
						>
							{#if group.name}<h2 id="{id}-group-{groupIndex}">{group.name}</h2>{/if}

							{#each group.items as { item, at } (item.slug)}
								<a
									id="{id}-option-{at}"
									class="row"
									role="option"
									aria-selected={at === active}
									tabindex="-1"
									data-active={at === active}
									href={resolve('/[lang=lang]/[slug]', { lang: language, slug: item.slug })}
									onclick={() => (open = false)}
									onmousemove={() => (active = at)}
								>
									<span class="text">
										<span class="title">
											{item.title}
											{#if query.trim() !== ''}
												{@const section = sectionOf.get(item.slug)}
												{#if section}<span class="section">{text.sections[section]}</span>{/if}
											{/if}
										</span>
										<span class="snippet">{item.snippet}</span>
									</span>
									{#if at === active}
										<i class="ri-corner-down-left-line enter" aria-hidden="true"></i>
									{/if}
								</a>
							{/each}
						</div>
					{:else}
						<p class="empty">{format(text.searchNothing, { query: query.trim() })}</p>
					{/each}
				</div>

				<footer>
					<span><Kbd>↑</Kbd><Kbd>↓</Kbd> {text.keyMove}</span>
					<span><Kbd>↵</Kbd> {text.keyOpen}</span>
					<span><Kbd>esc</Kbd> {text.keyClose}</span>
				</footer>
			</Dialog.Content>
		</Dialog.Positioner>
	</Portal>
</Dialog.Root>

<style>
	.trigger {
		justify-content: flex-start;
		width: 240px;
		padding-inline: var(--space-2) var(--space-1);
		border-color: var(--color-input-border);
		background: var(--color-field);
		color: var(--color-placeholder);
		font-weight: var(--font-weight-regular);
	}

	.trigger:hover {
		background: var(--color-field-hover);
	}

	.trigger i {
		font-size: var(--font-size-lg);
	}

	.placeholder {
		flex: 1;
		text-align: left;
	}

	.key {
		display: flex;
	}

	:global(.search-positioner[data-scope='dialog'][data-part='positioner']) {
		align-items: flex-start;
		padding-top: 12vh;
	}

	:global(.search-backdrop[data-scope='dialog'][data-part='backdrop']) {
		backdrop-filter: blur(2px);
	}

	:global(.search-content[data-scope='dialog'][data-part='content']) {
		--dialog-width: 40rem;

		margin: 0 auto;
		max-height: min(32rem, 76vh);
	}

	.field {
		display: flex;
		flex-shrink: 0;
		align-items: center;
		gap: var(--space-2);
		height: var(--control-height-lg);
		padding: 0 var(--space-3);
		border-bottom: 1px solid var(--color-border);
		color: var(--color-text-hint);
		font-size: var(--font-size-lg);
	}

	.field input {
		flex: 1;
		min-width: 0;
		border: none;
		background: none;
		color: var(--color-text);
		font: var(--font-body-lg);
	}

	.field input:focus {
		outline: none;
	}

	.field input::placeholder {
		color: var(--color-placeholder);
	}

	.results {
		flex: 1;
		min-height: 0;
		padding: var(--space-1);
		overflow-y: auto;
		overscroll-behavior: contain;
	}

	.group h2 {
		margin: 0;
		padding: var(--space-2) var(--space-2) var(--space-1);
		color: var(--color-text-hint);
		font: var(--font-heading-xs);
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}

	.row {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		padding: var(--space-2);
		border-radius: var(--radius-lg);
		color: var(--color-text);
		text-decoration: none;
	}

	.row[data-active='true'] {
		background: var(--color-secondary);
	}

	.text {
		display: grid;
		flex: 1;
		gap: var(--nudge-2);
		min-width: 0;
	}

	.title {
		display: flex;
		align-items: baseline;
		gap: var(--space-2);
		font: var(--font-heading-sm);
	}

	.section {
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	.snippet {
		overflow: hidden;
		color: var(--color-text-hint);
		font: var(--font-body-sm);
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.enter {
		color: var(--color-text-hint);
	}

	.empty {
		margin: 0;
		padding: var(--space-5) var(--space-2);
		color: var(--color-text-hint);
		text-align: center;
	}

	footer {
		display: flex;
		flex-shrink: 0;
		gap: var(--space-3);
		padding: var(--space-2) var(--space-3);
		border-top: 1px solid var(--color-border);
		background: var(--color-surface-alt);
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	footer span {
		display: flex;
		align-items: center;
		gap: var(--space-1);
	}

	@media (max-width: 55rem) {
		.trigger {
			width: var(--control-height);
			padding: 0;
			justify-content: center;
			border-color: transparent;
			background: transparent;
			color: var(--color-text-hint);
		}

		.placeholder,
		.key {
			display: none;
		}

		footer {
			display: none;
		}
	}
</style>
