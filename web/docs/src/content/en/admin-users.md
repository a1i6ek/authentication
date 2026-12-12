---
title: 'Admin API: users and roles'
description: Endpoints for users, their fields, sessions and blocking, user roles and who holds them.
section: reference
order: 4
icon: ri-team-line
---

On `https://admin.example.com/api/v1/admin`. Every endpoint here takes an administrator's session cookie **or** an Admin API token; the permission column is what the caller needs (for a token, a scope). See [Roles and permissions](/en/roles).

## Users

| Endpoint                                                   | Permission    | What                                                                                                                                                        |
| ---------------------------------------------------------- | ------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/users`                                  | `users.read`  | A page of users: `search`, `verified`, `role`, `limit` (≤ 200), `offset`                                                                                    |
| `POST /api/v1/admin/users`                                 | `users.write` | Creates a user ([fields](/en/registration#creating-a-user)); `201 {"user"}`                                                                                 |
| `GET /api/v1/admin/users/:id`                              | `users.read`  | One user, with social accounts and whether they have a password and two-step                                                                                |
| `PATCH /api/v1/admin/users/:id`                            | `users.write` | Changes what the body names; an empty `password` keeps theirs                                                                                               |
| `DELETE /api/v1/admin/users/:id`                           | `users.write` | Deletes the user, ending everything they had                                                                                                                |
| `PUT /api/v1/admin/users/:id/block`                        | `users.write` | Blocks: ends sessions, tokens, devices, links, codes and waiting sign-ins at once                                                                           |
| `DELETE /api/v1/admin/users/:id/block`                     | `users.write` | Unblocks, ending the same again                                                                                                                             |
| `DELETE /api/v1/admin/users/:id/sessions`                  | `users.write` | Signs the user out everywhere                                                                                                                               |
| `DELETE /api/v1/admin/users/:id/two-step`                  | `users.write` | Removes their second factors, so they set them up again                                                                                                     |
| `DELETE /api/v1/admin/users/:id/social-accounts/:identity` | `users.write` | Disconnects a social account from them; `409 user_social_account_only_way_in` when it is the only way in of an account with neither an address nor a number |

A user as the API answers it:

```json
{
	"id": "4b2f8f0e-6d5c-4a8e-9a57-1d2f5f0b9c11",
	"email": "grace@example.com",
	"is_email_verified": true,
	"phone": "",
	"is_phone_verified": false,
	"username": "grace",
	"first_name": "Grace",
	"last_name": "Hopper",
	"is_active": true,
	"is_blocked": false,
	"is_password_temporary": false,
	"has_password": true,
	"two_step_enabled": false,
	"social_accounts": [],
	"last_login_at": "2026-12-10T10:12:44Z",
	"agreements_accepted_at": null,
	"data": { "department": "Engineering" },
	"roles": [],
	"created_at": "2026-01-14T09:30:00Z",
	"updated_at": "2026-12-10T10:12:44Z"
}
```

## User fields

The organisation's own fields on every user, kept in `data`.

| Endpoint                               | Permission          | What                                                                                 |
| -------------------------------------- | ------------------- | ------------------------------------------------------------------------------------ |
| `GET /api/v1/admin/user-fields`        | `users.read`        | Every field                                                                          |
| `POST /api/v1/admin/user-fields`       | `user_fields.write` | `{"name", "label", "type", "is_required", "is_unique", "min", "max", "starts_with"}` |
| `PATCH /api/v1/admin/user-fields/:id`  | `user_fields.write` | Changes a field                                                                      |
| `DELETE /api/v1/admin/user-fields/:id` | `user_fields.write` | Removes it, and its values                                                           |

## Sessions

| Endpoint                                 | Permission    | What                                                     |
| ---------------------------------------- | ------------- | -------------------------------------------------------- |
| `GET /api/v1/admin/user-sessions`        | `users.read`  | People's live sessions, newest first, a page at a time   |
| `DELETE /api/v1/admin/user-sessions/:id` | `users.write` | Ends one, telling its applications (back-channel logout) |

## User roles

| Endpoint                                             | Permission                                             | What                                                                                   |
| ---------------------------------------------------- | ------------------------------------------------------ | -------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/user-roles`                       | `users.read` or `applications.read`                    | Roles the caller may see: `search`, `default`, `limit` (≤ 500), `offset`               |
| `GET /api/v1/admin/user-roles/:id`                   | `users.read` or `applications.read`                    | One role, with what it includes and grants                                             |
| `POST /api/v1/admin/user-roles`                      | `user_roles.write` (for its application)               | `{"application_id", "name", "description", "is_default", "inherits", "api_scopes"}`    |
| `PATCH /api/v1/admin/user-roles/:id`                 | `user_roles.write`                                     | The same body; `application_id` is not changed                                         |
| `DELETE /api/v1/admin/user-roles/:id`                | `user_roles.write`                                     | Removes the role from everyone                                                         |
| `GET /api/v1/admin/users/:id/roles`                  | `users.read`                                           | What tokens would carry: `global` and each application's `roles` and `effective_roles` |
| `GET /api/v1/admin/users/:id/role-mappings`          | `users.read`                                           | Every role held, `assigned` directly or `via` others                                   |
| `POST /api/v1/admin/users/:id/role-mappings`         | `role_assignments.write` (for each role's application) | `{"roles": [<role ids>]}`: gives them                                                  |
| `DELETE /api/v1/admin/users/:id/role-mappings/:role` | `role_assignments.write`                               | Takes one away                                                                         |

A permission held for one application reaches only that application's roles; global roles need it held for the whole panel. Guide: [Roles and permissions](/en/roles#user-roles).
