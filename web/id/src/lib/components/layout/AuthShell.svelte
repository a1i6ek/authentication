<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Organization, PublicLanguage } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { supportLinks } from '#lib/utils/legal.js';
	import LanguagePicker from './LanguagePicker.svelte';
	import SecuredBy from './SecuredBy.svelte';
	import ThemeToggle from './ThemeToggle.svelte';

	type Props = {
		languages: PublicLanguage[];
		language: string;
		/** Whose support the footer names, where it is known. */
		organization?: Organization | null;
		children: Snippet;
	};

	let { languages, language, organization = null, children }: Props = $props();

	const t = useTranslator();

	const support = $derived(supportLinks(organization));
</script>

<!-- The frame around a page outside the account: signing in, or an error.
     On a phone the step fills the screen under a bar of its own; from 40rem
     it is a card, centred on a sunken page. -->
<div class="shell">
	<header class="bar">
		<LanguagePicker {languages} current={language} />
		<ThemeToggle />
	</header>

	<main>
		<div class="column">
			{@render children()}
		</div>
	</main>

	<footer>
		{#if support.length > 0}
			<p class="help">
				{t('shell.trouble')}
				{#each support as link, index (link.href)}
					{#if index > 0}<span aria-hidden="true">·</span>{/if}
					<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
					<a href={link.href}>{link.label}</a>
				{/each}
			</p>
		{/if}

		<SecuredBy />
	</footer>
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

	footer {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-2);
		padding: var(--space-4);
		border-top: 1px solid var(--color-border);
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
	}

	.help {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-2);
	}

	.help a {
		color: var(--color-text);
		font-weight: var(--font-weight-semibold);
	}

	@media (min-width: 40rem) {
		.shell {
			background: var(--color-surface-alt);
		}

		.bar {
			padding: 0 var(--space-4);
		}

		main {
			align-items: center;
			padding: var(--space-5) var(--space-5) var(--space-7);
		}

		footer {
			align-items: center;
			padding: var(--space-5);
			border-top: 0;
			text-align: center;
		}

		.help {
			justify-content: center;
		}
	}
</style>
