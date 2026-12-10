---
title: Overview
description: What the server offers, where each API answers, and which one to use for what.
section: start
order: 1
icon: ri-compass-3-line
---

The server is an OAuth 2.0 authorization server and OpenID Connect provider. It signs people in on its own pages, issues tokens to applications, and is managed through an admin panel. Everything it does is reachable over three HTTP APIs.

| API             | Base path                 | Who calls it                                               | Authenticated by                                                       |
| --------------- | ------------------------- | ---------------------------------------------------------- | ---------------------------------------------------------------------- |
| The provider    | `/oauth2`, `/.well-known` | Your applications, APIs and services                       | Client credentials, PKCE, bearer tokens (OAuth 2.0)                    |
| The account API | `/api/v1/account`         | The sign-in pages, or an app acting for a signed-in person | The person's session cookie, or a bearer token for the Account API     |
| The admin API   | `/api/v1/admin`           | The admin panel, or a program managing the server          | An administrator's session cookie, or a bearer token for the Admin API |

## Where each API answers

The Go server listens on one port that is never published. Two web apps stand in front of it, and each passes on only its own paths. So every API is called **on an app's address**, never on the server's port:

| Origin                                                                    | In development          | Serves                                                                 |
| ------------------------------------------------------------------------- | ----------------------- | ---------------------------------------------------------------------- |
| The sign-in app (`ID_ISSUER`), for example `https://id.example.com`       | `http://localhost:5173` | The provider (`/oauth2`, `/.well-known`), the account API, `/webhooks` |
| The admin panel (`ID_ADMIN_URL`), for example `https://admin.example.com` | `http://localhost:5174` | The admin API (`/api/v1/admin`)                                        |

The sign-in app's address is also the **issuer**: the `iss` of every token, and the base of discovery. Through these pages, `https://id.example.com` stands for the issuer and `https://admin.example.com` for the admin panel.

> [!WARNING]
> The admin API is not reachable through the sign-in app, and the provider is not reachable through the admin panel. A request to the wrong origin answers `404`.

## Start from discovery

Every endpoint of the provider, and what it supports, is listed in the discovery document. Read it rather than hard-coding paths:

```bash
curl -s https://id.example.com/.well-known/openid-configuration | jq
```

```json
{
	"issuer": "https://id.example.com",
	"authorization_endpoint": "https://id.example.com/oauth2/authorize",
	"token_endpoint": "https://id.example.com/oauth2/token",
	"userinfo_endpoint": "https://id.example.com/oauth2/userinfo",
	"jwks_uri": "https://id.example.com/.well-known/jwks.json",
	"code_challenge_methods_supported": ["S256"]
}
```

## Which API for what

| You want to…                                                  | Use                                                                                      |
| ------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| Sign people in to your application                            | The provider: the authorization code flow with PKCE ([Tokens](/en/tokens))               |
| Let a backend service call an API as itself                   | The provider: `client_credentials` ([Tokens](/en/tokens))                                |
| Know who is signed in, and how                                | The ID token, or `/oauth2/userinfo`                                                      |
| Check a token at your own API                                 | The JWKS, or introspection ([Checking tokens](/en/validating-tokens))                    |
| Show or change the signed-in person's own account in your app | The account API with a token for the Account API ([Account API](/en/account-api))        |
| Manage users, roles, applications or settings from a program  | The admin API with a token for the Admin API ([Admin API from a program](/en/admin-api)) |
| Create accounts                                               | [Registration](/en/registration)                                                         |
| Give people roles and read them from tokens                   | [Roles and permissions](/en/roles)                                                       |

## Concepts

- **Application (client).** Anything that asks for tokens. Each has a _profile_ — `web`, `spa`, `native`, `desktop` or `machine` — that decides what it may use: its grants, how it proves itself, and its token lifetimes.
- **API (resource server).** Something that accepts tokens, registered with an _identifier_ such as `https://orders.example.com`. A token for it is asked for with `resource=<identifier>`, and its `aud` is exactly that.
- **Scope.** What a token allows. OpenID Connect's (`openid`, `profile`, `email`, `phone`, `offline_access`, `roles`) and each API's own (`orders:read`).
- **Session.** A person signed in on the sign-in pages, kept in a cookie, shared by every application they sign in to (single sign-on). Administrators have their own sessions, apart from people's.
- **Login flow.** What a sign-in asks for: an emailed code, a password, a phone number, passkeys, social and enterprise providers, a second factor. Each application uses one; the default flow is used where none is set.
- **Role.** A name given to users, global or belonging to one application, carried in tokens when asked for. Administrators have roles of their own, which grant **permissions** in the admin panel.

## Two system APIs

Two APIs are made by the server itself and cannot be deleted:

| API             | Identifier (`resource`) | Scopes                                                                                                   |
| --------------- | ----------------------- | -------------------------------------------------------------------------------------------------------- |
| The Admin API   | `urn:id:admin-api`      | One per administrator permission, such as `users.read` ([the list](/en/roles#administrator-permissions)) |
| The Account API | `urn:id:account-api`    | `account.read`, `account.write`                                                                          |

An application allowed one of them can ask for a token for it and call that API with `Authorization: Bearer`.
