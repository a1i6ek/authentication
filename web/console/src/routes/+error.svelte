<script lang="ts">
	import { page } from '$app/state';
	import ErrorMessage from '#lib/components/layout/ErrorMessage.svelte';
	import { ThemeToggle } from '#lib/components/ui/index.js';
</script>

<!-- An address with no page, or a panel that could not be loaded at all: what
     goes wrong inside the panel is shown there ((panel)/+error.svelte). -->
<main>
	<div class="corner"><ThemeToggle /></div>

	<ErrorMessage status={page.status} message={page.error?.message} />
</main>

<style>
	main {
		display: grid;
		min-height: 100dvh;
		padding: var(--space-5);
	}

	.corner {
		position: fixed;
		top: var(--space-3);
		right: var(--space-3);
		color: var(--color-text-hint);
	}
</style>
