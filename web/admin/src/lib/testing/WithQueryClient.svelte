<script lang="ts">
	import type { Component } from 'svelte';
	import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';

	/** Renders a component that reads the query client, as the panel's layout provides it. */
	type Props = {
		component: Component<Record<string, unknown>>;
		props: Record<string, unknown>;
	};

	let { component: Inner, props }: Props = $props();

	const client = new QueryClient({ defaultOptions: { queries: { enabled: false } } });
</script>

<QueryClientProvider {client}>
	<Inner {...props} />
</QueryClientProvider>
