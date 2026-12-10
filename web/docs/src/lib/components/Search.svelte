<script lang="ts">
	import { resolve } from '$app/paths';
	import type { SearchEntry } from '#lib/content.js';
	import { format, type Language, type Text } from '#lib/i18n.js';
	import { search } from '#lib/search.js';

	let { language, text }: { language: Language; text: Text } = $props();

	let query = $state('');
	let open = $state(false);
	let index = $state<SearchEntry[]>([]);
	let loading: Promise<void> | undefined;
	let box: HTMLElement | undefined = $state();

	const results = $derived(search(index, query));
	const id = $props.id();

	// The index is fetched the first time the field is used, not with every page.
	function load(): void {
		loading ??= fetch(resolve('/[lang=lang]/search.json', { lang: language }))
			.then((response) => (response.ok ? response.json() : []))
			.then((entries: SearchEntry[]) => {
				index = entries;
			})
			.catch(() => {
				loading = undefined;
			});
		open = true;
	}

	// Listened for on the whole box, the field and its results alike.
	$effect(() => {
		box?.addEventListener('focusout', leave);
		box?.addEventListener('keydown', keys);
		return () => {
			box?.removeEventListener('focusout', leave);
			box?.removeEventListener('keydown', keys);
		};
	});

	function leave(event: FocusEvent): void {
		if (!box?.contains(event.relatedTarget as Node | null)) open = false;
	}

	function keys(event: KeyboardEvent): void {
		if (event.key === 'Escape') {
			open = false;
			box?.querySelector('input')?.focus();
		}
		if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
			const items = [...(box?.querySelectorAll<HTMLElement>('input, .result') ?? [])];
			const at = items.indexOf(document.activeElement as HTMLElement);
			const next = items[at + (event.key === 'ArrowDown' ? 1 : -1)];
			if (next) {
				event.preventDefault();
				next.focus();
			}
		}
	}
</script>

<div class="search" role="search" bind:this={box}>
	<label class="visually-hidden" for="{id}-query">{text.searchLabel}</label>
	<i class="ri-search-line icon" aria-hidden="true"></i>
	<input
		id="{id}-query"
		type="search"
		autocomplete="off"
		spellcheck="false"
		placeholder={text.searchPlaceholder}
		aria-controls="{id}-results"
		bind:value={query}
		onfocus={load}
		oninput={() => (open = true)}
	/>

	<div id="{id}-results" class="results" hidden={!open || query.trim() === ''}>
		<p class="visually-hidden" aria-live="polite">
			{format(text.searchCount, { count: results.length })}
		</p>
		{#if results.length === 0}
			<p class="nothing">{format(text.searchNothing, { query: query.trim() })}</p>
		{:else}
			<ul>
				{#each results as result (result.slug)}
					<li>
						<a
							class="result"
							href={resolve('/[lang=lang]/[slug]', { lang: language, slug: result.slug })}
							onclick={() => {
								open = false;
								query = '';
							}}
						>
							<span class="title">{result.title}</span>
							<span class="snippet">{result.snippet}</span>
						</a>
					</li>
				{/each}
			</ul>
		{/if}
	</div>
</div>

<style>
	.search {
		position: relative;
		width: 100%;
		max-width: 420px;
	}

	.icon {
		position: absolute;
		top: 50%;
		left: var(--space-3);
		color: var(--color-icon);
		font-size: var(--icon-md);
		transform: translateY(-50%);
		pointer-events: none;
	}

	input {
		width: 100%;
		height: var(--control-height);
		padding: 0 var(--space-3) 0 var(--space-6);
		border: var(--nudge-1) solid var(--color-input-border);
		border-radius: var(--radius-md);
		background: var(--color-input);
		color: var(--color-text);
		font: var(--font-body);
	}

	input::placeholder {
		color: var(--color-text-subtlest);
	}

	input:focus {
		border-color: var(--color-focus);
		outline: var(--nudge-1) solid var(--color-focus);
		outline-offset: 0;
	}

	.results {
		position: absolute;
		top: calc(100% + var(--space-1));
		right: 0;
		left: 0;
		z-index: 20;
		min-width: min(420px, calc(100vw - 2 * var(--page-gutter)));
		max-height: 70vh;
		overflow-y: auto;
		padding: var(--space-1) 0;
		border-radius: var(--radius-md);
		background: var(--color-surface-overlay);
		box-shadow: var(--shadow-overlay);
	}

	.results[hidden] {
		display: none;
	}

	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.result {
		display: grid;
		gap: var(--nudge-2);
		padding: var(--space-2) var(--space-3);
		border-left: var(--nudge-2) solid transparent;
		color: var(--color-text);
		text-decoration: none;
	}

	.result:hover,
	.result:focus-visible {
		border-left-color: var(--color-selected-border);
		background: var(--color-hover);
		outline: none;
	}

	.title {
		font: var(--font-heading-sm);
	}

	.snippet {
		overflow: hidden;
		color: var(--color-text-hint);
		font: var(--font-body-sm);
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
	}

	.nothing {
		margin: 0;
		padding: var(--space-2) var(--space-3);
		color: var(--color-text-hint);
	}
</style>
