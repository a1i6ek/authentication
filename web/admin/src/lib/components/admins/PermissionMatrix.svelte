<script lang="ts">
	import { resolve } from '$app/paths';
	import type { AdminPermission, AdminRole } from '#lib/api/index.js';
	import { Badge, Code } from '#lib/components/ui/index.js';
	import { byGroup, rolesGranting } from './permissions';

	type Props = {
		permissions: AdminPermission[];
		roles: AdminRole[];
		/** All of the catalog, for each role's count: the rows may be filtered. */
		total: number;
	};

	let { permissions, roles, total }: Props = $props();

	const groups = $derived(byGroup(permissions));

	/** The administrators page, filtered to the role. */
	function holders(role: AdminRole): string {
		return `${resolve('/(panel)/admins')}?role=${role.id}`;
	}

	function grantedCount(role: AdminRole): number {
		return role.is_builtin ? total : role.permissions.length;
	}
</script>

<div class="scroll">
	<table>
		<thead>
			<tr>
				<th scope="col" class="permission">Permission</th>
				{#each roles as role (role.id)}
					<th scope="col" class="role">
						<span class="role-name" title={role.description || role.name}>{role.name}</span>
						<span class="role-meta">
							{grantedCount(role)} of {total}
							·
							<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
							<a href={holders(role)}>
								{role.admin_count}
								{role.admin_count === 1 ? 'admin' : 'admins'}
							</a>
						</span>
					</th>
				{/each}
				<th scope="col" class="count">Roles</th>
			</tr>
		</thead>

		{#each groups as [group, entries] (group)}
			<tbody>
				<tr class="group">
					<th scope="rowgroup" colspan={roles.length + 2}>
						{group}
						<span class="group-count">{entries.length}</span>
					</th>
				</tr>

				{#each entries as permission (permission.name)}
					{@const granting = rolesGranting(permission.name, roles)}
					<tr>
						<th scope="row" class="permission">
							<span class="name">
								<Code>{permission.name}</Code>
								{#if permission.scopable}
									<Badge tone="info" size="sm">per application</Badge>
								{/if}
							</span>
							<span class="description">{permission.description}</span>
						</th>

						{#each roles as role (role.id)}
							{@const granted = granting.includes(role)}
							<td class="cell" class:granted>
								{#if granted}
									<i class="ri-check-line" aria-hidden="true"></i>
									<span class="sr-only">{role.name} grants {permission.name}</span>
								{:else}
									<span class="none" aria-hidden="true">–</span>
									<span class="sr-only">{role.name} does not grant {permission.name}</span>
								{/if}
							</td>
						{/each}

						<td class="count">{granting.length}</td>
					</tr>
				{/each}
			</tbody>
		{/each}
	</table>
</div>

<style>
	.scroll {
		overflow: auto;
		border: 1px solid var(--color-border);
		border-radius: var(--radius-surface);
		background: var(--color-surface);
	}

	table {
		width: 100%;
		border-collapse: separate;
		border-spacing: 0;
		font-size: var(--font-size-sm);
	}

	th,
	td {
		padding: var(--space-2) var(--space-3);
		border-bottom: 1px solid var(--color-border);
		text-align: left;
		vertical-align: top;
	}

	thead th {
		position: sticky;
		top: 0;
		z-index: 1;
		background: var(--color-surface-alt);
		font-weight: var(--font-weight-semibold);
		white-space: nowrap;
	}

	/* The permission stays in view while the roles scroll past. */
	.permission {
		position: sticky;
		left: 0;
		min-width: 22rem;
		max-width: 30rem;
		background: var(--color-surface);
		font-weight: var(--font-weight-regular);
	}

	thead .permission {
		z-index: 2;
		background: var(--color-surface-alt);
	}

	.role,
	.cell,
	.count {
		min-width: 7rem;
		text-align: center;
	}

	.role-name,
	.role-meta {
		display: block;
	}

	.role-meta {
		color: var(--color-text-hint);
		font-weight: var(--font-weight-regular);
	}

	.name {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}

	.description {
		display: block;
		margin-top: var(--space-1);
		color: var(--color-text-hint);
	}

	.group th {
		position: sticky;
		left: 0;
		background: var(--color-body);
		font-weight: var(--font-weight-semibold);
	}

	.group-count {
		margin-left: var(--space-2);
		color: var(--color-text-hint);
		font-weight: var(--font-weight-regular);
	}

	.cell {
		vertical-align: middle;
		color: var(--color-text-hint);
	}

	.cell.granted {
		color: var(--color-success);
		font-size: var(--font-size-md);
	}

	.count {
		vertical-align: middle;
		font-variant-numeric: tabular-nums;
	}
</style>
