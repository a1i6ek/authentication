<script lang="ts">
	import { page } from '$app/state';
	import { ErrorCard } from '#lib/components/auth/index.js';
	import { AuthShell } from '#lib/components/layout/index.js';
	import type { LayoutData } from './$types';

	// What the root layout loaded, which is all there is for an address with
	// no page. There is no catch-all route to load more: it would take the
	// provider's paths (/oauth2/…) from links followed in the browser.
	const data = $derived(page.data as LayoutData);
</script>

<AuthShell languages={data.languages} language={data.language}>
	<ErrorCard status={page.status} />
</AuthShell>
