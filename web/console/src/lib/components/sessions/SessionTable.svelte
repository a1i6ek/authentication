<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { UserSessionRecord } from '#lib/api/index.js';
	import { Button, DataTable, type Column } from '#lib/components/ui/index.js';
	import { describeUserAgent, formatDateTime, formatRelative } from '#lib/utils/format.js';

	type Props = {
		emptyHint?: string;
		emptyAction?: Snippet;
		sessions: UserSessionRecord[];
		empty: string;
		onEnd?: (session: UserSessionRecord) => void;
		onSignOutUser?: (session: UserSessionRecord) => void;
		/** Without it there is no User column: the sessions are one user's. */
		onUser?: (session: UserSessionRecord) => void;
		ending?: string;
	};

	let { sessions, empty, onEnd, onSignOutUser, onUser, ending, emptyHint, emptyAction }: Props =
		$props();

	const actionsWidth = $derived(onSignOutUser ? '16rem' : '7rem');

	const columns: Column[] = $derived([
		...(onUser ? [{ key: 'user', label: 'User', min: '16rem', grow: true }] : []),
		{ key: 'device', label: 'Device', min: '12rem', grow: !onUser },
		{ key: 'ip', label: 'IP address', min: '8rem' },
		{ key: 'signed_in', label: 'Signed in', min: '9rem' },
		{ key: 'expires', label: 'Expires', min: '11rem' },
		...(onEnd
			? [
					{
						key: 'actions',
						label: 'Actions',
						hideLabel: true,
						min: actionsWidth,
						align: 'end' as const
					}
				]
			: [])
	]);
</script>

<DataTable {columns} rows={sessions} {empty} {emptyHint} {emptyAction}>
	{#snippet row(session)}
		{#if onUser}
			<td>
				<button
					type="button"
					class="user"
					title={`Only ${session.user.email}`}
					onclick={() => onUser(session)}
				>
					<span class="email">{session.user.email}</span>
					{#if session.user.name}<span class="name">{session.user.name}</span>{/if}
				</button>
			</td>
		{/if}

		<td>{describeUserAgent(session.user_agent)}</td>

		<td><span class="mono">{session.ip || 'unknown'}</span></td>

		<td>
			<time datetime={session.signed_in_at} title={formatDateTime(session.signed_in_at)}>
				{formatRelative(session.signed_in_at)}
			</time>
		</td>

		<td><span class="mono">{formatDateTime(session.expires_at)}</span></td>

		{#if onEnd}
			<td class="actions">
				<Button
					variant="subtle"
					title="Sign this session out"
					loading={ending === session.id}
					onclick={() => onEnd(session)}
				>
					Sign out
				</Button>
				{#if onSignOutUser}
					<Button
						variant="subtle"
						colorPalette="danger"
						title={`End every session ${session.user.email} has and revoke their applications' tokens`}
						onclick={() => onSignOutUser(session)}
					>
						<i class="ri-logout-box-r-line" aria-hidden="true"></i>
						Sign out everywhere
					</Button>
				{/if}
			</td>
		{/if}
	{/snippet}
</DataTable>

<style>
	.user {
		display: inline-flex;
		flex-direction: column;
		align-items: flex-start;
		padding: 0;
		border: none;
		background: none;
		color: var(--color-text);
		font: inherit;
		text-align: left;
		cursor: pointer;
	}

	.user:hover .email {
		text-decoration: underline;
	}

	.name {
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
	}

	.mono {
		font-family: var(--font-family-mono);
		font-size: var(--font-size-md);
	}

	.actions {
		text-align: right;
		white-space: nowrap;
	}

	.actions :global(button + button) {
		margin-left: var(--space-1);
	}
</style>
