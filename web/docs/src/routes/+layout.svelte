<script lang="ts">
	import favicon from '#lib/assets/favicon.svg';
	import textFont from '#lib/assets/fonts/fira-sans/fira-sans-latin-400-normal.woff2';
	import 'remixicon/fonts/remixicon.css';
	import '#lib/styles/fonts.css';
	import '#lib/styles/app.css';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} type="image/svg+xml" />
	<!-- The text face's Latin file, fetched with the page instead of after its stylesheet. -->
	<link rel="preload" href={textFont} as="font" type="font/woff2" crossorigin="anonymous" />
</svelte:head>

{@render children()}
