<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Organization, PublicLanguage } from '#lib/api/index.js';
	import AppMark from '#lib/components/auth/AppMark.svelte';
	import { useTranslator } from '#lib/i18n/index.js';
	import { supportLinks } from '#lib/utils/legal.js';
	import LanguagePicker from './LanguagePicker.svelte';
	import ThemeToggle from './ThemeToggle.svelte';

	type Props = {
		languages: PublicLanguage[];
		language: string;
		/** Whose pages these are: its mark, name and support, where known. */
		organization?: Organization | null;
		children: Snippet;
	};

	let { languages, language, organization = null, children }: Props = $props();

	const t = useTranslator();

	const support = $derived(supportLinks(organization));
	const name = $derived(organization?.name ?? '');
</script>

{#snippet help()}
	<p class="help">
		{t('shell.trouble')}
		{#each support as link, index (link.href)}
			{#if index > 0}<span aria-hidden="true">·</span>{/if}
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
			<a href={link.href}>{link.label}</a>
		{/each}
	</p>
{/snippet}

<!-- The frame around a page outside the account: signing in, or an error.
     From 56rem the organisation's panel stands beside the form; below, the
     form is the page, its mark in the bar above it. -->
<div class="shell">
	<aside class="panel">
		<div class="identity">
			<AppMark {name} logo={organization?.logo_url} size={40} />
			{#if name}<span class="name">{name}</span>{/if}
		</div>

		<div class="pitch">
			<p class="headline">{t('shell.headline')}</p>
			<p class="lede">{t('shell.lede')}</p>
		</div>

		{#if support.length > 0}{@render help()}{/if}
	</aside>

	<div class="side">
		<header class="bar">
			<div class="identity compact">
				<AppMark {name} logo={organization?.logo_url} size={28} />
				{#if name}<span class="name">{name}</span>{/if}
			</div>
			<div class="tools">
				<LanguagePicker {languages} current={language} />
				<ThemeToggle />
			</div>
		</header>

		<main>
			<div class="column">
				{@render children()}
			</div>
		</main>

		{#if support.length > 0}
			<footer>{@render help()}</footer>
		{/if}
	</div>
</div>

<style>
	.shell {
		display: grid;
		min-height: 100dvh;
		padding: env(safe-area-inset-top) env(safe-area-inset-right) env(safe-area-inset-bottom)
			env(safe-area-inset-left);
		background: var(--color-surface);
	}

	.panel {
		display: none;
	}

	.side {
		display: grid;
		grid-template-rows: auto 1fr auto;
		min-width: 0;
	}

	.bar {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		height: var(--bar-height);
		padding: 0 var(--space-3) 0 var(--space-4);
	}

	.identity {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-width: 0;
	}

	.compact {
		gap: var(--space-2);
	}

	.name {
		overflow: hidden;
		font: var(--font-heading-md);
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.compact .name {
		font: var(--font-heading-sm);
	}

	.tools {
		display: flex;
		align-items: center;
		gap: var(--space-1);
	}

	main {
		display: flex;
		justify-content: center;
		padding: var(--space-3) var(--space-4) var(--space-6);
	}

	.column {
		width: 100%;
		max-width: var(--auth-width);
	}

	footer {
		padding: var(--space-4);
		border-top: 1px solid var(--color-border);
		color: var(--color-text-hint);
		font: var(--font-body);
	}

	.help {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-2);
	}

	.help a {
		color: inherit;
		font-weight: var(--font-weight-semibold);
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}

	@media (min-width: 40rem) {
		main {
			align-items: center;
			padding: var(--space-5) var(--space-5) var(--space-7);
		}

		footer {
			border-top: 0;
		}

		.help {
			justify-content: center;
		}
	}

	@media (min-width: 56rem) {
		.shell {
			grid-template-columns: minmax(22rem, var(--auth-panel-width)) 1fr;
		}

		.panel {
			position: sticky;
			top: 0;
			display: flex;
			flex-direction: column;
			justify-content: space-between;
			gap: var(--space-6);
			height: 100dvh;
			padding: var(--space-6);
			overflow: hidden;
			background:
				radial-gradient(circle at 110% -10%, var(--auth-panel-glow) 0 38%, transparent 38%),
				radial-gradient(circle at -20% 115%, var(--auth-panel-glow) 0 30%, transparent 30%),
				var(--auth-panel-surface);
			color: var(--auth-panel-text);
		}

		.pitch {
			display: flex;
			flex-direction: column;
			gap: var(--space-3);
			max-width: 24rem;
		}

		/* The initial reads as a tile on the brand's colour, not into it. */
		.panel :global(.initial) {
			background: var(--auth-panel-text);
			color: var(--auth-panel-surface);
		}

		.headline {
			font: var(--font-display);
			letter-spacing: -0.02em;
		}

		.lede {
			color: var(--auth-panel-hint);
			font: var(--font-body-lg);
		}

		.panel .help {
			justify-content: flex-start;
			padding-top: var(--space-4);
			border-top: 1px solid var(--auth-panel-line);
			color: var(--auth-panel-hint);
			font: var(--font-body);
		}

		.panel .help a {
			color: var(--auth-panel-text);
		}

		.bar {
			justify-content: flex-end;
			padding: 0 var(--space-4);
		}

		.compact,
		footer {
			display: none;
		}

		/* Anchored near the top, so switching email and phone does not move
		   the heading. */
		main {
			align-items: flex-start;
			padding-top: 14vh;
		}
	}
</style>
