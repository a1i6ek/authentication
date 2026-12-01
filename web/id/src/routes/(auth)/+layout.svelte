<script lang="ts">
	import { AuthShell } from '#lib/components/layout/index.js';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
</script>

<AuthShell languages={data.languages} language={data.language} organization={data.organization}>
	{@render children()}
</AuthShell>
