<script lang="ts">
	import type { Text } from '#lib/i18n.js';

	let { text }: { text: Text } = $props();

	type Theme = 'light' | 'dark';

	// Rendering knows no theme; the browser's is read once mounted.
	let current = $state<Theme | undefined>();

	$effect(() => {
		const chosen = document.documentElement.dataset.theme;
		current =
			chosen === 'light' || chosen === 'dark'
				? chosen
				: matchMedia('(prefers-color-scheme: dark)').matches
					? 'dark'
					: 'light';
	});

	function toggle() {
		const next: Theme = current === 'dark' ? 'light' : 'dark';
		current = next;
		document.documentElement.dataset.theme = next;
		try {
			localStorage.setItem('theme', next);
		} catch {
			// Not kept; it still applies to this page.
		}
	}
</script>

<button
	type="button"
	class="toggle"
	onclick={toggle}
	aria-label={current === 'dark' ? text.lightTheme : text.darkTheme}
	title={current === 'dark' ? text.lightTheme : text.darkTheme}
>
	<i class={current === 'dark' ? 'ri-sun-line' : 'ri-moon-line'} aria-hidden="true"></i>
</button>

<style>
	.toggle {
		display: grid;
		flex: none;
		place-items: center;
		width: var(--space-6);
		height: var(--space-6);
		border: 0;
		border-radius: var(--radius-sm);
		background: transparent;
		color: var(--color-text-hint);
		font: var(--font-body-lg);
		cursor: pointer;
	}

	.toggle:hover {
		background: var(--color-hover);
		color: var(--color-text);
	}

	.toggle:focus-visible {
		outline: var(--nudge-2) solid var(--color-focus);
		outline-offset: var(--nudge-2);
	}
</style>
