<script lang="ts">
	import { createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { pageTitle } from '#lib/brand.js';
	import { IconButton, PageContainer, PageHeader } from '#lib/components/ui/index.js';
	import PhoneChannels from '#lib/components/phone/PhoneChannels.svelte';
	import { keys, languagesOptions, phoneOptions } from '#lib/query/index.js';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	const queryClient = useQueryClient();

	const settings = createQuery(() => phoneOptions(data.phone));
	const languages = createQuery(() => languagesOptions(data.languages));
	// The sign-in pages' languages: what a code can be asked for in.
	const pageLanguages = $derived(
		languages.data.languages.filter(
			(language) => language.is_enabled && language.apps.includes('id')
		)
	);

	function reload() {
		void queryClient.invalidateQueries({ queryKey: keys.phone.settings });
	}
</script>

<svelte:head><title>{pageTitle('Phone')}</title></svelte:head>

<PageHeader
	crumbs={['Dashboard', 'Phone']}
	description="How sign-in codes reach phones. People who sign in with a phone number pick one of the channels switched on here, each time. Turn the Phone number step on in a login flow to offer it."
>
	{#snippet secondary()}
		<IconButton icon="ri-refresh-line" label="Reload these settings" onclick={reload} />
	{/snippet}
</PageHeader>

<PageContainer size="lg">
	<PhoneChannels settings={settings.data} languages={pageLanguages} />
</PageContainer>
