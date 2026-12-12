---
title: Sessions
description: How people and administrators get a session, what the cookies are, how a sign-in goes step by step, and how to sign out.
section: auth
order: 2
icon: ri-user-follow-line
---

A **session** is a browser signed in. There are two kinds, kept apart on purpose — signing in to an application never signs anyone in to the admin panel:

| Session            | Made by                   | Cookie (over https)      | Cookie (plain http, development) | Used by                         |
| ------------------ | ------------------------- | ------------------------ | -------------------------------- | ------------------------------- |
| A person's         | The sign-in pages         | `__Host-id_user_session` | `id_user_session`                | The account API, single sign-on |
| An administrator's | The admin panel's sign-in | `__Host-id_session`      | `id_session`                     | The admin API                   |

Both cookies are `HttpOnly`, `SameSite=Lax`, and `Secure` with the `__Host-` prefix over https, so no script and no sibling subdomain can read or plant them. Sessions are stored as hashes and read from the database on every request: ending one takes effect at once.

> [!NOTE]
> **Your application does not use these cookies.** It gets _tokens_ through the provider ([Getting a token](/en/tokens)) and keeps its own session. The cookies below are what the sign-in pages and the admin panel use; they are documented for scripts, tests and anyone building their own pages.

## A person's session

### How a sign-in reaches the pages

1. Your application sends the browser to `/oauth2/authorize`.
2. With no session, the provider checks the request, holds it under a **handle** and sends the browser to the sign-in page. A request sent in the URL is shown there as it was checked, its standard parameters first and the handle last; `state`, `nonce` and the PKCE challenge are left out:

   ```text
   https://id.example.com/login?response_type=code&client_id=<id>&redirect_uri=<uri>&scope=<scopes>&resource=<api>&request=<handle>
   ```

   A pushed request ([PAR](/en/provider-endpoints#postoauth2par)) shows the handle alone: `https://id.example.com/login?request=<handle>`. The pages read only `request`: what else is shown is for the reader, and editing it changes nothing.

3. The page reads what it should ask for (`GET /api/v1/account/login-options`) and the application's name (`GET /api/v1/account/requests/:handle`).
4. The person signs in through the account API (below). Each step answers with where to go next.
5. Once signed in, the answer's `redirect_to` goes back to `/oauth2/authorize`, which now finds the session and redirects to the application with a code.

Every sign-in endpoint takes the handle as `request`. Without one, the person signs in to their account page only.

### With an emailed code (the default)

```bash
# 1. Send a code. The answer is the same whether or not the address has an account.
curl -s https://id.example.com/api/v1/account/login/email \
  -H 'Content-Type: application/json' -c cookies.txt \
  -d '{"email": "ada@example.com", "request": "'"$HANDLE"'"}'
```

```json
{
	"code": {
		"handle": "c0de…",
		"email": "ada@example.com",
		"expires_at": "2026-12-10T10:15:00Z",
		"resend_after": 60
	}
}
```

```bash
# 2. Prove it. A new address makes an account here (accept_terms when the flow asks).
curl -s https://id.example.com/api/v1/account/login/code \
  -H 'Content-Type: application/json' -b cookies.txt -c cookies.txt \
  -d '{"handle": "c0de…", "code": "482913", "accept_terms": true}'
```

`POST /api/v1/account/login/code/resend` with `{"handle"}` sends another, no sooner than `resend_after` seconds.

> [!TIP]
> On a developer's machine (`make dev`, with `MODE=dev` in `.env`), every emailed and phone code is `000000`, nothing is sent and `resend_after` is `0`. A wrong code is still refused, and each code still works once. The server refuses this mode at any address that is not the machine's own, so production always sends real codes.

### With a password

```bash
curl -s https://id.example.com/api/v1/account/login \
  -H 'Content-Type: application/json' -c cookies.txt \
  -d '{"email": "ada@example.com", "password": "correct horse battery staple", "request": "'"$HANDLE"'"}'
```

A wrong address and a wrong password answer alike (`invalid_credentials`), and an unknown address costs as long as a known one.

### With a phone number

```bash
curl -s https://id.example.com/api/v1/account/login/phone \
  -H 'Content-Type: application/json' -c cookies.txt \
  -d '{"phone": "+996 555 123 456", "channel": "telegram", "request": "'"$HANDLE"'"}'
```

`channel` is `telegram` or `whatsapp`, of those set up. Then `POST /api/v1/account/login/phone/code` with `{"handle", "code"}`, as for an emailed code; `POST /api/v1/account/login/phone/resend` takes `{"handle", "channel"}`. Only numbers from the countries the panel allows are sent a code.

### With a passkey

`POST /api/v1/account/login/passkey` returns WebAuthn options and a handle; pass the options to `navigator.credentials.get()` and send its answer to `POST /api/v1/account/login/passkey/finish` as `{"handle", "response"}`.

### What a sign-in answers

Every way in answers the same shape, and sets the session cookie when it is done:

| Answer                                                   | Means                                                                                |
| -------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| `{"redirect_to": "…"}`                                   | Signed in. Send the browser there (back to `/oauth2/authorize`, or the account page) |
| `{}`                                                     | Signed in, with nowhere to go (no `request`)                                         |
| `{"second_factor": true}`                                | The flow asks for a second factor; a short-lived cookie names this sign-in           |
| `{"password_change_required": true, "reset_token": "…"}` | A temporary password: choose a new one with `POST /api/v1/account/reset-password`    |
| `{"recovery_codes": […]}`                                | Sent once, with a second factor set up while signing in. Show them to the person     |

### The second factor

When the answer is `{"second_factor": true}`:

```bash
curl -s https://id.example.com/api/v1/account/login/second-factor -b cookies.txt
# {"second_factor": {"methods": ["totp", "passkey"], "expires_at": "…", "enrol": false, …}}

curl -s https://id.example.com/api/v1/account/login/second-factor \
  -H 'Content-Type: application/json' -b cookies.txt -c cookies.txt \
  -d '{"code": "123456"}'
```

`code` is the authenticator app's code or a recovery code; a passkey is sent as `{"passkey": <the browser's answer>}`. A flow that requires a second factor of someone who has none sets one up here: `POST /api/v1/account/login/second-factor/authenticator` then `…/authenticator/confirm` with `{"code"}`, or `…/passkeys` then `…/passkeys/finish`. Where the flow makes it optional, `POST /api/v1/account/login/second-factor/leave` goes on without one.

### Using the session

The cookie is the session. Every endpoint under `/api/v1/account` that is about the person reads it:

```bash
curl -s https://id.example.com/api/v1/account/me -b cookies.txt
```

```json
{
	"id": "4b2f8f0e-6d5c-4a8e-9a57-1d2f5f0b9c11",
	"email": "ada@example.com",
	"username": "ada",
	"email_verified": true,
	"phone": "",
	"phone_verified": false,
	"first_name": "Ada",
	"last_name": "Lovelace",
	"created_at": "2026-01-14T09:30:00Z",
	"last_login_at": "2026-12-10T10:12:44Z"
}
```

`GET /api/v1/account/sessions` lists where the person is signed in; `DELETE /api/v1/account/sessions/:id` ends one. Without a session these answer `401 not_signed_in`; a blocked person's answers `account_blocked` once and clears the cookie.

> [!TIP]
> An app that shows the person their own account calls the same endpoints with a **token for the Account API** instead of a cookie: see [Account API](/en/account-api#with-a-token).

### Signing out

From an application, send the browser to the logout endpoint:

```http
GET https://id.example.com/oauth2/logout
  ?id_token_hint=eyJ…
  &post_logout_redirect_uri=https%3A%2F%2Fshop.example.com%2F
  &state=…
```

- With `id_token_hint`, the person is signed out at once and sent to `post_logout_redirect_uri` (which must be registered).
- Without it, the sign-in pages ask first. A `logout_hint` naming someone else signs nobody out.
- Every application the session signed in to with a `backchannel_logout_uri` is told, server to server ([Checking tokens](/en/validating-tokens#being-told-of-a-logout)).

The sign-in pages themselves sign out with `POST /api/v1/account/logout`.

## An administrator's session

The admin panel signs in through the admin API on its own address.

### 1. Sign in

```bash
curl -s https://admin.example.com/api/v1/admin/auth/login \
  -H 'Content-Type: application/json' -c admin.txt \
  -d '{"username": "admin@example.com", "password": "…"}'
```

| Answer               | Next                                                                                                                                 |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `{"admin": {…}}`     | Signed in                                                                                                                            |
| `{"next": "mfa"}`    | Send the second factor (step 2)                                                                                                      |
| `{"next": "enroll"}` | Second factors are required and this administrator has none: set one up first (`POST /api/v1/admin/mfa/totp`, then `…/totp/confirm`) |

A wrong username or password answers `401 admin_wrong_credentials`, alike for both.

### 2. The second factor

```bash
curl -s https://admin.example.com/api/v1/admin/auth/mfa \
  -H 'Content-Type: application/json' -b admin.txt -c admin.txt \
  -d '{"code": "123456"}'
```

The session's token is replaced once the second factor is through: keep the new cookie. `POST /api/v1/admin/auth/mfa/passkey` begins a passkey instead.

### 3. Use and check it

```bash
curl -s https://admin.example.com/api/v1/admin/auth/session -b admin.txt
# {"state": "signed_in", "mfa_required": true}

curl -s https://admin.example.com/api/v1/admin/me -b admin.txt
```

`state` is `none`, `mfa`, `enroll` or `signed_in`. `GET /api/v1/admin/me` answers the administrator with their roles and permissions ([Roles](/en/roles#administrator-roles)). An administrator idle for too long is signed out.

### 4. Sign out

`POST /api/v1/admin/auth/logout` ends this session. `GET /api/v1/admin/sessions` lists the administrator's sessions, `DELETE /api/v1/admin/sessions/:id` ends one, and `DELETE /api/v1/admin/sessions` ends every other.

> [!WARNING]
> A program managing the server should not sign in as a person. Give it a `machine` application and a token for the Admin API: [Admin API from a program](/en/admin-api).
