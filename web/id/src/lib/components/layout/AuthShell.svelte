<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Organization, PublicLanguage } from '#lib/api/index.js';
	import { BRAND } from '#lib/brand.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { supportLinks } from '#lib/utils/legal.js';
	import BrandLogo from './BrandLogo.svelte';
	import LanguagePicker from './LanguagePicker.svelte';
	import ThemeToggle from './ThemeToggle.svelte';

	type Props = {
		languages: PublicLanguage[];
		language: string;
		/** Whose pages these are: how to reach its support, where known. */
		organization?: Organization | null;
		children: Snippet;
	};

	let { languages, language, organization = null, children }: Props = $props();

	const t = useTranslator();

	const support = $derived(supportLinks(organization));
</script>

<!-- The frame around a page outside the account: signing in, or an error.
     One quiet column: the company's logo above the step, the language
     and theme in the corner, and how to get help below. -->
<div class="shell">
	<header class="bar">
		<LanguagePicker {languages} current={language} />
		<ThemeToggle />
	</header>

	<main>
		<div class="column">
			<div class="identity"><BrandLogo height={32} label={BRAND.company} /></div>

			{@render children()}
		</div>
	</main>

	{#if support.length > 0}
		<footer>
			{t('shell.trouble')}
			{#each support as link, index (link.href)}
				{#if index > 0}<span aria-hidden="true">·</span>{/if}
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
				<a href={link.href}>{link.label}</a>
			{/each}
		</footer>
	{/if}
</div>

<style>
	.shell {
		display: grid;
		grid-template-rows: auto 1fr auto;
		min-height: 100dvh;
		padding: env(safe-area-inset-top) env(safe-area-inset-right) env(safe-area-inset-bottom)
			env(safe-area-inset-left);
		background: var(--color-surface);
	}

	.bar {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: var(--space-1);
		height: var(--bar-height);
		padding: 0 var(--space-3);
	}

	main {
		display: flex;
		justify-content: center;
		padding: var(--space-2) var(--space-4) var(--space-6);
	}

	.column {
		width: 100%;
		max-width: var(--auth-width);
	}

	.identity {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-width: 0;
		margin-bottom: var(--space-5);
	}

	footer {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-1) var(--space-2);
		padding: var(--space-4);
		color: var(--color-text-hint);
		font: var(--font-body-sm);
	}

	footer a {
		color: inherit;
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}

	footer a:hover {
		color: var(--color-text);
	}

	/* From a tablet up the step is a card on a sunken page, the logo centred
	   above it. */
	@media (min-width: 40rem) {
		.shell {
			background: var(--color-surface-alt);
		}

		main {
			align-items: flex-start;
			padding-top: 8vh;
		}

		.identity {
			justify-content: center;
		}
	}
</style>
