<script lang="ts">
	import { resolve } from '$app/paths';
	import type { NavSection } from '#lib/content.js';
	import type { Language, Text } from '#lib/i18n.js';

	let {
		language,
		text,
		navigation,
		current,
		open,
		onClose
	}: {
		language: Language;
		text: Text;
		navigation: NavSection[];
		/** The article open; none on the home page. */
		current?: string;
		/** Open as a panel, on a narrow screen; a wide one always shows it. */
		open: boolean;
		onClose: () => void;
	} = $props();
</script>

{#if open}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div class="backdrop" onclick={onClose}></div>
{/if}

<!-- The admin panel's sidebar: fixed under the header, its rows the panel's navigation rows. -->
<aside id="sidebar" class:open>
	<nav aria-label={text.navigation}>
		{#each navigation as group (group.section)}
			<section aria-labelledby="nav-{group.section}">
				<h2 id="nav-{group.section}">{text.sections[group.section]}</h2>
				<ul>
					{#each group.pages as page (page.slug)}
						{@const here = page.slug === current}
						<li>
							<a
								class="row"
								class:current={here}
								href={resolve('/[lang=lang]/[slug]', { lang: language, slug: page.slug })}
								aria-current={here ? 'page' : undefined}
							>
								<i
									class={here ? page.icon.replace(/-line$/, '-fill') : page.icon}
									style:font-size="18px"
									aria-hidden="true"
								></i>
								<span class="label">{page.title}</span>
							</a>
						</li>
					{/each}
				</ul>
			</section>
		{/each}
	</nav>
</aside>

<style>
	aside {
		position: fixed;
		top: var(--header-height);
		bottom: 0;
		left: 0;
		z-index: 9;
		display: flex;
		flex-direction: column;
		width: var(--docs-sidebar-width);
		border-right: 1px solid var(--color-border);
		background: var(--nav-surface);
	}

	nav {
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: var(--space-3);
		padding: var(--space-3) var(--space-2);
		overflow: hidden auto;
		overscroll-behavior: contain;
		scrollbar-color: transparent transparent;
	}

	nav:hover {
		scrollbar-color: var(--scrollbar-thumb) transparent;
	}

	h2 {
		margin: 0;
		padding: 0 var(--space-2) var(--space-1);
		color: var(--color-text-hint);
		font: var(--font-heading-xs);
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}

	ul {
		display: grid;
		gap: var(--nudge-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.row {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--nav-item-height);
		padding: var(--nudge-6) var(--space-2);
		border-radius: var(--radius-control);
		color: var(--nav-text);
		font-weight: var(--font-weight-medium);
		font-size: var(--font-size-md);
		line-height: var(--line-height-md);
		text-decoration: none;
		transition:
			background-color var(--speed-fast),
			color var(--speed-fast);
	}

	.row i {
		flex: none;
		width: 20px;
		color: var(--nav-icon);
		text-align: center;
	}

	.label {
		min-width: 0;
	}

	.row:hover {
		background: var(--nav-hover);
		text-decoration: none;
	}

	.row:hover i {
		color: var(--nav-text);
	}

	.row:focus-visible {
		outline: var(--ds-border-width-focused) solid var(--ds-border-focused);
		outline-offset: calc(-1 * var(--ds-border-width-focused));
	}

	.row.current,
	.row.current i {
		background: var(--nav-current);
		color: var(--nav-current-text);
	}

	.row.current:hover {
		background: var(--nav-current-hover);
	}

	.backdrop {
		display: none;
	}

	@media (max-width: 55rem) {
		aside {
			width: min(17rem, 82vw);
			box-shadow: var(--shadow-md);
			transform: translateX(-100%);
			visibility: hidden;
			transition:
				transform var(--speed-slow) cubic-bezier(0.4, 0, 0.2, 1),
				visibility var(--speed-slow);
		}

		aside.open {
			transform: translateX(0);
			visibility: visible;
		}

		.backdrop {
			position: fixed;
			inset: var(--header-height) 0 0 0;
			z-index: 8;
			display: block;
			background: var(--color-overlay);
			animation: fade var(--speed) ease-out;
		}
	}

	@keyframes fade {
		from {
			opacity: 0;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		aside {
			transition: none;
		}

		.backdrop {
			animation: none;
		}
	}
</style>
