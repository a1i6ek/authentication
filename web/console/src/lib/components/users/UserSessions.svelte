<script lang="ts">
	import { createInfiniteQuery, createMutation, useQueryClient } from '@tanstack/svelte-query';
	import { sessionsApi, type UserRecord, type UserSessionRecord } from '#lib/api/index.js';
	import {
		Alert,
		Button,
		ConfirmDialog,
		IconButton,
		ShowMore,
		Skeleton,
		notify
	} from '#lib/components/ui/index.js';
	import SessionTable from '#lib/components/sessions/SessionTable.svelte';
	import { keys, sessionsOptions } from '#lib/query/index.js';
	import { countOf } from '#lib/utils/format.js';

	type Props = {
		user: UserRecord;
		/** Whether the administrator may end sessions (users.write). */
		editable: boolean;
	};

	let { user, editable }: Props = $props();

	const queryClient = useQueryClient();

	const sessions = createInfiniteQuery(() => sessionsOptions({ search: '', user: user.id }));
	const rows = $derived(sessions.data?.pages.flatMap((page) => page.sessions) ?? []);

	let asking = $state(false);

	const refresh = () => queryClient.invalidateQueries({ queryKey: keys.sessions.all });

	const end = createMutation(() => ({
		mutationFn: (session: UserSessionRecord) => sessionsApi.end(session.id),
		onSuccess: () => {
			notify.success('Session ended');
			return refresh();
		},
		onError: (err: unknown) => notify.error(err, 'Could not end this session')
	}));

	const signOut = createMutation(() => ({
		mutationFn: () => sessionsApi.signOutUser(user.id),
		onSuccess: (result) => {
			asking = false;
			notify.success(
				`${user.email} is signed out everywhere`,
				`${countOf(result.sessions, 'session')} ended, ${countOf(result.tokens, 'application token')} revoked.`
			);
			return refresh();
		},
		onError: (err: unknown) => {
			asking = false;
			notify.error(err, 'Could not sign this user out');
		}
	}));
</script>

<div class="sessions">
	<div class="head">
		<p class="summary">
			Where this user is signed in right now. Signing out everywhere also revokes the tokens their
			applications hold.
		</p>

		<div class="tools">
			<IconButton
				icon="ri-refresh-line"
				label="Refresh sessions"
				onclick={refresh}
				loading={sessions.isRefetching}
			/>
			{#if editable}
				<Button
					variant="subtle"
					colorPalette="danger"
					icon="ri-logout-box-r-line"
					disabled={rows.length === 0}
					onclick={() => (asking = true)}
				>
					Sign out everywhere
				</Button>
			{/if}
		</div>
	</div>

	{#if sessions.isPending}
		<Skeleton lines={3} />
	{:else if sessions.isError}
		<Alert tone="danger">Could not load this user's sessions.</Alert>
	{:else}
		<SessionTable
			sessions={rows}
			onEnd={editable ? (session) => end.mutate(session) : undefined}
			ending={end.isPending ? end.variables?.id : undefined}
			empty="Not signed in anywhere."
			emptyHint="Sessions appear here when this user signs in."
		/>

		{#if sessions.hasNextPage}
			<ShowMore
				shown={rows.length}
				loading={sessions.isFetchingNextPage}
				onclick={() => sessions.fetchNextPage()}
			/>
		{/if}
	{/if}
</div>

<ConfirmDialog
	bind:open={asking}
	title={`Sign ${user.email} out everywhere?`}
	description="Every browser they are signed in on is signed out, and every token their applications hold is revoked. They can sign in again."
	tone="warning"
	confirmLabel="Sign out everywhere"
	busy={signOut.isPending}
	onConfirm={() => signOut.mutate()}
/>

<style>
	.sessions {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	.head {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
	}

	.summary {
		flex: 1 1 20rem;
		margin: 0;
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
	}

	.tools {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}
</style>
