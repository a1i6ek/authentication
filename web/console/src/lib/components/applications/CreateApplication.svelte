<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { useQueryClient } from '@tanstack/svelte-query';
	import type { Application, ApplicationProfile, ApplicationWithSecret } from '#lib/api/index.js';
	import { submit } from '#lib/forms.js';
	import { Alert, Button, FullscreenDialog, Input, notify } from '#lib/components/ui/index.js';
	import { keys as queryKeys } from '#lib/query/index.js';
	import { profiles, redirectField, starter } from './applications';
	import CreatedApplication from './CreatedApplication.svelte';
	import ProfilePicker from './ProfilePicker.svelte';

	let { open = $bindable(false) }: { open: boolean } = $props();

	const queryClient = useQueryClient();

	/** What kind it is, then its name and where it sends people back, then what to copy. */
	let step = $state<'profile' | 'basics' | 'done'>('profile');
	let profile = $state<ApplicationProfile>('web');
	let name = $state('');
	let redirect = $state('');
	let saving = $state(false);
	let problem = $state('');

	let created = $state<Application | null>(null);
	let secret = $state('');

	const field = $derived(redirectField[profile]);
	const ready = $derived(name.trim() !== '' && (!field || redirect.trim() !== ''));

	$effect(() => {
		if (open) return;
		step = 'profile';
		profile = 'web';
		name = '';
		redirect = '';
		problem = '';
		created = null;
		secret = '';
	});

	function next() {
		redirect = redirectField[profile]?.initial ?? '';
		problem = '';
		step = 'basics';
	}

	const create = submit<ApplicationWithSecret>({
		input: () => [starter(profile, name, redirect)],
		when: () => ready && !saving,
		pending: (busy) => (saving = busy),
		done: async (result) => {
			problem = '';
			created = result.application;
			secret = result.client_secret ?? '';
			step = 'done';
			notify.success('Application created');
			await queryClient.invalidateQueries({ queryKey: queryKeys.applications.all });
		},
		failed: (err) => {
			problem = err.message;
		}
	});

	function openConnect() {
		if (!created) return;
		const id = created.id;
		open = false;
		// The new application's own page, opened on its Connect tab.
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		void goto(`${resolve('/(panel)/applications/[id]', { id })}?tab=connect`);
	}
</script>

{#snippet actions()}
	{#if step === 'profile'}
		<Button variant="subtle" onclick={() => (open = false)}>Cancel</Button>
		<Button onclick={next}>
			Continue
			<i class="ri-arrow-right-line" aria-hidden="true"></i>
		</Button>
	{:else if step === 'basics'}
		<Button variant="subtle" onclick={() => (step = 'profile')} disabled={saving}>
			<i class="ri-arrow-left-line" aria-hidden="true"></i>
			Back
		</Button>
		<Button type="submit" loading={saving} disabled={saving || !ready}>
			{saving ? 'Creating…' : 'Create application'}
		</Button>
	{:else}
		<Button variant="subtle" onclick={() => (open = false)}>Done</Button>
		<Button onclick={openConnect}>
			Open the setup guide
			<i class="ri-arrow-right-line" aria-hidden="true"></i>
		</Button>
	{/if}
{/snippet}

<FullscreenDialog
	bind:open
	{actions}
	title={created ? created.name : 'New application'}
	meta={created?.client_id}
	action="/actions/applications?/create"
	onsubmit={create}
>
	{#if step === 'profile'}
		<ProfilePicker value={profile} onchange={(chosen) => (profile = chosen)} />
	{:else if step === 'basics'}
		<div class="basics">
			<div class="kind">
				<i class={profiles[profile].icon} aria-hidden="true"></i>
				<span>{profiles[profile].label}</span>
			</div>

			<Input
				label="Name"
				bind:value={name}
				placeholder="My app"
				hint={profile === 'machine'
					? 'How it is named in this panel and its activity.'
					: 'Shown to people on the sign-in pages.'}
				required
				autofocus
			/>

			{#if field}
				<Input
					label={field.label}
					bind:value={redirect}
					placeholder={field.placeholder}
					hint={field.hint}
					required
				/>
			{:else}
				<p class="note">
					It gets a client ID and a client secret, shown once on the next screen. For stricter
					services, switch it to a registered key under Credentials.
				</p>
			{/if}

			<p class="note">
				Everything else is set for its kind: you can change it later under Settings.
			</p>

			{#if problem}
				<Alert>{problem}</Alert>
			{/if}
		</div>
	{:else if created}
		<CreatedApplication application={created} {secret} />
	{/if}
</FullscreenDialog>

<style>
	.basics {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		max-width: 36rem;
	}

	.kind {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		font-weight: 700;
	}

	.note {
		margin: 0;
		color: var(--color-text-hint);
		font-size: var(--text-sm);
	}
</style>
