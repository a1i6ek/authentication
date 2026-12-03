<script module lang="ts">
	import type { APILogEntry } from '#lib/api/index.js';
	import { countOf } from '#lib/utils/format.js';

	/** What an entry changed, in a few words, from what was recorded with it. */
	export function detailOf(entry: APILogEntry): string {
		const meta = entry.metadata ?? {};
		switch (entry.action) {
			case 'application.api_authorized':
				return typeof meta.api === 'string' ? `May call ${meta.api}, or its scopes changed` : '';
			case 'application.api_revoked':
				return typeof meta.api === 'string' ? `May no longer call ${meta.api}` : '';
			case 'application.secret_rotated': {
				const seconds = Number(meta.overlap_seconds ?? 0);
				if (seconds <= 0) return 'The old secret stopped at once';
				const hours = Math.round(seconds / 3600);
				return `The old secret kept working for ${hours >= 24 ? countOf(Math.round(hours / 24), 'day') : countOf(hours, 'hour')}`;
			}
			case 'application.auth_method_changed':
				return typeof meta.from === 'string' && typeof meta.to === 'string'
					? `From ${meta.from} to ${meta.to}`
					: '';
			case 'application.keys_replaced':
				return meta.jwks_uri
					? 'Keys now fetched from its own address'
					: `${countOf(Number(meta.keys ?? 0), 'key')} registered`;
		}
		return '';
	}
</script>

<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import type { Application } from '#lib/api/index.js';
	import { Alert, Badge, IconButton, Note } from '#lib/components/ui/index.js';
	import { actionLabel } from '#lib/components/activity/actions.js';
	import { applicationLogsOptions } from '#lib/query/index.js';
	import { formatDateTime } from '#lib/utils/format.js';
	import LogoutDeliveries from './LogoutDeliveries.svelte';

	let { application }: { application: Application } = $props();

	const logs = createQuery(() => applicationLogsOptions(application.id));
</script>

<div class="head">
	<p class="lead">
		Changes to this application, its credentials and the APIs it may call, newest first. Each token
		request is not recorded one by one: the Overview says when it last got a token, and sign-ins are
		in the Activity page.
	</p>
	<IconButton
		icon="ri-refresh-line"
		label="Refresh the log"
		loading={logs.isFetching}
		onclick={() => logs.refetch()}
	/>
</div>

{#if logs.isPending}
	<Note>Loading the log…</Note>
{:else if logs.isError}
	<Alert>Could not load the log.</Alert>
{:else if logs.data.length === 0}
	<p class="none">Nothing has been changed since it was made.</p>
{:else}
	<div class="scroll">
		<table>
			<thead>
				<tr>
					<th>Event</th>
					<th>Details</th>
					<th>By</th>
					<th class="end">When</th>
				</tr>
			</thead>
			<tbody>
				{#each logs.data as entry (entry.id)}
					{@const known = actionLabel(entry.action)}
					<tr>
						<td>
							<Badge tone={known.tone}>
								<i class={known.icon} aria-hidden="true"></i>
								{known.label}
							</Badge>
						</td>
						<td class="details">{detailOf(entry) || '—'}</td>
						<td>{entry.actor || 'System'}</td>
						<td class="end nowrap">{formatDateTime(entry.created_at)}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
{/if}

{#if application.profile !== 'machine'}
	<section class="logouts" aria-labelledby="logouts-title">
		<h3 id="logouts-title">Logout notices</h3>
		<LogoutDeliveries {application} />
	</section>
{/if}

<style>
	.head {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-3);
		margin-bottom: var(--space-3);
	}

	.lead {
		margin: 0;
		max-width: 75ch;
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
		line-height: 1.5;
	}

	.none {
		margin: 0;
		padding: var(--space-4);
		border: 1px dashed var(--color-border);
		border-radius: var(--radius-box);
		color: var(--color-text-hint);
		font-size: var(--font-size-md);
		text-align: center;
	}

	.scroll {
		overflow-x: auto;
		border: 1px solid var(--color-border);
		border-radius: var(--radius-box);
	}

	table {
		width: 100%;
		min-width: 36rem;
		border-collapse: collapse;
		font-size: var(--font-size-md);
	}

	th {
		padding: var(--nudge-8) var(--space-3);
		border-bottom: 1px solid var(--color-border);
		background: var(--color-secondary-alt);
		color: var(--color-text-hint);
		font-size: var(--font-size-sm);
		font-weight: var(--font-weight-semibold);
		text-align: left;
	}

	td {
		padding: var(--space-2) var(--space-3);
		vertical-align: middle;
	}

	tr + tr td {
		border-top: 1px solid var(--color-border);
	}

	.details {
		color: var(--color-text-hint);
	}

	.end {
		text-align: right;
	}

	.nowrap {
		white-space: nowrap;
	}

	.logouts {
		margin-top: var(--space-6);
	}

	.logouts h3 {
		margin: 0 0 var(--space-3);
		font-size: var(--font-size-md);
	}
</style>
