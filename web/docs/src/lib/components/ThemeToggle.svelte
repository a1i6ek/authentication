<script lang="ts">
	import type { Text } from '#lib/i18n.js';
	import Tooltip from './ui/Tooltip.svelte';

	let { text }: { text: Text } = $props();

	// The admin panel's toggle (web/admin ThemeToggle). Which icon shows is the stylesheet's
	// to say, from the theme applied, so the page renders right before any script runs.
	function toggle() {
		const root = document.documentElement;
		const dark =
			root.dataset.theme === 'dark' ||
			(root.dataset.theme !== 'light' && matchMedia('(prefers-color-scheme: dark)').matches);
		const next = dark ? 'light' : 'dark';
		root.dataset.theme = next;
		try {
			localStorage.setItem('theme', next);
		} catch {
			// Not kept; it still applies to this page.
		}
	}
</script>

<Tooltip label={text.switchTheme}>
	{#snippet children(trigger)}
		<button
			{...trigger()}
			type="button"
			class="control"
			data-icon="true"
			data-size="md"
			data-variant="ghost"
			data-palette="neutral"
			onclick={toggle}
			aria-label={text.themeLabel}
		>
			<span class="icons">
				<span class="moon"><i class="ri-moon-line" aria-hidden="true"></i></span>
				<span class="sun"><i class="ri-sun-line" aria-hidden="true"></i></span>
			</span>
		</button>
	{/snippet}
</Tooltip>

<style>
	.icons {
		position: relative;
		display: grid;
		place-items: center;
		width: var(--icon-lg);
		height: var(--icon-lg);
		font-size: var(--font-size-lg);
	}

	.moon,
	.sun {
		position: absolute;
		display: grid;
		place-items: center;
		transition:
			opacity var(--speed-slow) ease,
			transform var(--speed-slow) cubic-bezier(0.4, 0, 0.2, 1);
	}

	.sun {
		opacity: 0;
		transform: rotate(-90deg) scale(0.5);
	}

	:global([data-theme='dark']) .sun {
		opacity: 1;
		transform: rotate(0) scale(1);
	}

	:global([data-theme='dark']) .moon {
		opacity: 0;
		transform: rotate(90deg) scale(0.5);
	}

	@media (prefers-color-scheme: dark) {
		:global(:root:not([data-theme='light'])) .sun {
			opacity: 1;
			transform: rotate(0) scale(1);
		}

		:global(:root:not([data-theme='light'])) .moon {
			opacity: 0;
			transform: rotate(90deg) scale(0.5);
		}
	}
</style>
