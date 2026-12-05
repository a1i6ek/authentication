<script lang="ts">
	/** The organisation's mark: its uploaded logo, else the first letter of its name. */
	type Props = {
		src?: string;
		name: string;
		size?: 'sm' | 'md';
	};

	let { src, name, size = 'sm' }: Props = $props();

	let failed = $state('');

	const picture = $derived(src && src !== failed ? src : '');

	// The first character as a reader sees it, so a letter with an accent or
	// an emoji is not cut in half.
	const initial = $derived(Array.from(name.trim())[0]?.toLocaleUpperCase() ?? '');
</script>

<span class="logo {size}" class:picture aria-hidden="true">
	{#if picture}
		<img src={picture} alt="" onerror={() => (failed = picture)} />
	{:else}
		{initial}
	{/if}
</span>

<style>
	.logo {
		display: inline-flex;
		flex-shrink: 0;
		align-items: center;
		justify-content: center;
		overflow: hidden;
		aspect-ratio: 1;
		border-radius: var(--radius-lg);
		background: var(--color-accent);
		color: var(--color-accent-text);
		user-select: none;

		/* A monogram: the letter large in its tile, on a line box no taller
		   than the letter, so flex centring centres the letter itself. */
		font-family: var(--font-family-sans);
		font-weight: var(--font-weight-semibold);
		line-height: 1;
		letter-spacing: -0.02em;
		font-variant-numeric: lining-nums;
		-webkit-font-smoothing: antialiased;
	}

	.sm {
		width: 34px;
		font-size: var(--font-size-xl);
	}

	.md {
		width: var(--control-height);
		font-size: var(--font-size-lg);
	}

	.picture {
		background: transparent;
		color: inherit;
	}

	img {
		width: 100%;
		height: 100%;
		object-fit: contain;
	}
</style>
