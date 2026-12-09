<script lang="ts">
	import type { IconName } from './icon';

	type Props = {
		src?: string;
		icon?: IconName;
		text?: string;
		size?: 'xs' | 'sm' | 'md';
		shape?: 'square' | 'circle';
		tone?: 'neutral' | 'accent';
		bare?: boolean;
	};

	let {
		src,
		icon,
		text,
		size = 'sm',
		shape = 'square',
		tone = 'neutral',
		bare = false
	}: Props = $props();

	let failed = $state('');

	const picture = $derived(src && src !== failed ? src : '');

	const glyph = { xs: 14, sm: 16, md: 18 };
</script>

<span
	class="thumb {size} {shape} {tone}"
	class:picture
	class:bare={bare && picture}
	aria-hidden="true"
>
	{#if picture}
		<img src={picture} alt="" onerror={() => (failed = picture)} />
	{:else if icon}
		<i class={icon} style:font-size="{glyph[size]}px" aria-hidden="true"></i>
	{:else if text}
		{text}
	{/if}
</span>

<style>
	.thumb {
		display: inline-flex;
		flex-shrink: 0;
		align-items: center;
		justify-content: center;
		overflow: hidden;
		aspect-ratio: 1;
		border-radius: var(--radius-lg);
		background: var(--color-surface-alt);
		color: var(--color-text-hint);
		font-size: var(--font-size-sm);
		font-weight: var(--font-weight-semibold);
		letter-spacing: 0.02em;
	}

	.xs {
		width: 28px;
		font-size: var(--font-size-xs);
	}

	.sm {
		width: 34px;
	}

	.md {
		width: var(--control-height);
		font-size: var(--font-size-md);
	}

	.circle {
		border-radius: var(--radius-round);
	}

	.accent {
		border-color: transparent;
		background: var(--color-accent);
		color: var(--color-accent-text);
		font-weight: var(--font-weight-semibold);
	}

	.picture {
		border-color: var(--color-border);
		background: var(--color-surface-alt);
	}

	.picture.bare {
		border: none;
		border-radius: 0;
		background: transparent;
	}

	.picture.bare.circle {
		border-radius: var(--radius-round);
	}

	img {
		width: 100%;
		height: 100%;
		object-fit: contain;
	}
</style>
