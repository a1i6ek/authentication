---
title: Account API
description: Every endpoint of the account API — the sign-in pages' steps, and the signed-in person's own account, by cookie or by token.
section: reference
order: 2
icon: ri-account-circle-line
---

On the issuer, under `https://id.example.com/api/v1/account`. JSON in and out; failures are [problem details](/en/conventions#problem-details). A change carrying an `Origin` must come from the sign-in app's own.

## With a token

An app can show and change the signed-in person's own account with a **token for the Account API** instead of a cookie:

1. Allow the application the **Account API** (`urn:id:account-api`) with `account.read`, and `account.write` if it changes things.
2. Ask for `resource=urn:id:account-api` and those scopes when signing in.
3. Call the endpoints marked _token_ below with `Authorization: Bearer <token>`.

```bash
curl -s https://id.example.com/api/v1/account/me -H "Authorization: Bearer $ACCOUNT_TOKEN"
```

A `GET` needs `account.read` or `account.write`; anything else needs `account.write`, or answers `403 account_scope_missing`. Access is checked again on every call, so taking the scope away applies at once. Endpoints not marked _token_ refuse tokens: moving the account to another address, two-step settings, consent, agreements and device approvals are the person's own browser's only.

## The organisation and the sign-in page

Read by the sign-in pages before anyone is signed in.

| Endpoint                                      | What                                                                                         |
| --------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `GET /api/v1/account/organization`            | The organisation's name, support contacts, terms and privacy links                           |
| `GET /api/v1/account/organization/logo`       | Its logo (PNG or JPEG), or `404 organization_logo_not_found`                                 |
| `GET /api/v1/account/languages`               | The languages the pages are offered in, and the default                                      |
| `GET /api/v1/account/languages/:code`         | One language's text for the pages                                                            |
| `GET /api/v1/account/login-options`           | What the sign-in asks for, under the application's flow (`?request=<handle>`) or the default |
| `GET /api/v1/account/requests/:handle`        | A sign-in under way: its application, `login_hint` and when it expires                       |
| `GET /api/v1/account/applications/:client_id` | An application's public face: name, logo, links                                              |
| `GET /api/v1/account/social-providers`        | The social providers offered                                                                 |
| `GET /api/v1/account/sso`                     | The enterprise sign-in buttons offered                                                       |
| `POST /api/v1/account/sso/discover`           | `{"email"}`: the identity provider for the address's domain, or `404 no_sso_connection`      |

## Signing in

Each takes the sign-in's handle as `request` (or `handle`), sets the session cookie when done, and answers [what to do next](/en/sessions#what-a-sign-in-answers).

| Endpoint                                    | Body                                                                      | What                                                                                |
| ------------------------------------------- | ------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| `POST /api/v1/account/login/email`          | `email`, `request`                                                        | Sends a code to the address                                                         |
| `POST /api/v1/account/login/code`           | `handle`, `code`, `accept_terms`                                          | Proves it: signs in, or makes the account                                           |
| `POST /api/v1/account/login/code/resend`    | `handle`                                                                  | Another code, after the resend wait                                                 |
| `POST /api/v1/account/login`                | `email`, `password`, `request`                                            | Signs in with a password                                                            |
| `POST /api/v1/account/login/phone`          | `phone`, `channel`, `request`                                             | Sends a code by `telegram` or `whatsapp`                                            |
| `POST /api/v1/account/login/phone/code`     | `handle`, `code`, `accept_terms`                                          | Proves the number                                                                   |
| `POST /api/v1/account/login/phone/resend`   | `handle`, `channel`                                                       | Another code, by the same channel or the other                                      |
| `POST /api/v1/account/login/passkey`        | `request`                                                                 | WebAuthn options for a passkey sign-in, and a handle                                |
| `POST /api/v1/account/login/passkey/finish` | `handle`, `response`                                                      | The browser's answer                                                                |
| `POST /api/v1/account/register`             | `email`, `password`, `first_name`, `last_name`, `accept_terms`, `request` | Makes an account with a password ([Registration](/en/registration#with-a-password)) |

### The second factor

For a sign-in answered `{"second_factor": true}`; the short-lived cookie set with it names the sign-in.

| Endpoint                                                         | What                                                                   |
| ---------------------------------------------------------------- | ---------------------------------------------------------------------- |
| `GET /api/v1/account/login/second-factor`                        | What may be used (`methods`), and whether one must be set up (`enrol`) |
| `POST /api/v1/account/login/second-factor`                       | `{"code"}` (authenticator or recovery code) or `{"passkey"}`           |
| `POST /api/v1/account/login/second-factor/authenticator`         | Begins setting up an authenticator app: its secret and QR URI          |
| `POST /api/v1/account/login/second-factor/authenticator/confirm` | `{"code"}` from the app: set up, and signed in                         |
| `POST /api/v1/account/login/second-factor/passkeys`              | Begins making a passkey                                                |
| `POST /api/v1/account/login/second-factor/passkeys/finish`       | `{"label", "response"}`: made, and signed in                           |
| `POST /api/v1/account/login/second-factor/leave`                 | Goes on without one, where the flow makes it optional                  |

### Passwords and addresses

| Endpoint                               | Body                                                                         | What                                              |
| -------------------------------------- | ---------------------------------------------------------------------------- | ------------------------------------------------- |
| `POST /api/v1/account/forgot-password` | `email`, `request`, `language`                                               | Mails a reset link; answers alike for any address |
| `GET /api/v1/account/reset-password`   | `?token=`                                                                    | Whether a reset link is still good                |
| `POST /api/v1/account/reset-password`  | `token`, `password`                                                          | Sets the password; ends every session and token   |
| `POST /api/v1/account/verify-email`    | `token`, `password` when the link asks                                       | Proves an address from its emailed link           |
| `POST /api/v1/account/logout`          | `client_id`, `post_logout_redirect_uri`, `state`, `ui_locales`, all optional | Signs the browser out; answers where to go        |

## The signed-in person

Need the session cookie, or a token where marked.

| Endpoint                                                   | Token | What                                                                                                      |
| ---------------------------------------------------------- | ----- | --------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/account/me`                                   | read  | The profile: `id`, `email`, `username`, `phone`, names, verification, dates                               |
| `PATCH /api/v1/account/me`                                 | write | `{"first_name", "last_name"}`                                                                             |
| `DELETE /api/v1/account/me`                                | write | Deletes the account, given `{"current_password"}`                                                         |
| `POST /api/v1/account/password`                            | write | `{"current_password", "new_password"}`; ends every session and token, this one too                        |
| `POST /api/v1/account/email`                               |       | `{"email", "current_password"}`: begins moving the account to another address, with a link to the new one |
| `GET /api/v1/account/sessions`                             | read  | Where the person is signed in                                                                             |
| `DELETE /api/v1/account/sessions/:id`                      | write | Ends one                                                                                                  |
| `GET /api/v1/account/connected-applications`               | read  | Applications holding a refresh token for the person                                                       |
| `DELETE /api/v1/account/connected-applications/:client_id` | write | Disconnects one: its tokens are revoked                                                                   |

### Steps of a sign-in

Pages the provider sends the browser to while it signs someone in to an application.

| Endpoint                          | What                                                                         |
| --------------------------------- | ---------------------------------------------------------------------------- |
| `GET /api/v1/account/consent`     | What the application asks for (`?request=`), for the consent page            |
| `POST /api/v1/account/consent`    | `{"request", "yes"}`: the person allows (`true`) or denies                   |
| `POST /api/v1/account/agreements` | `{"accept_terms": true}`: the person accepts the organisation's terms        |
| `GET /api/v1/account/device`      | A device sign-in, by the `user_code` the person typed                        |
| `POST /api/v1/account/device`     | `{"user_code", "yes"}`: the person allows or denies the device               |
| `POST /api/v1/account/step-up`    | `{"user_code"}`: the device asks for a stronger sign-in than the session has |

### Two-step verification

| Endpoint                                              | What                                                         |
| ----------------------------------------------------- | ------------------------------------------------------------ |
| `GET /api/v1/account/two-step`                        | The person's factors and how many recovery codes are left    |
| `POST /api/v1/account/two-step/authenticator`         | Begins adding an authenticator app                           |
| `POST /api/v1/account/two-step/authenticator/confirm` | `{"code"}`: added; recovery codes come with the first factor |
| `POST /api/v1/account/two-step/passkeys`              | Begins adding a passkey                                      |
| `POST /api/v1/account/two-step/passkeys/finish`       | `{"label", "response"}`: added                               |
| `DELETE /api/v1/account/two-step/factors/:id`         | Removes a factor                                             |
| `POST /api/v1/account/two-step/recovery-codes`        | New recovery codes; the old ones stop working                |

Every new factor is mailed to the account.
