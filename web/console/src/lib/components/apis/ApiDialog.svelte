<script lang="ts">
	import { untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { useQueryClient } from '@tanstack/svelte-query';
	import { apisApi, type SigningAlgorithm } from '#lib/api/index.js';
	import {
		Button,
		Disclosure,
		FullscreenDialog,
		FormSection,
		Input,
		Select,
		SwitchField,
		Textarea,
		notify
	} from '#lib/components/ui/index.js';
	import { keys } from '#lib/query/index.js';
	import { submit } from '#lib/forms.js';
	import ScopeEditor from './ScopeEditor.svelte';
	import { algorithms, roleBasedAccess, scopeInput, scopeProblem, type ScopeRow } from './scopes';

	type Props = {
		open: boolean;
	};

	let { open = $bindable(false) }: Props = $props();

	const queryClient = useQueryClient();

	let name = $state('');
	let identifier = $state('');
	let description = $state('');
	let enforceRoles = $state(true);
	let rows = $state<ScopeRow[]>([]);

	let algorithm = $state<SigningAlgorithm>('RS256');
	let lifetimeMinutes = $state('');
	let offlineAccess = $state(false);

	let saving = $state(false);

	const ready = $derived(
		name.trim() !== '' &&
			identifier.trim() !== '' &&
			rows.every((row) => scopeProblem(rows, row) === undefined)
	);

	$effect(() => {
		if (!open) return;

		untrack(() => {
			name = '';
			identifier = '';
			description = '';
			enforceRoles = true;
			rows = [];
			algorithm = 'RS256';
			lifetimeMinutes = '';
			offlineAccess = false;
		});
	});

	const create = submit<Awaited<ReturnType<typeof apisApi.create>>>({
		input: () => [
			{
				name: name.trim(),
				identifier: identifier.trim(),
				description: description.trim(),
				enforce_roles: enforceRoles,
				signing_algorithm: algorithm,
				token_lifetime: lifetimeMinutes.trim() === '' ? 0 : Number(lifetimeMinutes) * 60,
				allow_offline_access: offlineAccess,
				scopes: scopeInput(rows)
			}
		],
		when: () => !!ready,
		pending: (busy) => (saving = busy),
		done: async (result) => {
			notify.success(`${result.api.name} created`);
			await queryClient.invalidateQueries({ queryKey: keys.apis.all });
			open = false;
			await goto(resolve('/(panel)/apis/[id]', { id: result.api.id }));
		},
		failed: (err) => notify.error(err, 'Could not create this API')
	});
</script>

<FullscreenDialog bind:open title="New API" action="/actions/apis?/create" onsubmit={create}>
	<FormSection
		title="API"
		description="Something of yours that accepts access tokens: an orders service, a reporting backend. Applications never need one to sign people in."
	>
		<Input label="Name" bind:value={name} placeholder="Orders API" required />

		<Input
			label="Identifier"
			icon="ri-links-line"
			bind:value={identifier}
			placeholder="https://api.example.com"
			hint="A name for it as a URL or URN, which does not have to resolve. Applications ask for tokens for it by this name, and the API checks its tokens carry it. It cannot change later."
			autocapitalize="none"
			spellcheck={false}
			required
		/>
	</FormSection>

	<FormSection
		title="Scopes"
		description="Optional: what an application may be allowed to do on it, such as orders:read. Add them now or later."
	>
		<ScopeEditor bind:rows editable />
	</FormSection>

	<Disclosure
		title="Advanced"
		description="Role checks, how its tokens are signed and how long they last. The defaults suit most APIs."
	>
		<FormSection title="Access" description="Who may get its scopes.">
			<Textarea
				label="Description"
				bind:value={description}
				rows={2}
				placeholder="What the API does, for other administrators"
			/>

			<SwitchField
				label={roleBasedAccess.label}
				description={roleBasedAccess.description}
				bind:checked={enforceRoles}
			/>
		</FormSection>

		<FormSection
			title="Tokens"
			description="How its access tokens are signed and how long they last."
		>
			<Select
				label="Token signing algorithm"
				bind:value={algorithm}
				options={algorithms}
				hint="The API checks tokens with the public keys at this server's JWKS URI."
			/>

			<Input
				label="Access token lifetime"
				bind:value={lifetimeMinutes}
				type="number"
				min="1"
				max="60"
				suffix="minutes"
				placeholder="Application's"
				hint="Leave empty to use each application's access token lifetime."
			/>

			<SwitchField
				label="Allow refresh tokens"
				description="Let applications get a refresh token alongside an access token for this API."
				bind:checked={offlineAccess}
			/>
		</FormSection>
	</Disclosure>

	{#snippet actions()}
		<Button variant="subtle" onclick={() => (open = false)} disabled={saving}>Cancel</Button>
		<Button type="submit" loading={saving} disabled={saving || !ready}>
			{saving ? 'Creating…' : 'Create API'}
		</Button>
	{/snippet}
</FullscreenDialog>
