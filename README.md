# ID

An OAuth 2.0 authorization server and OpenID Connect provider in Go, with
hosted sign-in pages and an admin panel.

| Part        | What it is                                      |
| ----------- | ----------------------------------------------- |
| API (Go)    | The provider, the account API and the admin API |
| `web/id`    | Sign-in pages and each person's own account     |
| `web/admin` | The admin panel                                 |
| `web/docs`  | The API documentation, in English and Russian   |

## Features

- **OAuth 2.0:** authorization code with PKCE (always), PAR, device grant,
  client credentials, refresh rotation with reuse detection, token exchange
  (RFC 8693), dynamic registration, introspection (RFC 9701) and revocation.
- **OpenID Connect:** ID tokens (RS256, PS256, ES256), userinfo, discovery,
  RP-initiated and back-channel logout.
- **Client profiles:** web, SPA, mobile, desktop and server, each limited to
  what it may use (`docs/clients.md`). An application is made from its
  kind, a name and a callback URL; the server decides the rest. A server
  signs with a key the admin panel makes for it, or uses a client secret;
  browser apps are held to their allowed origins.
- **Ready-made setup:** each application's Connect tab gives its endpoints,
  configuration and a quickstart made from its own settings (Spring Boot,
  Go, Python, JavaScript, SvelteKit, React Native, Expo, as its kind fits);
  each API's Token validation tab shows how to check its tokens.
- **Signing in:** login flows of on/off switches, emailed codes (the
  default; a new address signs up by its code), passwords instead,
  phone numbers (a code by Telegram or WhatsApp, the person's pick, from
  the countries the panel allows; accounts may have a number and no
  address), a username made from the address (shown, never signed in
  with), passkeys, social providers (Google, Apple, Yandex, VK, any OIDC)
  and enterprise SSO (OIDC, SAML 2.0).
- **Two-step verification:** authenticator apps and passkeys, optional or
  required per flow.
- **Administration:** applications, APIs and scopes, users and roles, an
  activity log, languages, and roles for administrators.
- **Hardened:** sealed secrets, throttled (never locked) sign-in, strict
  redirect matching, guarded outbound calls, CSP and security headers.

## How it fits together

```mermaid
flowchart LR
    browser([Browser])
    app([Your application])

    subgraph ID
        id["web/id<br/>sign-in & account"]
        admin["web/admin<br/>admin panel"]
        api["API (Go)<br/>:8080"]
    end

    db[(PostgreSQL)]
    redis[(Redis, optional)]
    idp([Social & SSO providers])

    browser --> id
    browser --> admin
    app -- "/oauth2/token, /oauth2/userinfo" --> id
    id -- "/oauth2, /.well-known, /api/v1/account, /webhooks" --> api
    admin -- "/api/v1/admin" --> api
    api --> db
    api --> redis
    api -- "guarded client" --> idp
```

Each app is a SvelteKit server that renders its pages and passes the API's
paths on to it, so every origin is an app's and the API is never exposed.
Postgres holds everything; Redis is a cache and can be left out.

## How a sign-in works

The authorization code flow with PKCE, which every client uses:

```mermaid
sequenceDiagram
    autonumber
    participant U as Person
    participant A as Application
    participant V as ID
    U->>A: Open the application
    A->>V: /oauth2/authorize (client_id, redirect_uri, scope, state, code_challenge)
    V->>U: Sign-in page (address, password or passkey, two-step, consent)
    U->>V: Signs in
    V->>A: Redirect to redirect_uri with code and state
    A->>V: /oauth2/token (code, code_verifier, client authentication)
    V->>A: access_token, id_token, refresh_token
    A->>V: /oauth2/userinfo (access_token)
    V->>A: The person's claims
    Note over A,V: Later: /oauth2/token with the refresh_token rotates it.
```

- The **access token** is a signed JWT for an API (its `aud`), carrying the
  granted scopes and, where asked for, the person's roles.
- The **ID token** says who signed in and how (`amr`, `auth_time`).
- A **refresh token** is single-use: each refresh returns a new one, and a
  reused one revokes its family.
- Machines use `client_credentials` with `private_key_jwt`; TVs and command
  lines use the device grant.

## Quick start

Needs Go 1.27.4+, PostgreSQL 14+, [Bun](https://bun.sh), Node.js 24+ and,
optionally, Redis 6.2+.

```sh
make setup         # .env.dev with a secret key, the database, dependencies
make start-local   # the API and the apps, with hot reload; sign-in codes are 000000
```

| Open                  | What                                    |
| --------------------- | --------------------------------------- |
| http://localhost:5174 | The admin panel: create the first admin |
| http://localhost:5173 | Sign-in pages and the account           |
| http://localhost:5175 | The API documentation                   |

On a server, `docker-compose.yml` runs the API and both apps on the host's
network, beside your own Postgres, Redis and nginx (`DEPLOY.md`). `make` lists every target.

## Docs and endpoints

| Where                                  | What                                                                   |
| -------------------------------------- | ---------------------------------------------------------------------- |
| `/.well-known/openid-configuration`    | Discovery: every endpoint and what it supports                         |
| `/.well-known/jwks.json`               | The public signing keys                                                |
| `web/docs` (`make start-local`, :5175) | Tokens, sessions, registration, roles and every endpoint, in en and ru |
| `docs/clients.md`                      | Integrating each kind of application                                   |
| `examples/`                            | Go, Spring Boot, SvelteKit, Flutter, Expo apps                         |
| `docs/threat-model.md`                 | What is protected, and how                                             |
| `docs/adr/`                            | Why things are the way they are                                        |
| `DEPLOY.md`                            | A server, from DNS to backups                                          |

The provider's endpoints, on the id origin:

| Endpoint                       | Does                                       |
| ------------------------------ | ------------------------------------------ |
| `/oauth2/authorize`            | Starts a sign-in                           |
| `/oauth2/par`                  | Pushes an authorization request (RFC 9126) |
| `/oauth2/token`                | Issues and refreshes tokens                |
| `/oauth2/device_authorization` | Starts a device sign-in (RFC 8628)         |
| `/oauth2/userinfo`             | The signed-in person's claims              |
| `/oauth2/introspect`           | Whether a token is active (RFC 7662)       |
| `/oauth2/revoke`               | Revokes a token (RFC 7009)                 |
| `/oauth2/register`             | Registers a client (RFC 7591)              |
| `/oauth2/logout`               | Signs out (RP-initiated logout)            |

Errors from the account and admin APIs are problem details (RFC 9457); the
OAuth endpoints answer with RFC 6749's `error`.

## Configuration

Settings are environment variables, read from a profile's file
(`ID_ENV_FILE`; the make targets pick it): `.env.dev` on a developer's
machine, `.env.prod` on the server, both written by `scripts/env.sh` from
`.env.example`, which documents each setting.

| Profile                         | Where                    | Settings    | Mode                                                   |
| ------------------------------- | ------------------------ | ----------- | ------------------------------------------------------ |
| `make start-local` (`make dev`) | this machine, hot reload | `.env.dev`  | development: every sign-in code is `000000`, none sent |
| `make start-dev`                | this machine, Docker     | `.env.dev`  | development                                            |
| `make start-prod`               | the server, Docker       | `.env.prod` | production: everything as it is                        |

Development mode (`ID_ENV=development`) is refused unless every address is
on this machine. The essentials:

| Variable             | Purpose                                                          |
| -------------------- | ---------------------------------------------------------------- |
| `ID_SECRET_KEY`      | Seals keys and secrets at rest. **Back it up.**                  |
| `ID_DB_DSN`          | PostgreSQL                                                       |
| `ID_ISSUER`          | The id app's public URL, the issuer                              |
| `ID_ADMIN_URL`       | The admin panel's public URL                                     |
| `ID_REDIS_HOST`      | Redis; empty runs without (`ID_REDIS_TLS` for managed ones)      |
| `ID_METRICS_ADDR`    | Prometheus's `/metrics`, on a listener of its own; empty is off  |
| `ID_TRUSTED_PROXIES` | The apps' servers, the only callers trusted to say who calls     |
| `ID_PASSKEY_RP_ID`   | The domain passkeys belong to; set it once, before the first one |
| `ID_ORGANIZATION_*`  | Your company: name, support contacts, terms, privacy, time zone  |
| `ID_SMTP_*`          | The mail server, and the sender address                          |
| `ID_TELEGRAM_*`      | Telegram Gateway, for sign-in codes sent to phones               |
| `ID_WHATSAPP_*`      | The WhatsApp Cloud API, likewise                                 |

Your company's details, mail server and phone channels are applied at every
start until an administrator saves them in the admin panel (Settings, Mail,
Phone); from then on the admin panel's values stand. People only ever see your
company's name: the project has none of its own to show.

## Development

| Command                 | Does                                               |
| ----------------------- | -------------------------------------------------- |
| `make start-local`      | Everything, with hot reload; logs in `.logs/`      |
| `make check`            | Lint, type-check and unit tests, Go and the apps   |
| `make test-integration` | The live tests against Postgres (and Redis if set) |
| `make fmt`              | Formats everything                                 |
| `make migrate-new`      | A new migration (`name=add_x`)                     |
| `make db-reset`         | A fresh local database (asks first)                |

```
cmd/id/            the binary: serve, migrate, admin create, keys reseal
internal/
  model/           the concepts and their rules
  store/           every query; database, cache, mail, signing, outbound
  authreq/         the authorization request every part shares
  signin/          the sign-in use cases
  oauth/           the token protocol
  oidc/            OpenID Connect on top of it
  federation/      social and enterprise sign-in
  admin/           the panel's use cases
  crypto/          jose, totp, recovery; brand and config sit beside them
  http/            the routes and one package per subject
  app/             builds and runs it all
i18n/              the text that ships: sign-in pages in en, ru, ky; the admin API in en
web/id, web/admin  the two apps
web/docs           the API documentation, prerendered (en, ru)
tests/integration/   the whole server over HTTP
```

## Third-party assets

- **Fonts:** Fira Sans for text and Fira Code for code in every app, from
  @fontsource 5.3 under the SIL Open Font License 1.1 (`OFL.txt` beside
  them): Fira Sans in Regular, Medium and SemiBold, Fira Code as one
  variable file per alphabet. Type is set by roles (`--font-heading-xl`
  24/32 to `--font-heading-xs` 12/16, semibold; `--font-body` 14/20 and
  `--font-body-sm` 12/16, regular).
- **Design system (admin):** the Atlassian Design System's tokens from
  `@atlaskit/tokens` 20.15.0 and its components' specs, Apache License 2.0
  (`ads.css` and `ADS-LICENSE` in `web/admin/src/lib/styles`; `web/id`
  and `web/docs` use the same tokens). Tokens and specs only: no Atlassian logos,
  fonts or code.
- **Icons:** [Remix Icon](https://remixicon.com) 4.8.0, Apache License 2.0;
  provider marks remain their owners' trademarks.
- **Logo:** the Avtotet wordmark (`app-logo.svg`) in each app's
  `src/lib/assets`, drawn by its `BrandLogo` component in the text colour.
  The app mark (`favicon.svg`, in the brand blue) is only the browser's
  icon. The API's and the panel's default organisation logo is a
  placeholder "V".
