<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Application, Organization } from '#lib/api/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { legalLinks } from '#lib/utils/legal.js';
	import AppMark from './AppMark.svelte';

	type Props = {
		application?: Application | null;
		organization?: Organization | null;
		title: string;
		subtitle?: string;
		children: Snippet;
		below?: Snippet;
	};

	let {
		application = null,
		organization = null,
		title,
		subtitle,
		children,
		below
	}: Props = $props();

	const t = useTranslator();
	const uid = $props.id();

	const legal = $derived(legalLinks(application, organization));
</script>

<section class="card" aria-labelledby="auth-title-{uid}">
	<header class:marked={application !== null}>
		<!-- The organisation's mark is the shell's; an application's own is
		     shown here, as the one being signed in to. -->
		{#if application}
			<AppMark
				name={application.name}
				logo={application.logo_url || organization?.logo_url}
				size={48}
			/>
		{/if}
		<h1 id="auth-title-{uid}">{title}</h1>
		{#if subtitle}<p class="subtitle">{subtitle}</p>{/if}
	</header>

	<div class="body">
		{@render children()}
	</div>
</section>

{#if below}
	<p class="below">{@render below()}</p>
{/if}

{#if legal.length > 0}
	<nav class="legal" aria-label={t('legal.label')}>
		{#each legal as link (link.key)}
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
			<a href={link.href} target="_blank" rel="noopener noreferrer">{t(link.key)}</a>
		{/each}
	</nav>
{/if}

<style>
	/* Mobile first: the step is the page, its heading on the same left edge
	   as every field and button under it. */
	.card {
		width: 100%;
	}

	header {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-2);
		margin-bottom: var(--space-5);
	}

	h1 {
		font: var(--font-display);
		letter-spacing: -0.02em;
	}

	.marked h1 {
		margin-top: var(--space-3);
	}

	.subtitle {
		color: var(--color-text-hint);
		font-size: var(--font-size-lg);
		line-height: 1.45;
		overflow-wrap: anywhere;
	}

	.body {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.below {
		margin-top: var(--space-5);
		color: var(--color-text-hint);
	}

	.below :global(a) {
		font-weight: var(--font-weight-semibold);
	}

	.legal {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-4);
		margin-top: var(--space-4);
		font-size: var(--font-size-md);
	}

	.legal a {
		color: var(--color-text-hint);
	}

	.legal a:hover {
		color: var(--color-text);
	}

	@media (min-width: 40rem) {
		.card {
			padding: var(--space-6);
			border: 1px solid var(--color-border);
			border-radius: var(--app-radius);
			background: var(--color-surface);
			box-shadow: var(--ds-shadow-raised);
		}

		.below {
			text-align: center;
		}

		.legal {
			justify-content: center;
		}
	}

	/* Beside the brand panel the form stands on the page itself. */
	@media (min-width: 56rem) {
		.card {
			padding: 0;
			border: 0;
			background: none;
			box-shadow: none;
		}

		.below,
		.legal {
			justify-content: flex-start;
			text-align: start;
		}
	}
</style>
