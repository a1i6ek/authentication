import { describe, expect, it } from 'vitest';
import type { AdminPermission, AdminRole } from '#lib/api/index.js';
import { matchingPermissions, rolesGranting } from './permissions';

const catalog: AdminPermission[] = [
	{
		name: 'users.read',
		group: 'Users',
		description: 'See users and their fields',
		scopable: false
	},
	{
		name: 'users.write',
		group: 'Users',
		description: 'Create, edit and delete users',
		scopable: false
	},
	{ name: 'apis.read', group: 'APIs', description: 'See APIs and their scopes', scopable: false }
];

const role = (
	name: string,
	permissions: AdminRole['permissions'],
	is_builtin = false
): AdminRole => ({
	id: name,
	name,
	description: '',
	permissions,
	is_builtin,
	admin_count: 0,
	created_at: '',
	updated_at: ''
});

const everything = role('super_admin', [], true);
const support = role('support', ['users.read']);
const developer = role('developer', ['apis.read']);

describe('rolesGranting', () => {
	it('names the roles that list the permission, and the built-in role', () => {
		expect(rolesGranting('users.read', [everything, support, developer])).toEqual([
			everything,
			support
		]);
	});

	it('names only the built-in role for a permission nobody lists', () => {
		expect(rolesGranting('users.write', [everything, support, developer])).toEqual([everything]);
	});
});

describe('matchingPermissions', () => {
	const names = (found: AdminPermission[]) => found.map((permission) => permission.name);

	it('keeps everything with no search and no role', () => {
		expect(names(matchingPermissions(catalog, '  '))).toEqual([
			'users.read',
			'users.write',
			'apis.read'
		]);
	});

	it('matches every word in the name, group or description, in any case', () => {
		expect(names(matchingPermissions(catalog, 'USERS delete'))).toEqual(['users.write']);
		expect(names(matchingPermissions(catalog, 'apis'))).toEqual(['apis.read']);
	});

	it('keeps only what the role grants, and everything for the built-in role', () => {
		expect(names(matchingPermissions(catalog, '', support))).toEqual(['users.read']);
		expect(names(matchingPermissions(catalog, '', everything))).toHaveLength(3);
		expect(names(matchingPermissions(catalog, 'apis', support))).toEqual([]);
	});
});
