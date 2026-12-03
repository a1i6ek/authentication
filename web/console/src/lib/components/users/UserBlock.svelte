<script lang="ts">
	import { useQueryClient } from '@tanstack/svelte-query';
	import { usersApi, type UserRecord } from '#lib/api/index.js';
	import {
		Button,
		ConfirmDialog,
		FormSection,
		List,
		ListItem,
		Thumb,
		notify
	} from '#lib/components/ui/index.js';
	import { keys } from '#lib/query/index.js';

	type Props = {
		user: UserRecord;
		editable: boolean;
		/** Called once it is done, so the dialog can show it. */
		onchanged: (blocked: boolean) => void;
	};

	let { user, editable, onchanged }: Props = $props();

	const queryClient = useQueryClient();

	let confirming = $state(false);
	let busy = $state(false);

	const blocked = $derived(user.is_blocked);

	async function change() {
		const next = !blocked;
		busy = true;

		try {
			await (next ? usersApi.block(user.id) : usersApi.unblock(user.id));
			notify.success(next ? 'User blocked' : 'User unblocked');
			confirming = false;
			onchanged(next);
			await Promise.all([
				queryClient.invalidateQueries({ queryKey: keys.users.all }),
				queryClient.invalidateQueries({ queryKey: keys.sessions.all })
			]);
		} catch (err) {
			notify.error(err, next ? 'Could not block this user' : 'Could not unblock this user');
		} finally {
			busy = false;
		}
	}
</script>

<FormSection
	title="Block"
	description="Takes effect at once, without saving. Saving the user never changes it."
>
	<List bordered label="Block">
		<ListItem
			title={blocked ? 'Blocked' : 'Not blocked'}
			description={blocked
				? 'The account is frozen: they cannot sign in, use an application or change anything.'
				: 'Blocking freezes the account and signs them out everywhere.'}
		>
			{#snippet lead()}
				<Thumb icon={blocked ? 'ri-user-forbid-line' : 'ri-user-follow-line'} />
			{/snippet}

			{#snippet end()}
				{#if editable}
					<Button
						variant="subtle"
						colorPalette={blocked ? 'neutral' : 'danger'}
						onclick={() => (confirming = true)}
					>
						{blocked ? 'Unblock' : 'Block'}
					</Button>
				{/if}
			{/snippet}
		</ListItem>
	</List>
</FormSection>

<ConfirmDialog
	bind:open={confirming}
	title={blocked ? 'Unblock this user?' : 'Block this user?'}
	description={blocked
		? `${user.email} will no longer be blocked. They stay signed out, and any links or codes sent before will not work.`
		: `${user.email} will be signed out everywhere and told their account is blocked when they sign in. An API that checks access tokens only by itself accepts theirs until they expire.`}
	icon={blocked ? 'ri-user-follow-line' : 'ri-user-forbid-line'}
	tone={blocked ? 'info' : 'danger'}
	confirmLabel={blocked ? 'Unblock' : 'Block'}
	{busy}
	onConfirm={change}
/>
