---
title: 'Admin API: settings and administrators'
description: Endpoints for the activity log, the organisation, sign-in providers, login flows, languages, and the super admin's settings and administrators.
section: reference
order: 6
icon: ri-settings-3-line
---

On `https://admin.example.com/api/v1/admin`. The endpoints guarded by a permission take a session cookie or an Admin API token; the **super admin's** take a super admin's session cookie only.

## Activity

| Endpoint                        | Permission      | What                                                                                           |
| ------------------------------- | --------------- | ---------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/overview`    | `activity.read` | The dashboard's counts: users, sign-ins, failures, by day                                      |
| `GET /api/v1/admin/logs`        | `activity.read` | The activity log, newest first: filter by `actor`, `q`, `ip`, `from`, `to`; page with `before` |
| `GET /api/v1/admin/logs/export` | `activity.read` | The same, as a file                                                                            |

## The organisation

| Endpoint                                 | Permission           | What                                                                                                 |
| ---------------------------------------- | -------------------- | ---------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/organization`         | `organization.read`  | Its name, slug, support contacts, terms, privacy and time zone                                       |
| `PATCH /api/v1/admin/organization`       | `organization.write` | `{"name", "slug", "support_email", "support_phone", "terms_url", "privacy_url", "timezone", "data"}` |
| `PUT /api/v1/admin/organization/logo`    | `organization.write` | The logo, as the PNG or JPEG file's own bytes                                                        |
| `DELETE /api/v1/admin/organization/logo` | `organization.write` | Removes the logo                                                                                     |

## Social providers

| Endpoint                                        | Permission     | What                                                                                                                                                                                                                                                                                                 |
| ----------------------------------------------- | -------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/social-providers`            | `social.read`  | The providers people may sign in with                                                                                                                                                                                                                                                                |
| `GET /api/v1/admin/social-providers/:id`        | `social.read`  | One, without its secret                                                                                                                                                                                                                                                                              |
| `GET /api/v1/admin/social-providers/:id/secret` | `social.write` | Its secret, read back; recorded like a change                                                                                                                                                                                                                                                        |
| `POST /api/v1/admin/social-providers`           | `social.write` | `{"kind", "name", "slug", "client_id", "client_secret", "scopes", "allow_registration", "link_verified_emails", "link_verified_phones", "is_enabled", …}`; `kind` is `google`, `apple`, `yandex`, `vk`, `telegram` or `oidc`; Apple takes `team_id`, `key_id`, `private_key`; any OIDC its endpoints |
| `PATCH /api/v1/admin/social-providers/:id`      | `social.write` | Changes it                                                                                                                                                                                                                                                                                           |
| `DELETE /api/v1/admin/social-providers/:id`     | `social.write` | Removes it, with every connection to it; `409 social_provider_only_way_in` while it is the only way someone signs in                                                                                                                                                                                 |

## Enterprise SSO

| Endpoint                                                       | Permission  | What                                                                                                                         |
| -------------------------------------------------------------- | ----------- | ---------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/sso-connections`                            | `sso.read`  | The organisations' identity providers                                                                                        |
| `GET /api/v1/admin/sso-connections/:id`                        | `sso.read`  | One, with its role mappings                                                                                                  |
| `GET /api/v1/admin/sso-connections/:id/domains`                | `sso.read`  | Its domains, and whether each is proved by DNS                                                                               |
| `POST /api/v1/admin/sso-connections`                           | `sso.write` | `{"protocol": "oidc" or "saml", "name", "slug", "domains", …}` with the protocol's settings, role mappings and account rules |
| `POST /api/v1/admin/sso-connections/test`                      | `sso.write` | Checks settings against the provider before saving                                                                           |
| `PATCH /api/v1/admin/sso-connections/:id`                      | `sso.write` | Changes it                                                                                                                   |
| `DELETE /api/v1/admin/sso-connections/:id`                     | `sso.write` | Removes it                                                                                                                   |
| `POST /api/v1/admin/sso-connections/:id/refresh-metadata`      | `sso.write` | Fetches a SAML provider's metadata again                                                                                     |
| `POST /api/v1/admin/sso-connections/:id/domains/:domain/check` | `sso.write` | Looks for the domain's DNS proof now                                                                                         |

A connection signs in only its domains, and takes over an existing account only at a domain proved by DNS.

## Login flows

| Endpoint                               | Permission          | What                                                                                                                                                                                                                                                 |
| -------------------------------------- | ------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/login-flows`        | `login_flows.read`  | Every flow, the default marked                                                                                                                                                                                                                       |
| `GET /api/v1/admin/login-flows/:id`    | `login_flows.read`  | One flow and its steps                                                                                                                                                                                                                               |
| `POST /api/v1/admin/login-flows`       | `login_flows.write` | `{"name", "slug", "steps", "allow_sign_in", "allow_registration", "allow_password_reset", "allow_remember_me", "require_second_factor", "verify_email_on_register", "require_verified_email", "session_lifetime_hours", "is_default", "is_enabled"}` |
| `PATCH /api/v1/admin/login-flows/:id`  | `login_flows.write` | Changes it                                                                                                                                                                                                                                           |
| `DELETE /api/v1/admin/login-flows/:id` | `login_flows.write` | Removes it; its applications go back to the default flow                                                                                                                                                                                             |

## Languages

| Endpoint                                              | Permission        | What                                                                            |
| ----------------------------------------------------- | ----------------- | ------------------------------------------------------------------------------- |
| `GET /api/v1/admin/languages`                         | `languages.read`  | The languages, which are offered, and the default                               |
| `POST /api/v1/admin/languages`                        | `languages.write` | `{"code", "name", "native_name", "copy_from"}`: adds one                        |
| `PATCH /api/v1/admin/languages/:code`                 | `languages.write` | `{"is_enabled", "is_default", "position", …}`                                   |
| `DELETE /api/v1/admin/languages/:code`                | `languages.write` | Removes one; English, Russian and Kyrgyz ship and stay                          |
| `GET /api/v1/admin/languages/:code/translations/:app` | `languages.read`  | One app's text in the language (`id` for the sign-in pages)                     |
| `PUT /api/v1/admin/languages/:code/translations/:app` | `languages.write` | `{"messages": {…}}`: saves it; for a shipped language only what differs is kept |

## Super admin only

Session cookie of a super admin; tokens are refused.

### Administrators and their roles

| Endpoint                               | What                                                                           |
| -------------------------------------- | ------------------------------------------------------------------------------ |
| `GET /api/v1/admin/admins`             | The administrators: `search`, `limit`, `offset`                                |
| `POST /api/v1/admin/admins`            | Adds one ([body](/en/registration#more-administrators))                        |
| `GET /api/v1/admin/admins/:id`         | One, with their role assignments                                               |
| `PATCH /api/v1/admin/admins/:id`       | Changes them; `assignments` replaces every role they hold                      |
| `DELETE /api/v1/admin/admins/:id`      | Removes them                                                                   |
| `DELETE /api/v1/admin/admins/:id/mfa`  | Removes their second factors                                                   |
| `GET /api/v1/admin/admin-permissions`  | The catalogue of permissions ([the list](/en/roles#administrator-permissions)) |
| `GET /api/v1/admin/admin-roles`        | The administrator roles                                                        |
| `POST /api/v1/admin/admin-roles`       | `{"name", "description", "permissions"}`                                       |
| `PATCH /api/v1/admin/admin-roles/:id`  | The same; `permissions` replaces what it grants                                |
| `DELETE /api/v1/admin/admin-roles/:id` | Removes it                                                                     |

### Server settings

| Endpoint                                 | What                                                                                                                       |
| ---------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/security`             | `{"require_mfa", "idle_timeout_minutes"}`: whether administrators need a second factor, and when an idle one is signed out |
| `PATCH /api/v1/admin/security`           | Changes them                                                                                                               |
| `GET /api/v1/admin/mail`                 | The mail server and sender; the password is never shown                                                                    |
| `PATCH /api/v1/admin/mail`               | Changes them                                                                                                               |
| `POST /api/v1/admin/mail/test`           | Sends a test message                                                                                                       |
| `GET /api/v1/admin/mail/content`         | The emails' subjects and text, per language                                                                                |
| `PUT /api/v1/admin/mail/content/:code`   | Saves one email's text                                                                                                     |
| `GET /api/v1/admin/phone`                | Telegram Gateway and WhatsApp settings, and the countries numbers may be from                                              |
| `PATCH /api/v1/admin/phone`              | Changes them; tokens are sealed and never shown                                                                            |
| `POST /api/v1/admin/phone/test`          | Sends a test code                                                                                                          |
| `GET /api/v1/admin/otp`                  | `{"code_length", "lifetime_minutes", "max_attempts", "resend_seconds"}` of emailed and phone codes                         |
| `PATCH /api/v1/admin/otp`                | Changes them                                                                                                               |
| `GET /api/v1/admin/signing-keys`         | The keys tokens are signed with, current and retiring                                                                      |
| `POST /api/v1/admin/signing-keys/rotate` | Makes a new current key; the old one keeps verifying until its tokens expire                                               |
