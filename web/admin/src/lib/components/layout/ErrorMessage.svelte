<script lang="ts">
	import { resolve } from '$app/paths';
	import { pageTitle } from '#lib/brand.js';
	import { describeError } from '#lib/utils/error-page.js';
	import { Button, LinkButton } from '../ui/index.js';

	type Props = {
		status: number;
		/** What the load or the API said, if anything. */
		message?: string;
	};

	let { status, message }: Props = $props();

	const error = $derived(describeError(status, message));
</script>

<svelte:head>
	<title>{pageTitle(error.title)}</title>
</svelte:head>

<section class="error" aria-labelledby="error-title">
	<!-- A browser window holding the status. -->
	<svg viewBox="0 0 240 150" role="img" aria-label="Error {status}">
		<rect class="window" x="1" y="1" width="238" height="148" rx="8" />
		<path class="bar" d="M1 29h238V9a8 8 0 0 0-8-8H9a8 8 0 0 0-8 8z" />
		<path class="edge" d="M1 29h238" />
		<circle class="dot" cx="15" cy="15" r="3" />
		<circle class="dot" cx="26" cy="15" r="3" />
		<circle class="dot" cx="37" cy="15" r="3" />
		<rect class="address" x="52" y="9" width="136" height="12" rx="6" />
		<text x="120" y="108" text-anchor="middle" font-size="56">{status}</text>
	</svg>

	<div class="words">
		<h1 id="error-title">{error.title}</h1>
		<p>{error.description}</p>
	</div>

	<div class="actions">
		{#if error.retry}
			<Button icon="ri-refresh-line" onclick={() => location.reload()}>Try again</Button>
		{/if}
		<LinkButton href={resolve('/(panel)')} variant={error.retry ? 'outline' : 'solid'}>
			Go to overview
		</LinkButton>
	</div>
</section>

<style>
	.error {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-5);
		width: 100%;
		max-width: 28rem;
		margin: auto;
		padding-block: var(--space-6);
		text-align: center;
	}

	svg {
		width: 100%;
		max-width: 15rem;
	}

	.window {
		fill: var(--color-surface);
		stroke: var(--color-border);
	}

	.bar {
		fill: var(--color-surface-alt);
		stroke: var(--color-border);
	}

	.edge {
		stroke: var(--color-border);
	}

	.dot {
		fill: var(--color-border-strong);
	}

	.address {
		fill: var(--color-secondary);
	}

	text {
		fill: var(--color-brand);
		font-family: var(--font-family-sans);
		font-weight: var(--font-weight-semibold);
	}

	.words {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		color: var(--color-text-hint);
		line-height: var(--line-height-body);
	}

	h1 {
		color: var(--color-text);
		font-size: var(--font-size-2xl);
		line-height: 1.25;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-2);
	}
</style>
