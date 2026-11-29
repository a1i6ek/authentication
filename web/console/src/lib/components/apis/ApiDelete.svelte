<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createMutation, useQueryClient } from '@tanstack/svelte-query';
	import { apisApi, type API } from '#lib/api/index.js';
	import { ConfirmDialog, DangerZone, notify } from '#lib/components/ui/index.js';
	import { keys } from '#lib/query/index.js';

	/** Deleting an API, last on its Advanced tab. A built-in API has none. */
	let { api }: { api: API } = $props();

	const queryClient = useQueryClient();

	let confirmingDelete = $state(false);
	let deleting = $state(false);

	const remove = createMutation(() => ({
		mutationFn: () => apisApi.remove(api.id),
		onSuccess: async () => {
			notify.success(`${api.name} deleted`);
			await goto(resolve('/(panel)/apis'));
			await Promise.all([
				queryClient.invalidateQueries({ queryKey: keys.apis.all }),
				queryClient.invalidateQueries({ queryKey: keys.roles.all }),
				queryClient.invalidateQueries({ queryKey: keys.applications.all })
			]);
		},
		onError: (err: unknown) => {
			notify.error(err, 'Could not delete this API');
			deleting = false;
			confirmingDelete = false;
		}
	}));
</script>

{#if !api.system}
	<DangerZone
		title="Delete this API"
		description={`${
			api.application_count > 0
				? `${api.application_count} ${api.application_count === 1 ? 'application loses' : 'applications lose'} access, and roles lose its scopes.`
				: 'Its scopes are removed from every role.'
		} This cannot be undone.`}
		label="Delete"
		onclick={() => (confirmingDelete = true)}
	/>
{/if}

<ConfirmDialog
	bind:open={confirmingDelete}
	title={`Delete ${api.name}?`}
	description={api.application_count > 0
		? `${api.application_count} ${api.application_count === 1 ? 'application loses' : 'applications lose'} access, and roles lose its scopes. This cannot be undone.`
		: 'Its scopes are removed from every role. This cannot be undone.'}
	confirmText={api.name}
	confirmLabel="Delete API"
	busy={deleting}
	onConfirm={() => {
		deleting = true;
		remove.mutate();
	}}
/>
