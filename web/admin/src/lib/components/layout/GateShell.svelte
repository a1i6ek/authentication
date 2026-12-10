<script lang="ts">
	import type { Snippet } from 'svelte';
	import { BRAND } from '#lib/brand.js';
	import { BrandLogo, Card, ThemeToggle } from '../ui/index.js';

	type Props = {
		title: string;
		description?: string;
		/** `sm` for a sign-in form, `md` for one with more to read. */
		width?: 'sm' | 'md';
		children: Snippet;
	};

	let { title, description, width = 'sm', children }: Props = $props();
</script>

<!-- A page outside the panel: signing in, or setting up what signing in needs, under the
     company's logo. -->
<main>
	<div class="corner"><ThemeToggle /></div>

	<div class={['column', width]}>
		<div class="logo"><BrandLogo height={32} label={BRAND.company} /></div>

		<Card padded>
			<div class="content">
				<header>
					<h1>{title}</h1>
					{#if description}<p>{description}</p>{/if}
				</header>

				{@render children()}
			</div>
		</Card>
	</div>
</main>

<style>
	main {
		display: grid;
		place-items: center;
		min-height: 100dvh;
		padding: var(--space-5);
	}

	.corner {
		position: fixed;
		top: var(--space-3);
		right: var(--space-3);
		color: var(--color-text-hint);
	}

	.column {
		width: 100%;
	}

	.sm {
		max-width: 22rem;
	}

	.md {
		max-width: 28rem;
	}

	.content {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		padding: var(--space-2);
	}

	/* What the page holds — a form, a step — lays itself out the same way. */
	.content > :global(form) {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	header {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}

	.logo {
		display: flex;
		justify-content: center;
		margin-bottom: var(--space-5);
	}

	h1 {
		font-size: var(--font-size-lg);
	}

	header p {
		color: var(--color-text-hint);
		line-height: 1.5;
	}
</style>
