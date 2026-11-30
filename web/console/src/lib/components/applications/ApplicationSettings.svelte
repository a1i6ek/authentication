<script lang="ts">
	import { enhance } from '$app/forms';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { untrack } from 'svelte';
	import { createMutation, useQueryClient } from '@tanstack/svelte-query';
	import { applicationsApi, type Application, type ApplicationWithSecret } from '#lib/api/index.js';
	import { submit } from '#lib/forms.js';
	import {
		Button,
		ConfirmDialog,
		DangerZone,
		Disclosure,
		notify
	} from '#lib/components/ui/index.js';
	import { keys } from '#lib/query/index.js';
	import { typedConfirmation } from '#lib/utils/format.js';
	import { ADMIN_CLI } from './applications';
	import { ApplicationForm } from './form.svelte';
	import GeneralSection from './settings/GeneralSection.svelte';
	import GrantsSection from './settings/GrantsSection.svelte';
	import LifetimesSection from './settings/LifetimesSection.svelte';
	import RedirectsSection from './settings/RedirectsSection.svelte';
	import RolesSection from './settings/RolesSection.svelte';
	import SignInSection from './settings/SignInSection.svelte';

	type Props = { application: Application; editable: boolean };

	let { application, editable }: Props = $props();

	const queryClient = useQueryClient();
	const form = new ApplicationForm();

	let saving = $state(false);
	let confirmingDelete = $state(false);
	let deleting = $state(false);

	// Filled once per application: a refetch in the background leaves what is being typed alone.
	const id = $derived(application.id);
	$effect(() => {
		void id;
		untrack(() => form.fill(application));
	});

	const save = submit<ApplicationWithSecret>({
		input: () => [application.id, form.toInput()],
		when: () => editable && form.ready && !saving,
		pending: (busy) => (saving = busy),
		done: async (result) => {
			queryClient.setQueryData(keys.applications.one(application.id), result.application);
			form.fill(result.application);
			notify.success('Settings saved');
			await queryClient.invalidateQueries({ queryKey: keys.applications.all });
		},
		failed: (err) => notify.error(err, 'Could not save these settings')
	});

	const remove = createMutation(() => ({
		mutationFn: () => applicationsApi.remove(application.id),
		onSuccess: async () => {
			notify.success(`${application.name} deleted`);
			await goto(resolve('/(panel)/applications'));
			await Promise.all([
				queryClient.invalidateQueries({ queryKey: keys.applications.all }),
				queryClient.invalidateQueries({ queryKey: keys.roles.all })
			]);
		},
		onError: (err: unknown) => {
			notify.error(err, 'Could not delete this application');
			deleting = false;
			confirmingDelete = false;
		}
	}));
</script>

<form method="POST" action="/actions/applications?/update" use:enhance={save}>
	<!-- The fieldset is made again per application: Chrome does not lay a fieldset's container-query
	     sections out again when siblings between them are removed. -->
	{#key application.id}
		<fieldset disabled={!editable}>
			<GeneralSection {form} />

			{#if !form.machine}
				<RedirectsSection {form} />
			{/if}

			<Disclosure
				title="Advanced"
				description={form.machine
					? 'How long its tokens last. The default suits almost every service.'
					: 'Grants, scopes, token lifetimes, the sign-in flow and roles. The defaults suit almost every app.'}
			>
				{#if !form.machine}
					<GrantsSection {form} />
				{/if}
				<LifetimesSection {form} />

				{#if !form.machine}
					<SignInSection {form} />
					<RolesSection {form} current={application} />
				{/if}
			</Disclosure>
		</fieldset>
	{/key}

	{#if editable}
		<div class="actions">
			<Button variant="subtle" onclick={() => form.fill(application)} disabled={saving}>
				Discard
			</Button>
			<Button type="submit" loading={saving} disabled={saving || !form.ready}>
				{saving ? 'Saving…' : 'Save changes'}
			</Button>
		</div>

		{#if application.client_id !== ADMIN_CLI}
			<DangerZone
				title="Delete this application"
				description="Its roles, and everyone's hold on them, go too. Tokens it already has keep working until they expire. This cannot be undone."
				label="Delete"
				onclick={() => (confirmingDelete = true)}
			/>
		{/if}
	{/if}
</form>

<ConfirmDialog
	bind:open={confirmingDelete}
	title={`Delete ${application.name}?`}
	description="Its roles, and everyone's hold on them, go too. This cannot be undone."
	confirmText={typedConfirmation([application.name], 'application')}
	confirmLabel="Delete"
	busy={deleting}
	onConfirm={() => {
		if (deleting) return;
		deleting = true;
		remove.mutate();
	}}
/>

<style>
	form {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	fieldset {
		min-width: 0;
		margin: 0;
		padding: 0;
		border: none;
	}

	.actions {
		display: flex;
		justify-content: flex-end;
		gap: var(--space-2);
	}
</style>
