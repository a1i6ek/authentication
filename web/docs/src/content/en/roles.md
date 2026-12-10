---
title: Roles and permissions
description: Give users roles, read them from tokens, let roles decide which API scopes a user gets, and control what administrators may do.
section: auth
order: 4
icon: ri-shield-user-line
---

There are two kinds of role, for two kinds of account:

|            | User roles                                                        | Administrator roles                                         |
| ---------- | ----------------------------------------------------------------- | ----------------------------------------------------------- |
| Held by    | People (users)                                                    | Administrators of the admin panel                           |
| Say        | What a person is in your applications (`editor`, `billing-admin`) | What an administrator may do in the panel and the admin API |
| Read by    | Your applications and APIs, from tokens                           | The server, on every admin API call                         |
| Managed at | `/api/v1/admin/user-roles`                                        | `/api/v1/admin/admin-roles` (super admins only)             |

## User roles

A user role has a **name** — lower-case letters, digits, `_` and `-`, starting with a letter, at most 64 — and a **scope**:

- **Global** (`application_id: null`): one meaning everywhere, such as `staff`. Tokens carry it as `global_roles`.
- **An application's** (`application_id: "<id>"`): meaningful to that application, such as the shop's `editor`. Only that application's tokens carry it, as `roles`.

A role may also

- **include other roles** (`inherits`): holding `admin` that includes `editor` means holding both. Tokens carry every role reached;
- be **a default** (`is_default`): given to every user created without roles of their own;
- **grant API scopes** (`api_scopes`): where an API enforces roles, a user gets one of its scopes only through a role granting it.

### Creating a role

```bash
curl -s https://admin.example.com/api/v1/admin/user-roles \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{
    "application_id": "0b7e…",
    "name": "editor",
    "description": "Edits the catalogue",
    "is_default": false,
    "inherits": ["9a41…"],
    "api_scopes": ["c3f0…"]
  }'
```

```json
{
	"id": "5d2e…",
	"application_id": "0b7e…",
	"name": "editor",
	"description": "Edits the catalogue",
	"is_default": false,
	"inherits": [{ "id": "9a41…", "name": "viewer", "application_id": "0b7e…" }],
	"inherited_roles": [{ "id": "9a41…", "name": "viewer", "application_id": "0b7e…" }],
	"api_scopes": [{ "id": "c3f0…", "name": "catalogue:write", "api_id": "77aa…" }],
	"user_count": 0,
	"created_at": "2026-12-10T10:00:00Z",
	"updated_at": "2026-12-10T10:00:00Z"
}
```

`application_id` is read when the role is made only: a role keeps its scope. `PATCH /api/v1/admin/user-roles/:id` takes the same body; `inherits` replaces what the role includes, and `api_scopes` left out keeps what it grants. `DELETE /api/v1/admin/user-roles/:id` removes it from everyone.

`GET /api/v1/admin/user-roles` lists roles (`search`, `default`, `limit`, `offset`); an administrator sees only the roles of the applications they may see.

### Giving a user roles

```bash
# Give roles, global and application ones alike, by id
curl -s https://admin.example.com/api/v1/admin/users/$USER_ID/role-mappings \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{"roles": ["5d2e…", "e810…"]}'

# Take one away
curl -s -X DELETE https://admin.example.com/api/v1/admin/users/$USER_ID/role-mappings/5d2e… \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

### Reading a user's roles

Two views of the same thing:

- `GET /api/v1/admin/users/:id/roles` — what tokens would carry, per scope:

  ```json
  {
  	"global": { "roles": ["staff"], "effective_roles": ["staff"] },
  	"applications": [
  		{
  			"id": "0b7e…",
  			"client_id": "shop-3f9a1c",
  			"name": "Shop",
  			"roles": ["editor"],
  			"effective_roles": ["editor", "viewer"]
  		}
  	]
  }
  ```

- `GET /api/v1/admin/users/:id/role-mappings` — every role held, and how: `assigned` (given directly) and `via` (the roles it comes through).

`GET /api/v1/admin/users?role=<role id>` lists the users holding a role.

### Roles in tokens

A token carries roles when **both** are true:

1. the application **asserts roles** (`assert_roles: true` on the application), and
2. the sign-in asked for the **`roles`** scope.

Then the access token, the ID token and `/oauth2/userinfo` carry

```json
{
	"roles": ["editor", "viewer"],
	"global_roles": ["staff"]
}
```

— `roles` being this application's roles (with every role they include), and `global_roles` the global ones. Another application's roles never appear. A `machine` token has no user and so no roles.

```bash
# Ask for them
open "https://id.example.com/oauth2/authorize?response_type=code&client_id=shop-3f9a1c&scope=openid%20roles&…"
```

```ts
// Check them at your API, after verifying the token
const claims = await verify(token);
if (!claims.roles?.includes('editor')) throw new Response('Forbidden', { status: 403 });
```

> [!NOTE]
> Roles are read when the token is issued. A role given or taken away shows in the next token — after the next refresh, at most an access token's lifetime later.

### Roles that decide access

Two settings turn roles from information into a rule:

| Setting                   | On             | Effect                                                                                                                                         |
| ------------------------- | -------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| `require_role_assignment` | An application | A user holding **none** of the application's roles gets no token: the sign-in is refused                                                       |
| `enforce_roles`           | An API         | A user gets one of the API's scopes only if one of their roles grants it (`api_scopes`); the application being allowed the scope is not enough |

`POST /api/v1/admin/applications/:id/token-preview` with `{"user_id", "audience", "scope"}` shows what a token would carry and why each scope was or was not granted — the quickest way to check a set-up.

## Administrator roles

An administrator holds roles that grant **permissions**. A role can be held for the whole panel, or **for one application** — then it grants only the permissions that can be scoped, and only for that application.

### Administrator permissions

| Permission               | Lets an administrator                                                                           | Per application |
| ------------------------ | ----------------------------------------------------------------------------------------------- | --------------- |
| `activity.read`          | See the dashboard counts and the activity log                                                   |                 |
| `users.read`             | See users and their fields                                                                      |                 |
| `users.write`            | Create, edit, block and delete users; end their sessions                                        |                 |
| `user_fields.write`      | Add, change and remove user fields                                                              |                 |
| `organization.read`      | See the organisation                                                                            |                 |
| `organization.write`     | Change the organisation's name, domain, support address and logo                                |                 |
| `social.read`            | See the social providers                                                                        |                 |
| `social.write`           | Register social providers and change their keys                                                 |                 |
| `login_flows.read`       | See the login flows                                                                             |                 |
| `login_flows.write`      | Write login flows and choose the default                                                        |                 |
| `sso.read`               | See enterprise identity providers, their domains and role mappings                              |                 |
| `sso.write`              | Connect, change and remove identity providers                                                   |                 |
| `languages.read`         | See languages and their text                                                                    |                 |
| `languages.write`        | Add, translate and remove languages                                                             |                 |
| `apis.read`              | See APIs, their scopes, and which applications may use them                                     |                 |
| `apis.write`             | Register, change and remove APIs and their scopes                                               |                 |
| `applications.read`      | See applications and the roles they define                                                      | yes             |
| `applications.write`     | Change an application and rotate its secret; for every application, also create and delete them | yes             |
| `user_roles.write`       | Create, edit and delete roles: an application's, or global ones when held for the whole panel   | yes             |
| `role_assignments.write` | Give users roles and take them away, likewise                                                   | yes             |

`GET /api/v1/admin/admin-permissions` answers this catalogue, with each permission's group and whether it can be scoped.

### The super admin

The built-in `super_admin` role, held for the whole panel, grants everything above **and** what no permission grants: administrators and their roles, security settings, mail, phone, one-time codes and signing keys. Those endpoints answer only a super admin's session — never a token.

### Managing administrator roles

```bash
curl -s https://admin.example.com/api/v1/admin/admin-roles \
  -b admin.txt -H 'Content-Type: application/json' \
  -d '{"name": "support", "description": "Helps people sign in", "permissions": ["users.read", "users.write", "activity.read"]}'
```

`GET /api/v1/admin/admin-roles` lists them, `PATCH /api/v1/admin/admin-roles/:id` replaces a role's permissions, and `DELETE /api/v1/admin/admin-roles/:id` removes it. Roles are given to administrators as `assignments` on `POST /api/v1/admin/admins` and `PATCH /api/v1/admin/admins/:id` ([Registration](/en/registration#more-administrators)).

### What the signed-in administrator may do

```bash
curl -s https://admin.example.com/api/v1/admin/me -b admin.txt
```

```json
{
	"id": "…",
	"username": "ops@example.com",
	"roles": ["support"],
	"permissions": ["activity.read", "users.read", "users.write"],
	"scoped_permissions": { "0b7e…": ["applications.read", "role_assignments.write"] },
	"is_super_admin": false,
	"mfa_enabled": true
}
```

The panel hides what an administrator may not do, but the server checks every call regardless: a missing permission answers `403 forbidden`.

### Permissions for a program

A program calling the admin API with a token has the permissions its token's **scopes** name: the Admin API's scopes are the permissions above (`users.read`, `applications.write`, …), limited to those the application is allowed. It acts as a service administrator — never a super admin. See [Admin API from a program](/en/admin-api).
