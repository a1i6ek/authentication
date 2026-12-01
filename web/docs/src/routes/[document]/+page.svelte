<script lang="ts">
	import { pageTitle } from '#lib/brand.js';
	// By its path, since the package does not export it. Vite serves it as it
	// is, compressed, at an address that changes when it does.
	import scalar from '../../../node_modules/@scalar/api-reference/dist/browser/standalone.js?url';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<svelte:head>
	<title>{pageTitle(data.title)}</title>
	<script defer src={scalar}></script>
	<script defer src="/start.js"></script>
</svelte:head>

<!-- Scalar's own rendering of the API's description, never of anything a
     reader sends; the policy runs no script written into it. -->
<!-- eslint-disable-next-line svelte/no-at-html-tags -->
{@html data.reference}
