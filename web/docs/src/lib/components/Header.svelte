<script lang="ts">
	import { resolve } from '$app/paths';
	import type { NavSection } from '#lib/content.js';
	import { LANGUAGES, TEXT, type Language, type Text } from '#lib/i18n.js';
	import BrandLogo from './BrandLogo.svelte';
	import SearchDialog from './SearchDialog.svelte';
	import ThemeToggle from './ThemeToggle.svelte';
	import IconButton from './ui/IconButton.svelte';

	let {
		language,
		text,
		navigation,
		slug,
		menuOpen,
		onMenu
	}: {
		language: Language;
		text: Text;
		navigation: NavSection[];
		/** The article open, so switching language keeps it; none on the home page. */
		slug?: string;
		/** Whether the sidebar is open as a panel, on a narrow screen. */
		menuOpen: boolean;
		onMenu: () => void;
	} = $props();
</script>

<!-- The admin panel's header: fixed, the menu button and the logo at the start, the tools at
     the end. The menu button is there only where the sidebar is a panel. -->
<header>
	<div class="start">
		<span class="menu">
			<IconButton
				icon={menuOpen ? 'ri-close-line' : 'ri-menu-line'}
				label={text.menu}
				placement="right"
				expanded={menuOpen}
				controls="sidebar"
				onclick={onMenu}
			/>
		</span>

		<a class="home" href={resolve('/[lang=lang]', { lang: language })}>
			<BrandLogo height={26} label="Avtotet" />
			<span class="divider" aria-hidden="true"></span>
			<span class="name">{text.title}</span>
		</a>
	</div>

	<div class="end">
		<SearchDialog {language} {text} {navigation} />

		<nav class="languages" aria-label={text.language}>
			{#each LANGUAGES as lang (lang)}
				<a
					href={slug
						? resolve('/[lang=lang]/[slug]', { lang, slug })
						: resolve('/[lang=lang]', { lang })}
					hreflang={lang}
					{lang}
					aria-current={lang === language ? 'true' : undefined}
					aria-label={TEXT[lang].languageName}>{lang.toUpperCase()}</a
				>
			{/each}
		</nav>

		<ThemeToggle {text} />
	</div>
</header>

<style>
	header {
		position: fixed;
		top: 0;
		right: 0;
		left: 0;
		z-index: 10;
		display: flex;
		align-items: center;
		gap: var(--space-2);
		height: var(--header-height);
		padding: 0 var(--page-gutter) 0 var(--space-4);
		border-bottom: 1px solid var(--color-border);
		background: var(--color-surface);
	}

	.start,
	.end {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
	}

	.end {
		flex: none;
		margin-left: auto;
	}

	.menu {
		display: none;
	}

	.home {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-width: 0;
		padding: var(--space-1);
		border-radius: var(--radius-md);
		color: var(--color-text);
		text-decoration: none;
	}

	.home:hover {
		text-decoration: none;
	}

	.divider {
		flex: none;
		width: 1px;
		height: 20px;
		background: var(--color-border);
	}

	.name {
		overflow: hidden;
		color: var(--color-text-hint);
		font: var(--font-heading-sm);
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	/* Two languages side by side, the one being read drawn as the sidebar's current row. */
	.languages {
		display: flex;
		gap: var(--nudge-2);
		padding: var(--nudge-2);
		border-radius: var(--radius-md);
		background: var(--color-secondary);
	}

	.languages a {
		display: grid;
		place-items: center;
		min-width: 32px;
		height: 24px;
		padding: 0 var(--space-2);
		border-radius: var(--radius-sm);
		color: var(--color-text-hint);
		font: var(--font-heading-xs);
		text-decoration: none;
		transition:
			background-color var(--speed-fast),
			color var(--speed-fast);
	}

	.languages a:hover {
		background: var(--color-secondary-alt);
		color: var(--color-text);
	}

	.languages a[aria-current] {
		background: var(--nav-current);
		color: var(--nav-current-text);
	}

	@media (max-width: 55rem) {
		header {
			gap: var(--space-1);
			padding-left: var(--space-2);
		}

		.start,
		.end {
			gap: var(--space-1);
		}

		.menu {
			display: flex;
		}
	}

	@media (max-width: 40rem) {
		.divider,
		.name {
			display: none;
		}
	}
</style>
