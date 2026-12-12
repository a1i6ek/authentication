---
title: Provider endpoints
description: Every OAuth 2.0 and OpenID Connect endpoint, with its parameters and answers, on the issuer's address.
section: reference
order: 1
icon: ri-global-line
---

All on the issuer, `https://id.example.com`. These follow their specifications: forms in, JSON out, OAuth errors (`{"error", "error_description"}`) rather than problem details. CORS is open on them, without credentials.

## Discovery and keys

| Endpoint                                      | What                                                                                                 |
| --------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `GET /.well-known/openid-configuration`       | The discovery document: every endpoint, grant, scope, claim and algorithm supported                  |
| `GET /.well-known/jwks.json`                  | The public keys tokens are signed with (RS256, PS256, ES256). Cache it; refetch for an unknown `kid` |
| `GET /.well-known/apple-app-site-association` | The iOS apps allowed passkeys on this domain (`webcredentials`), from the applications' settings     |
| `GET /.well-known/assetlinks.json`            | The Android apps allowed likewise (`get_login_creds`)                                                |

## Authorization

### `GET /oauth2/authorize`

Starts a sign-in. Also `POST /oauth2/authorize` with the same parameters as a form. Parameters and answers: [Getting a token](/en/tokens#2-send-the-browser-to-the-authorization-endpoint).

| Parameter                                     | Notes                                                   |
| --------------------------------------------- | ------------------------------------------------------- |
| `response_type`                               | `code` only                                             |
| `client_id`, `redirect_uri`, `scope`, `state` | Required                                                |
| `code_challenge`, `code_challenge_method`     | Required, `S256`                                        |
| `nonce`                                       | Required with `openid`                                  |
| `resource`                                    | One API's identifier                                    |
| `prompt`                                      | `none`, `login`, `consent`; `none` alone                |
| `max_age`, `login_hint`, `ui_locales`         | Optional                                                |
| `request_uri`                                 | A handle from `/oauth2/par`, in place of the parameters |

Answers `302` to the sign-in pages (`/login?…&request=<handle>`, [how](/en/sessions#how-a-sign-in-reaches-the-pages)), or to `redirect_uri` with `code`, `state` and `iss`, or with `error`.

### `POST /oauth2/par`

Pushes an authorization request (RFC 9126), authenticated as the client, with the parameters `/oauth2/authorize` takes. Answers `201 {"request_uri", "expires_in": 90}`.

### `POST /oauth2/device_authorization`

Starts a device sign-in (RFC 8628) with `client_id` and `scope` (and `resource`). Answers `device_code`, `user_code`, `verification_uri`, `verification_uri_complete`, `expires_in` and `interval`.

## Tokens

### `POST /oauth2/token`

| `grant_type`                                      | Takes                                                                                                    |
| ------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `authorization_code`                              | `code`, `redirect_uri`, `code_verifier`                                                                  |
| `refresh_token`                                   | `refresh_token`, optionally a narrower `scope`                                                           |
| `client_credentials`                              | `resource` (one), optionally `scope`                                                                     |
| `urn:ietf:params:oauth:grant-type:device_code`    | `device_code`                                                                                            |
| `urn:ietf:params:oauth:grant-type:token-exchange` | `subject_token`, `subject_token_type`, `resource`, optionally `scope`, `actor_token`, `actor_token_type` |

Plus the client's authentication: `client_id` alone (a public client), HTTP Basic with the secret (`client_secret_basic`), `client_secret_post`, or `client_assertion_type` and `client_assertion` (`private_key_jwt`). Answers `access_token`, `token_type`, `expires_in`, `scope`, and `refresh_token`, `id_token` or `issued_token_type` as the grant gives. Examples for each: [Getting a token](/en/tokens).

### `POST /oauth2/revoke`

Revokes a token (RFC 7009): `token`, optionally `token_type_hint`, and the client's authentication. A refresh token takes its family with it. Answers `200` whether or not the token was live.

### `POST /oauth2/introspect`

Says whether a token is live (RFC 7662), to the token's own confidential client or one listed for its API: `token`, and the client's authentication. `Accept: application/token-introspection+jwt` signs the answer (RFC 9701). See [Checking tokens](/en/validating-tokens#by-introspection).

### `POST /oauth2/register`

Registers a client (RFC 7591) with a bearer token for the Admin API carrying `applications.write`. Takes the client's metadata as JSON (`client_name`, `application_type`, `redirect_uris`, `grant_types`, `token_endpoint_auth_method`, `jwks` or `jwks_uri`, `scope`, `backchannel_logout_uri`, …); answers `201` with `client_id` and, for a confidential client, `client_secret`. See [Registration](/en/registration#dynamic-registration-rfc-7591).

## The signed-in person

### `GET /oauth2/userinfo`

The person's claims, for an access token carrying `openid` (also `POST /oauth2/userinfo`). What it says depends on the scopes:

| Scope     | Claims                                                       |
| --------- | ------------------------------------------------------------ |
| always    | `sub`                                                        |
| `profile` | `name`, `given_name`, `family_name`, `preferred_username`    |
| `email`   | `email`, `email_verified`                                    |
| `phone`   | `phone_number` (E.164), `phone_number_verified`              |
| `roles`   | `roles`, `global_roles`, where the application asserts roles |

A person with no address has no `email` claim at all. Key people on `sub`, never on an address, a number or a username.

### `GET /oauth2/logout`

RP-initiated logout (also `POST /oauth2/logout`): `id_token_hint`, `post_logout_redirect_uri`, `state`, optionally `client_id`, `logout_hint` and `ui_locales`. Without `id_token_hint` the person is asked first. See [Sessions](/en/sessions#signing-out).

## Signing in elsewhere

Steps of a sign-in, which the sign-in pages link to. Your application does not call them.

| Endpoint                             | What                                                                                   |
| ------------------------------------ | -------------------------------------------------------------------------------------- |
| `GET /oauth2/social/:slug/start`     | Sends the browser to a social provider (Google, Apple, Yandex, VK, Telegram, any OIDC) |
| `GET /oauth2/social/:slug/callback`  | Where the provider sends the browser back                                              |
| `POST /oauth2/social/:slug/callback` | The same, for providers that post their answer (Apple)                                 |
| `GET /oauth2/sso/:slug/start`        | Sends the browser to an organisation's identity provider (OIDC or SAML)                |
| `GET /oauth2/sso/:slug/callback`     | An OIDC identity provider's return                                                     |
| `POST /oauth2/sso/:slug/acs`         | A SAML identity provider's posted assertion (HTTP-POST binding)                        |
| `GET /oauth2/sso/:slug/acs`          | The browser's return after the posted assertion, where it is checked                   |
| `GET /oauth2/sso/:slug/metadata`     | This server's SAML service provider metadata, for the identity provider                |
| `GET /oauth2/sso/:slug/jwks`         | The keys this server signs its requests to that provider with                          |

## Webhooks

| Endpoint                  | What                                                                                       |
| ------------------------- | ------------------------------------------------------------------------------------------ |
| `GET /webhooks/whatsapp`  | Meta's verification of the webhook: answered only with the verify token set in the panel   |
| `POST /webhooks/whatsapp` | Delivery reports for sign-in codes sent by WhatsApp, taken only signed with the app secret |
