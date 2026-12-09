# Integrating a client

Every application is registered with one of five profiles (ADR 0005). The
profile decides what the application may use, and the server holds it to
that whatever else is edited. This guide is the path for each.

Making one takes its kind, a name and, for one that signs people in, a
callback URL (ADR 0013): the server gives it its profile's grants, scopes,
lifetimes and way of proving itself (`model.NewApplication`). The admin panel
then shows what to copy: its client ID, a secret (once) or a key file to
download, the issuer and discovery URL. Through the admin API it is
`POST /api/v1/admin/applications` with `profile`, `name` and
`redirect_uris`; an update (`PATCH`) changes what it names and keeps the
rest. No API is needed to sign people in.

The server's addresses come from its discovery document,
`<issuer>/.well-known/openid-configuration`. Below, `ISSUER` is the
issuer (the sign-in app's address), and every endpoint is named as
discovery names it:

| Endpoint      | Path                           |
| ------------- | ------------------------------ |
| authorization | `/oauth2/authorize`            |
| token         | `/oauth2/token`                |
| PAR           | `/oauth2/par`                  |
| device        | `/oauth2/device_authorization` |
| userinfo      | `/oauth2/userinfo`             |
| revocation    | `/oauth2/revoke`               |
| introspection | `/oauth2/introspect`           |
| logout        | `/oauth2/logout`               |
| keys          | `/.well-known/jwks.json`       |

PKCE is always `S256`, for every client. A code is single-use, and a refresh
token is rotated on each use. A token for an API is asked for with
`resource=<the API's identifier>` (RFC 8707), at the authorization, PAR,
token or device endpoint: one per request, and its `aud` is exactly that.

## Quickstarts

The admin panel writes working code for each application and API from what is
registered: its issuer, client ID, redirect URI, scopes and the API it
calls. A secret is never in it; the code reads `CLIENT_SECRET` from the
environment.

`examples/` has the web guides for Go, Spring Boot and SvelteKit filled out
into whole apps, each signing people in and serving an API that takes this
server's tokens, and Flutter and Expo mobile apps that sign in through the
system browser and call those APIs, with a script that registers them all
and one that checks the APIs (`examples/README.md`).

| Kind                    | Languages                                                                              | Where                      |
| ----------------------- | -------------------------------------------------------------------------------------- | -------------------------- |
| Web (`web`)             | Spring Boot, Go, Python, JavaScript, SvelteKit                                         | The application's Connect  |
| Single-page app (`spa`) | JavaScript, SvelteKit (oidc-client-ts)                                                 | The application's Connect  |
| Mobile app (`native`)   | React Native, Expo                                                                     | The application's Connect  |
| Desktop (`desktop`)     | Go, Python, JavaScript (a loopback redirect)                                           | The application's Connect  |
| Server (`machine`)      | With a secret: Spring Boot, Go, Python, JavaScript, SvelteKit; with its key, the steps | The application's Connect  |
| An API checking tokens  | Spring Boot, Go, Python, JavaScript, SvelteKit                                         | The API's Token validation |

A user's sign-in asks for the API's scopes beside its own, and a server
names them in `scope`: only an API's default scopes come unasked.

Every access token is a bearer token (ADR 0014): an API takes it as
`Authorization: Bearer <token>` and checks it as below.

What the guides do not cover yet:

- An application allowed several APIs gets a guide for the first; the
  others are asked for the same way, by their identifier and scopes.
- React Native and Expo are checked by type (against react-native-app-auth
  9, expo-auth-session 58 and React Native 0.88), but not run on a device
  or simulator:
  try the sign-in on each platform before release.
- The Spring Boot guides send token requests over HTTP/1.1: on plain http
  the JDK client first asks to upgrade to HTTP/2, which the development
  sign-in server (`make dev`) never answers.

## Signing a client assertion (`private_key_jwt`)

A web or machine client that authenticates with its own key sends, with any
request to the token, PAR, revocation, introspection or device endpoint:

```
client_assertion_type=urn:ietf:params:oauth:client-assertion-type:jwt-bearer
client_assertion=<JWT>
```

The JWT is signed with ES256, PS256 or RS256 (RSA keys 2048 to 4096 bits),
by a key whose public half the application registered, inline or at its
`jwks_uri`. Its claims:

| Claim        | Value                                                   |
| ------------ | ------------------------------------------------------- |
| `iss`, `sub` | the client_id                                           |
| `aud`        | `ISSUER` (the token endpoint's address is accepted too) |
| `exp`        | at most five minutes ahead                              |
| `jti`        | unique: an assertion is accepted once                   |
| `iat`        | optional                                                |

Sign a fresh one for each request. A key with a `kid` in its header is
looked up by it; a new key published at `jwks_uri` is picked up the first
time a token names it (at most one refetch a minute).

## Who signed in: `profile`, `email`, `phone`

The ID token and userinfo say who the user is, as far as the scopes asked
for allow:

| Scope     | Claims                                                    |
| --------- | --------------------------------------------------------- |
| `profile` | `name`, `given_name`, `family_name`, `preferred_username` |
| `email`   | `email`, `email_verified`                                 |
| `phone`   | `phone_number` (E.164), `phone_number_verified`           |

A user may have an address, a number, or both: one who signed up with a
phone number has no `email` claim at all, rather than an empty one. Key
users on `sub`, never on an address or number. `preferred_username` is a
unique handle made from the address at sign-up (`ada.lovelace`, or
`ada.lovelace4821` where that was taken; `user` and digits for a number
alone): show it, but never key on it, as an administrator may change it.

## Web application (BFF): `web`

A server-side application that keeps its tokens on the server and gives the
browser a cookie of its own.

- **Register:**
  - profile `web`;
  - `private_key_jwt` with its public keys (or `client_secret_basic` while
    it migrates);
  - grant `authorization_code`, and `refresh_token` if it keeps users
    signed in;
  - its exact `https` redirect URI;
  - a `backchannel_logout_uri`, to hear when a session ends.
- **Push the request (PAR), as recommended:**
  `POST /oauth2/par`, authenticated as the client, with:
  - `response_type=code`, `client_id`, `redirect_uri`;
  - `scope=openid …`, `state`, `nonce`;
  - `code_challenge`, `code_challenge_method=S256`.

  The answer is a `request_uri`.

- **Send the browser** to `/oauth2/authorize?client_id=…&request_uri=…`.
- **Exchange the code:** `POST /oauth2/token` with:
  - `grant_type=authorization_code`, `code`, `redirect_uri`;
  - `code_verifier`, and the client's authentication.
- **Keep the tokens on the server.** The browser never sees them.

```mermaid
sequenceDiagram
    participant B as Browser
    participant W as Web app (server)
    participant V as ID
    W->>V: POST /oauth2/par (assertion, PKCE challenge)
    V-->>W: request_uri
    W->>B: 302 /oauth2/authorize?request_uri=…
    B->>V: sign in, consent
    V-->>B: 302 redirect_uri?code=…&state=…&iss=…
    B->>W: code
    W->>V: POST /oauth2/token (code, verifier, assertion)
    V-->>W: access, ID and refresh tokens
    W-->>B: its own session cookie
```

## Single-page app: `spa`

A browser application with no backend. It has no credential.

- **Register:**
  - profile `spa`;
  - grant `authorization_code`, and `refresh_token` if it keeps users
    signed in;
  - its exact `https` redirect URI.
- **Send the browser** to `/oauth2/authorize` with:
  - `response_type=code`, `client_id`, `redirect_uri`;
  - `scope`, `state`, `nonce`;
  - `code_challenge`, `code_challenge_method=S256`.
- **Exchange the code** at `/oauth2/token`, from the page (CORS is open on
  the provider's endpoints), with `client_id`, `code`, `redirect_uri` and
  `code_verifier`.
- **Use the tokens:** send each API request with
  `Authorization: Bearer <token>`. They are bearer tokens: keep them out of
  reach of scripts you do not trust, and refresh rather than keep long-lived
  ones (each refresh token is used once).

```mermaid
sequenceDiagram
    participant S as SPA (browser)
    participant V as ID
    participant A as API
    S->>V: /oauth2/authorize (PKCE)
    V-->>S: redirect with code
    S->>V: POST /oauth2/token (code, verifier)
    V-->>S: tokens
    S->>A: Authorization: Bearer <token>
```

## Mobile app: `native`

An iOS or Android app. It has no credential, and signs in through the system
browser (`ASWebAuthenticationSession`, Custom Tabs), never an embedded web
view (RFC 8252).

- **Register:**
  - profile `native`;
  - a claimed `https` redirect (Universal Links or App Links), or a
    private-use scheme such as `com.example.app:/callback`;
  - Expo Go's `exp://` only while in development, with "Allow development
    redirects" on.
- **Sign in:** as the SPA does, through the system browser, with PKCE; the
  sign-in library exchanges the code.
- **Keep the tokens** in the platform's keychain or keystore.
- **Passkeys:** passkeys made on the sign-in pages work in the system
  browser as they are. For the app to offer them too, list its iOS app IDs
  (`TEAMID.bundle.id`) and Android packages with their signing certificates'
  SHA-256 fingerprints on the application (Redirects). The sign-in origin
  then publishes them (`apple-app-site-association`, `webcredentials`;
  `assetlinks.json`, `get_login_creds`), and the app declares the
  associated domain on its side.

```mermaid
sequenceDiagram
    participant M as Mobile app
    participant SB as System browser
    participant V as ID
    M->>SB: open /oauth2/authorize (PKCE)
    SB->>V: sign in
    V-->>SB: redirect to the claimed link or scheme
    SB-->>M: code
    M->>V: POST /oauth2/token (code, verifier)
    V-->>M: tokens
```

### The person's own account, from the app

An app can show and change the signed-in person's account through ID's
Account API (`urn:id:account-api`, a system API under APIs): allow the
application its `account.read` (and `account.write`) scopes, ask for
`resource=urn:id:account-api` with them, and call `ISSUER/api/v1/account`
with the access token as `Authorization: Bearer`.

| Call                                    | Scope           | What                                                                                                       |
| --------------------------------------- | --------------- | ---------------------------------------------------------------------------------------------------------- |
| `GET /me`                               | `account.read`  | the profile                                                                                                |
| `PATCH /me`                             | `account.write` | the name                                                                                                   |
| `POST /password`                        | `account.write` | a new password, given the current one; ends every session and token of the account, the app's own included |
| `DELETE /me`                            | `account.write` | deletes the account, given `current_password`                                                              |
| `GET /sessions`, `DELETE /sessions/:id` | read / write    | the person's browser sessions                                                                              |
| `GET`/`DELETE /connected-applications…` | read / write    | applications holding a refresh token for them                                                              |

Moving the account to another address, two-step settings, consent and terms
are the person's own browser's only: a token is refused. A password reset
is begun without a token, `POST /api/v1/account/forgot-password` with
`{"email"}`, which answers the same whether or not the address has an
account.

When a refresh is refused with `invalid_grant`, its `error_description`
is `the account is blocked` if an administrator blocked the person: the
token's holder has proved whose account it is, so the app may say so rather
than only ask for a sign-in that will be refused.

## Desktop app, command line or TV: `desktop`

No credential. Choose one of two ways.

- **With a browser on the same machine:**
  - register `http://127.0.0.1/callback` or `http://[::1]/callback`. Never
    `localhost`: a resolver may point it elsewhere (RFC 8252 §8.3).
  - Listen on any free port, and send `redirect_uri=http://127.0.0.1:<port>/callback`.
    It matches on any port, and in nothing else.
  - Sign in as the SPA does, with PKCE.
- **Without one (a TV, a terminal):** the device grant.
  - `POST /oauth2/device_authorization` with `client_id` and `scope`.
  - Show the person the `user_code` and `verification_uri`.
  - Poll `/oauth2/token` with
    `grant_type=urn:ietf:params:oauth:grant-type:device_code` and the
    `device_code`, every `interval` seconds, until the person allows it.

```mermaid
sequenceDiagram
    participant D as Device
    participant P as Person's phone
    participant V as ID
    D->>V: POST /oauth2/device_authorization
    V-->>D: device_code, user_code, verification_uri
    D-->>P: "go to … and enter ABCD-EFGH"
    P->>V: sign in, enter the code, allow
    loop every interval
        D->>V: POST /oauth2/token (device_code)
    end
    V-->>D: tokens
```

## Server, service or agent: `machine`

A backend calling APIs as itself, with no user: your payment or admin
service, a job, an agent (ADR 0012, 0013).

- **Register:** profile `machine` ("Server or service" in the admin panel) and
  a name. The admin panel makes an ES256 key pair in the browser, registers its
  public half and has you download the private half as a file: the server
  never sees it. Then give it the APIs it calls and their scopes (API
  access).
- **Get a token, call the API:** it signs a short JWT with its key
  (`private_key_jwt`: `iss` and `sub` its client ID, `aud` the issuer, a
  fresh `jti`), posts it with `grant_type=client_credentials`, one
  `resource` (RFC 8707) to the token endpoint, and calls the API with
  `Authorization: Bearer <token>`. Its Connect tab lists
  these steps with its own client ID and API. The token lives fifteen
  minutes at most and there is no refresh token: ask again as it runs out.
- **Keys:** under Credentials, **Generate a new key** replaces its keys with
  a new pair, or paste its public key (PEM, JWK, JWK Set) or `jwks_uri`.
  The keys before stop working at once, and the change is in its Activity.
- **Or a client secret:** under Credentials, "Client secret" makes one,
  shown once. Through
  the admin API, send `"token_auth_method": "client_secret_basic"`. Its
  Connect tab then gives the configuration as a `.env` block and examples
  in each language:

  ```sh
  ACCESS_TOKEN=$(curl -s -u "$CLIENT_ID:$CLIENT_SECRET" \
    -d grant_type=client_credentials -d resource="$API_RESOURCE" \
    "$TOKEN_ENDPOINT" | jq -r .access_token)
  curl -H "Authorization: Bearer $ACCESS_TOKEN" https://payments.example.com/…
  ```

  Rotating it can let the old one keep working for an hour, a day or a
  week, and **Stop the old secret now** ends that early. A secret stays on
  the server: sent from a browser (with an `Origin`), it is refused.

- **The admin API's own client, `admin-cli`, is one of these.** It is made
  with no key: generate or register one, and give it admin API scopes.
  Tokens come from the issuer (the sign-in app's address); the admin API
  answers on the admin panel's, at `/api/v1/admin`.

```mermaid
sequenceDiagram
    participant S as Server
    participant V as ID
    participant A as API
    S->>V: POST /oauth2/token (client_credentials, resource; signed assertion)
    V-->>S: access token for that API (15 minutes)
    S->>A: Authorization: Bearer <token>
```

## Browser apps and allowed origins

A browser app (`web` or `spa`) is held to its **allowed origins**: a
request to the token, PAR, revocation or introspection endpoint that
carries an `Origin` must come from one of them. Left empty, they are its
redirect URIs' origins, so an SPA sent back to
`https://shop.example.com/callback` works from `https://shop.example.com`
and nowhere else, not a sibling subdomain or a sandboxed frame. List them
under Settings, Redirects, as `https://host[:port]` (no wildcards; `http`
only on localhost) when the app runs somewhere else too. A mobile or
desktop app is held to them only when it lists some. Server-side code sends
no `Origin` and is not affected.

## Acting for a user: token exchange (RFC 8693)

A service handed a user's token (say, an API called by the user's SPA) may
trade it for a token to another API, acting for the same user. It may only
when an administrator has added a rule on that API (APIs → the API →
Applications → Token exchange) naming the service, the application whose
tokens it is handed, and the scopes it may carry.

- **The service** is a web or machine application (it must authenticate).
- **Exchange:** `POST /oauth2/token`, authenticated as the service, with:
  - `grant_type=urn:ietf:params:oauth:grant-type:token-exchange`;
  - `subject_token=<the token it was handed>` and
    `subject_token_type=urn:ietf:params:oauth:token-type:access_token`
    (or `…:id_token`, which carries no scope);
  - `resource=<the other API's identifier>`, and optionally `scope`;
  - optionally `actor_token` (`…:access_token`): a token the service got for
    itself, which must agree with how it authenticated.
- **The answer** is an access token (`issued_token_type` says so), never a
  refresh token. Its `sub` is the user; `act.sub` is the service, with the
  actor before it nested inside (at most three); its scope is what the
  handed token held and the rule allows, of the other API's scopes with the
  same names; it expires no later than the handed token, and ends when that
  token, its session or its family is revoked. An exchanged token may be
  exchanged again by a service a rule allows to act for this one.

```mermaid
sequenceDiagram
    participant S as SPA
    participant A as Orders API
    participant V as ID
    participant R as Reports API
    S->>A: Authorization: Bearer <Ada's token>
    A->>V: POST /oauth2/token (token-exchange, subject_token, resource=Reports)
    V-->>A: token for Reports: sub Ada, act {sub: Orders API's client}
    A->>R: Authorization: Bearer <exchanged token>
```

## Checking a token at an API

An API (a resource server) is registered under APIs with an identifier, its
`resource`. It takes a token one of two ways.

|            | Local JWT check                                                                   | Introspection                                                                   |
| ---------- | --------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| Speed      | No call: the keys are cached                                                      | One call per token (cache it briefly)                                           |
| Revocation | Not seen until the token expires (an hour at most; fifteen minutes for a machine) | Seen at once: a revoked token, ended session or family, turned-off user         |
| Needs      | The JWKS                                                                          | A confidential client of the API's own, listed for it under Token introspection |

**Locally**, check every one of these, and refuse the token if any fails:

1. The JWT's header: `typ` is `at+jwt` (RFC 9068; an ID token is `JWT` and
   is never an access token), `alg` is the one the API is set to sign with
   (RS256 unless changed), never `none`.
2. The signature, by the key named by `kid` in `ISSUER/.well-known/jwks.json`.
   Fetch the set again only for a `kid` you do not hold, at most once a minute.
3. `iss` is exactly `ISSUER`.
4. `aud` holds the API's own identifier.
5. `exp` is in the future (allow a minute of clock skew at most), and `iat`
   is not in it.
6. `scope` holds what the route needs.
7. A token with `act` is one service acting for `sub` (token exchange):
   `act.sub` is the client acting, and any `act` nested inside it the ones
   before. Decide whether the route allows a delegated call.

**By introspection**, `POST ISSUER/oauth2/introspect` with `token=<the
token>`, authenticated as the API's listed client. The answer is
`{"active": false}` for anything not live, or `active: true` with the
token's claims: check `aud`, `scope` and `act` as above. Send `Accept: application/token-introspection+jwt` to have
the answer signed (RFC 9701): a JWT with `typ` `token-introspection+jwt`,
`iss` the issuer, `aud` your client id, and the answer under
`token_introspection`, verified with the same keys.

## Logging out

- **From the application:** send the browser to `/oauth2/logout` with
  `id_token_hint` and a registered `post_logout_redirect_uri`. Without the
  hint, the person is asked first. Optionally:
  - `logout_hint`: the user's subject or email. A browser signed in as
    anyone else is signed out of nothing, and not asked.
  - `ui_locales`: the languages, most wanted first and space-separated, for
    the pages that ask and that say the person is signed out (behind a
    language the person picked themselves).
- **Being told:** an application with a `backchannel_logout_uri` gets a
  logout token, server to server, when a session it signed someone in
  through ends (OpenID Connect Back-Channel Logout): signed out, ended by
  an administrator, a password changed or reset, the user turned off or
  deleted. Answer 200 (or 204). Anything but a 4xx is tried again, waiting
  longer each time, for a day, so the endpoint may be down for a while
  without missing one; the same notice may, rarely, come twice. A session
  that simply expires sends none (ADR 0008). The panel shows each notice
  under the application's Logouts tab.
