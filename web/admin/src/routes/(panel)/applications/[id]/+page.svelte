<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { createQuery } from '@tanstack/svelte-query';
	import { ADMIN_API_PATH, pageTitle } from '#lib/brand.js';
	import { Badge, CopyButton, PageHeader, Tabs, type Tab } from '#lib/components/ui/index.js';
	import { can } from '#lib/permissions.js';
	import { applicationAccessOptions, applicationOptions } from '#lib/query/index.js';
	import ApplicationActivity from '#lib/components/applications/ApplicationActivity.svelte';
	import ApplicationApis from '#lib/components/applications/ApplicationApis.svelte';
	import ApplicationCredentials from '#lib/components/applications/ApplicationCredentials.svelte';
	import ApplicationOverview from '#lib/components/applications/ApplicationOverview.svelte';
	import ApplicationSettings from '#lib/components/applications/ApplicationSettings.svelte';
	import ClientSetup from '#lib/components/applications/ClientSetup.svelte';
	import MachineSetup from '#lib/components/applications/MachineSetup.svelte';
	import TokenPreviewPanel from '#lib/components/applications/TokenPreviewPanel.svelte';
	import { profiles } from '#lib/components/applications/applications.js';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	const query = createQuery(() => applicationOptions(data.application.id, data.application));
	const application = $derived(query.data);

	const editable = $derived(can(data.admin, 'applications.write', application.id));
	const kind = $derived(profiles[application.profile]);

	let tab = $derived<string>(data.tab);

	/** What it may call, for its Connect tab: asked for only there. */
	const access = createQuery(() => ({
		...applicationAccessOptions(application.id),
		enabled: tab === 'connect'
	}));

	function show(value: string) {
		tab = value;

		const url = new URL(page.url.href);
		if (value === 'overview') url.searchParams.delete('tab');
		else url.searchParams.set('tab', value);

		// The same page, with only its query changed.
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		void goto(url, { shallow: true, replace: true, state: page.state });
	}

	const tabs: Tab[] = [
		{ value: 'overview', label: 'Overview', icon: 'ri-dashboard-line' },
		{ value: 'connect', label: 'Connect', icon: 'ri-plug-line' },
		{ value: 'apis', label: 'API access', icon: 'ri-code-box-line' },
		{ value: 'credentials', label: 'Credentials', icon: 'ri-key-2-line' },
		{ value: 'settings', label: 'Settings', icon: 'ri-settings-3-line' },
		{ value: 'activity', label: 'Activity', icon: 'ri-history-line' }
	];

	const adminApiUrl = $derived(`${page.url.origin}${ADMIN_API_PATH}`);
</script>

<svelte:head><title>{pageTitle(application.name, 'Applications')}</title></svelte:head>

<div class="page">
	<div class="heading">
		<PageHeader
			crumbs={[
				'Dashboard',
				{ label: 'Applications', href: resolve('/(panel)/applications') },
				application.name
			]}
		>
			{#snippet meta()}
				<Badge>
					<i class={kind.icon} style:font-size="12px" aria-hidden="true"></i>
					{kind.label}
				</Badge>
				{#if !application.is_enabled}
					<Badge>Disabled</Badge>
				{/if}
			{/snippet}
		</PageHeader>

		<div class="identifier">
			<code title="Client ID">{application.client_id}</code>
			<CopyButton value={application.client_id} label="client ID" />
		</div>

		{#if application.description}
			<p class="description">{application.description}</p>
		{/if}
	</div>

	<Tabs {tabs} bind:value={() => tab, show} label="Application sections">
		{#snippet panel(value)}
			<div class="panel">
				{#if value === 'overview'}
					<ApplicationOverview {application} onTab={show} />
				{:else if value === 'connect'}
					{#if application.profile === 'machine'}
						<MachineSetup {application} access={access.data} {adminApiUrl} />
					{:else}
						<ClientSetup {application} access={access.data} {adminApiUrl} />
					{/if}
				{:else if value === 'apis'}
					<ApplicationApis applicationId={application.id} {editable} />
					<section class="preview" aria-labelledby="preview-title">
						<h3 id="preview-title">Preview a token</h3>
						<TokenPreviewPanel {application} admin={data.admin} />
					</section>
				{:else if value === 'credentials'}
					<ApplicationCredentials {application} {editable} />
				{:else if value === 'settings'}
					<ApplicationSettings {application} {editable} />
				{:else if value === 'activity'}
					<ApplicationActivity {application} />
				{/if}
			</div>
		{/snippet}
	</Tabs>
</div>

<style>
	.page {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.heading {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}

	.heading :global(.meta i) {
		margin-right: var(--nudge-2);
		vertical-align: -1px;
	}

	.identifier {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		min-width: 0;
	}

	.identifier code {
		overflow-wrap: anywhere;
		color: var(--color-text-hint);
		font-family: var(--font-family-mono);
		font-size: var(--font-size-md);
	}

	.description {
		margin: var(--space-1) 0 0;
		max-width: 75ch;
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
	}

	.panel {
		padding-bottom: var(--space-6);
	}

	.preview {
		margin-top: var(--space-6);
	}

	.preview h3 {
		margin: 0 0 var(--space-1);
		font-size: var(--font-size-md);
	}
</style>
