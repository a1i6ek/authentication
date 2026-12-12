---
title: Registration
description: How accounts, administrators and applications come to exist — by the person signing up, by an administrator, or by a program.
section: auth
order: 3
icon: ri-user-add-line
---

Three things are registered, each its own way:

| What               | Who registers it                               | How                                                                        |
| ------------------ | ---------------------------------------------- | -------------------------------------------------------------------------- |
| A person's account | The person, while signing in                   | [An emailed code, a phone number, or a password](#people-signing-up)       |
|                    | An administrator or a program                  | [`POST /api/v1/admin/users`](#creating-a-user)                             |
| An administrator   | Whoever installs the server, then super admins | [Setup, the command line, or `POST /api/v1/admin/admins`](#administrators) |
| An application     | An administrator or a program                  | [`POST /api/v1/admin/applications` or `/oauth2/register`](#applications)   |

## People signing up

A person signs up **within a sign-in**: on an application's sign-in page under that application's login flow, or on the account page under the default flow. They may only if

- the login flow allows registration (`allow_registration`), and
- the application allows it too (`allow_registration`) and is enabled.

Otherwise the same steps sign in only those who already have an account.

### By an emailed code

The default flow. Sending a code to a new address and proving it makes the account — there is no separate sign-up step:

```bash
curl -s https://id.example.com/api/v1/account/login/email \
  -H 'Content-Type: application/json' -c cookies.txt \
  -d '{"email": "grace@example.com", "request": "'"$HANDLE"'"}'

curl -s https://id.example.com/api/v1/account/login/code \
  -H 'Content-Type: application/json' -b cookies.txt -c cookies.txt \
  -d '{"handle": "…", "code": "482913", "accept_terms": true}'
```

The code proves the address, so the account starts verified. `accept_terms` is the agreement box, needed when the organisation has terms. Mail sending must be on: with it off, no code arrives.

### By a phone number

The same with `POST /api/v1/account/login/phone` and `POST /api/v1/account/login/phone/code`. A new number makes an account with a number and no address; the number is kept in E.164 form (`+996555123456`) and starts verified.

### With a password

Where the flow offers the password step:

```bash
curl -s https://id.example.com/api/v1/account/register \
  -H 'Content-Type: application/json' -c cookies.txt \
  -d '{
    "request": "'"$HANDLE"'",
    "email": "grace@example.com",
    "password": "a long passphrase of her own",
    "first_name": "Grace",
    "last_name": "Hopper",
    "accept_terms": true
  }'
```

| Field                     | Rules                                                                                            |
| ------------------------- | ------------------------------------------------------------------------------------------------ |
| `email`                   | Required, a valid address, at most 255 characters                                                |
| `password`                | Required; at least the length the server sets, at most 128; refused if it is known from a breach |
| `first_name`, `last_name` | Optional, at most 100 characters each                                                            |
| `accept_terms`            | `true` when the organisation has terms                                                           |
| `request`                 | The sign-in's handle; empty on the account page                                                  |

The answer is a sign-in's ([Sessions](/en/sessions#what-a-sign-in-answers)). An address already taken answers exactly as a new one does, so the form does not reveal who has an account. Where the flow says so, the person is sent a link to prove the address, which the page sends back with `POST /api/v1/account/verify-email` (`{"token"}`).

### What every account has

- An **address, a number, or both** — or neither, when a social provider made it without proving either: it then signs in through that provider alone ([Signing up with a social provider](#signing-up-with-a-social-provider)).
- A **username**, made from the address (`grace`, or `grace4821` where that is taken; `user` and digits for a number alone, or for neither). It is shown and sent as `preferred_username`, but never signed in with.
- The **default roles** (those marked `is_default`), given to anyone created without roles of their own.

### Signing up with a social provider

A first sign-in through a social provider (`GET /oauth2/social/:slug/start`) lands on the account already connected to that provider's account, else on an existing account it may link to, else on a new one, where the provider's `allow_registration` and the flow allow it. Only what the provider proved counts:

| What the provider sends                        | Google, Apple, OIDC                        | Telegram               | VK, Yandex            |
| ---------------------------------------------- | ------------------------------------------ | ---------------------- | --------------------- |
| An address, with `email_verified: true`        | Kept on the account, proved                | —                      | —                     |
| A number, with `phone_number_verified: true`   | Kept on the account, proved (OIDC)         | Always: Telegram's own | —                     |
| An address or number it does not say it proved | Not kept: it stays on the connection alone | —                      | The address: not kept |

An account made with neither signs in through its provider alone; its ID tokens have no `email` or `phone_number` claim, and a flow requiring a verified address admits it. An administrator can give it an address or number ([Creating a user](#creating-a-user)).

An existing account with the same address or number is linked only when the provider proved it, the account proved it too, and the provider allows it: `link_verified_emails` for addresses (on by default), `link_verified_phones` for numbers (off by default, since numbers change hands). Otherwise, as when an address and a number name two different accounts, the sign-in is refused with `social_link_refused`, and the person signs in as they usually do and connects the provider from their account. No second account is made beside one that matches.

### Forgotten passwords

`POST /api/v1/account/forgot-password` with `{"email"}` sends a link — and answers the same whether or not the address has an account. The page then checks the link with `GET /api/v1/account/reset-password` (`?token=…`) and sets the password with `POST /api/v1/account/reset-password` (`{"token", "password"}`). A new password ends every session and token of the account.

## Creating a user

An administrator with `users.write` — or a program with a token carrying it — creates accounts directly:

```bash
curl -s https://admin.example.com/api/v1/admin/users \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{
    "email": "grace@example.com",
    "is_email_verified": true,
    "first_name": "Grace",
    "last_name": "Hopper",
    "password": "Temporary-Passw0rd-2026",
    "confirm_password": "Temporary-Passw0rd-2026",
    "is_password_temporary": true,
    "data": { "department": "Engineering" }
  }'
```

| Field                                    | What                                                                                                                                         |
| ---------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `email`, `phone`                         | One at least, except in an update of an account that signs in through a social provider. The phone as people write it, with its country code |
| `is_email_verified`, `is_phone_verified` | Left out: unverified                                                                                                                         |
| `username`                               | Optional; made from the address when left out                                                                                                |
| `password`, `confirm_password`           | Needs an address. Left out, the person signs in by code                                                                                      |
| `is_password_temporary`                  | `true` makes the person choose a new one at their next sign-in                                                                               |
| `is_active`                              | Left out: active                                                                                                                             |
| `data`                                   | Values of the organisation's own user fields (`GET /api/v1/admin/user-fields`)                                                               |

The answer is `201` with `{"user": {…}}`. Give them roles with `POST /api/v1/admin/users/:id/role-mappings` ([Roles](/en/roles#giving-a-user-roles)).

## Administrators

Administrators are not people's accounts: they sign in to the admin panel only, with their own username (their address) and password.

### The first administrator

Made once, by whoever installs the server, in one of two ways:

- **In the browser:** the admin panel opens on its setup page while no administrator exists. It calls `GET /api/v1/admin/setup` (`{"required": true}`) and `POST /api/v1/admin/setup` with `{"email", "password", "first_name", "last_name"}`. Once any administrator exists, setup is refused.
- **On the command line,** with the password on standard input:

  ```bash
  printf '%s' "$PASSWORD" | id admin create -email admin@example.com -first-name Ada -last-name Lovelace
  ```

Either way, the first administrator is a **super admin**.

### More administrators

A super admin adds others with `POST /api/v1/admin/admins`:

```json
{
	"email": "ops@example.com",
	"first_name": "Lin",
	"last_name": "Ops",
	"status": "active",
	"password": "…",
	"confirm_password": "…",
	"assignments": [
		{ "role_id": "6f1c…", "application_id": null },
		{ "role_id": "a2d9…", "application_id": "0b7e…" }
	]
}
```

Each assignment gives one [administrator role](/en/roles#administrator-roles): for the whole panel (`application_id: null`) or for one application. `status` is `active`, `suspended` or `disabled`; only an active administrator signs in.

## Applications

### From the admin API

With `applications.write`, an application is made from its **profile**, a **name** and, for one that signs people in, a **redirect URI**. The server gives it everything else its profile starts with:

```bash
curl -s https://admin.example.com/api/v1/admin/applications \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{"profile": "web", "name": "Shop", "redirect_uris": ["https://shop.example.com/callback"]}'
```

```json
{
	"application": { "id": "0b7e…", "client_id": "shop-3f9a1c", "profile": "web", "name": "Shop", … },
	"client_secret": "only shown now"
}
```

| Profile   | For                            | Proves itself with                                                       | Grants                                             |
| --------- | ------------------------------ | ------------------------------------------------------------------------ | -------------------------------------------------- |
| `web`     | A server-rendered site (a BFF) | A client secret, or `private_key_jwt`                                    | `authorization_code`, `refresh_token`              |
| `spa`     | A browser app with no backend  | Nothing (PKCE)                                                           | `authorization_code`, `refresh_token`              |
| `native`  | An iOS or Android app          | Nothing (PKCE)                                                           | `authorization_code`, `refresh_token`              |
| `desktop` | A desktop app, a CLI, a TV     | Nothing (PKCE)                                                           | `authorization_code`, `refresh_token`, device code |
| `machine` | A service acting as itself     | Its own key (`private_key_jwt`; the panel makes one), or a client secret | `client_credentials` only                          |

Made through the API, a `web` or `machine` application gets a client secret unless the request sends `"token_auth_method": "private_key_jwt"` with its public keys (`jwks` or `jwks_uri`). The secret is shown **once**: rotate it with `POST /api/v1/admin/applications/:id/secret` if it is lost. An update (`PATCH /api/v1/admin/applications/:id`) changes only the fields it names; a setting the profile does not allow is refused. Allow it to call an API with `PUT /api/v1/admin/applications/:id/apis/:api` ([Admin API reference](/en/admin-applications)).

### Dynamic registration (RFC 7591)

The same, in the standard's shape, at the provider — with an admin API token carrying `applications.write`:

```bash
curl -s https://id.example.com/oauth2/register \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{
    "client_name": "Shop",
    "application_type": "web",
    "redirect_uris": ["https://shop.example.com/callback"],
    "token_endpoint_auth_method": "client_secret_basic",
    "grant_types": ["authorization_code", "refresh_token"],
    "scope": "openid profile email offline_access"
  }'
```

```json
{
	"client_id": "shop-3f9a1c",
	"client_secret": "…",
	"client_id_issued_at": 1765396400,
	"client_secret_expires_at": 0,
	"client_name": "Shop",
	"redirect_uris": ["https://shop.example.com/callback"]
}
```

Registration without a token is refused, and so is `dpop_bound_access_tokens` (tokens here are bearer tokens only).
