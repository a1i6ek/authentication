---
title: 'Admin API: setup and your account'
description: The admin API's endpoints for the first administrator, signing in, the signed-in administrator's own account, second factors and sessions.
section: reference
order: 3
icon: ri-admin-line
---

On the admin panel's address, under `https://admin.example.com/api/v1/admin`. These endpoints are about **a person at the admin panel**: they take the administrator's session cookie only, never a token. How a sign-in goes: [Sessions](/en/sessions#an-administrators-session).

## Setup

Open only while no administrator exists.

| Endpoint                   | What                                                                                                                      |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/setup`  | `{"required": true}` while there is no administrator                                                                      |
| `POST /api/v1/admin/setup` | `{"email", "password", "first_name", "last_name"}`: makes the first administrator, a super admin. Refused once any exists |

## Signing in

| Endpoint                              | Body                   | What                                                                              |
| ------------------------------------- | ---------------------- | --------------------------------------------------------------------------------- |
| `POST /api/v1/admin/auth/login`       | `username`, `password` | `{"admin"}` when signed in, or `{"next": "mfa"}` / `{"next": "enroll"}`           |
| `GET /api/v1/admin/auth/session`      |                        | `{"state", "mfa_required"}`; `state` is `none`, `mfa`, `enroll` or `signed_in`    |
| `POST /api/v1/admin/auth/mfa`         | `code` or `passkey`    | Finishes a sign-in waiting for its second factor; the session's token is replaced |
| `POST /api/v1/admin/auth/mfa/passkey` |                        | A passkey challenge for that second factor                                        |
| `POST /api/v1/admin/auth/logout`      |                        | Ends this session                                                                 |

## Your account

| Endpoint                              | Body                                                                                              | What                                                                                      |
| ------------------------------------- | ------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/me`                |                                                                                                   | You: names, `roles`, `permissions`, `scoped_permissions`, `is_super_admin`, `mfa_enabled` |
| `PATCH /api/v1/admin/me`              | `first_name`, `last_name`, `email`, `avatar_url`, and `current_password` when the address changes | Your profile                                                                              |
| `POST /api/v1/admin/me/password`      | `current_password`, `new_password`                                                                | A new password                                                                            |
| `GET /api/v1/admin/organization/logo` |                                                                                                   | The organisation's logo, for the panel's header                                           |

## Second factors

| Endpoint                                 | What                                                                    |
| ---------------------------------------- | ----------------------------------------------------------------------- |
| `GET /api/v1/admin/mfa`                  | Your factors. Also open to a sign-in waiting to set one up (`enroll`)   |
| `POST /api/v1/admin/mfa/totp`            | Begins setting up an authenticator app: its secret and `otpauth://` URI |
| `POST /api/v1/admin/mfa/totp/confirm`    | `{"code"}`: set up; answers recovery codes, shown once                  |
| `DELETE /api/v1/admin/mfa/totp`          | Removes the authenticator app                                           |
| `POST /api/v1/admin/mfa/recovery-codes`  | New recovery codes; the old ones stop working                           |
| `POST /api/v1/admin/mfa/passkeys`        | Begins adding a passkey                                                 |
| `POST /api/v1/admin/mfa/passkeys/finish` | The browser's answer: added                                             |
| `DELETE /api/v1/admin/mfa/passkeys/:id`  | Removes a passkey                                                       |

## Your sessions

| Endpoint                            | What                                                                     |
| ----------------------------------- | ------------------------------------------------------------------------ |
| `GET /api/v1/admin/sessions`        | Where you are signed in: address, browser, dates, and which is `current` |
| `DELETE /api/v1/admin/sessions/:id` | Ends one                                                                 |
| `DELETE /api/v1/admin/sessions`     | Ends every one but this                                                  |
