---
title: Getting a token
description: Every way to get an access token — for a person with the authorization code flow and PKCE, for a service with client credentials, for a device, by refresh and by exchange.
section: auth
order: 1
icon: ri-key-2-line
---

Tokens come from the provider, on the sign-in app's address (the issuer). Which grant you use depends on who the token is for:

| The token is for…                      | Grant                                                         | Application profile               |
| -------------------------------------- | ------------------------------------------------------------- | --------------------------------- |
| A person, in a browser or a mobile app | [Authorization code with PKCE](#authorization-code-with-pkce) | `web`, `spa`, `native`, `desktop` |
| A person, on a TV or a command line    | [Device authorization](#device-authorization)                 | `desktop`                         |
| A service, acting as itself            | [Client credentials](#client-credentials)                     | `machine`                         |
| The same person, later                 | [Refresh token](#refreshing-a-token)                          | Any with `refresh_token`          |
| The same person, at another API        | [Token exchange](#token-exchange)                             | `web`, `machine`                  |

Every token answer has the same shape:

```json
{
	"access_token": "eyJhbGciOiJSUzI1NiIsImtpZCI6…",
	"token_type": "Bearer",
	"expires_in": 3600,
	"refresh_token": "Xq2…",
	"id_token": "eyJhbGciOiJSUzI1NiIs…",
	"scope": "openid profile email orders:read"
}
```

`refresh_token` comes only with `offline_access` for an application that may refresh; `id_token` only with `openid`.

## Before you start

An application is registered in the admin panel (Applications → Create) or through the admin API ([Registration](/en/registration#applications)). From it you need:

- its **client ID**;
- its **redirect URI**, exactly as registered;
- for a `web` or `machine` application, its **client secret** or **private key**;
- for a token to call an API, that API's **identifier** (its `resource`) and the scopes the application is allowed.

## Authorization code with PKCE

The way every application signs a person in. **PKCE with `S256` is required of every client**, confidential ones too.

### 1. Make a verifier and its challenge

```bash
CODE_VERIFIER=$(openssl rand -base64 48 | tr -d '=+/' | cut -c1-64)
CODE_CHALLENGE=$(printf '%s' "$CODE_VERIFIER" | openssl dgst -sha256 -binary | openssl base64 | tr '+/' '-_' | tr -d '=')
STATE=$(openssl rand -hex 16)
NONCE=$(openssl rand -hex 16)
```

```ts
// In a browser or Node 20+
const bytes = crypto.getRandomValues(new Uint8Array(32));
const verifier = btoa(String.fromCharCode(...bytes)).replace(
	/[+/=]/g,
	(c) => ({ '+': '-', '/': '_', '=': '' })[c]!
);
const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(verifier));
const challenge = btoa(String.fromCharCode(...new Uint8Array(digest)))
	.replace(/\+/g, '-')
	.replace(/\//g, '_')
	.replace(/=+$/, '');
```

Keep the verifier, `state` and `nonce` where the callback can find them (the server-side session, or `sessionStorage` in an SPA).

### 2. Send the browser to the authorization endpoint

```http
GET https://id.example.com/oauth2/authorize
  ?response_type=code
  &client_id=shop-web
  &redirect_uri=https%3A%2F%2Fshop.example.com%2Fcallback
  &scope=openid%20profile%20email%20offline_access%20orders%3Aread
  &resource=https%3A%2F%2Forders.example.com
  &state=…&nonce=…
  &code_challenge=…&code_challenge_method=S256
```

| Parameter               | Required      | What                                                                                                            |
| ----------------------- | ------------- | --------------------------------------------------------------------------------------------------------------- |
| `response_type`         | yes           | `code`                                                                                                          |
| `client_id`             | yes           | The application's client ID                                                                                     |
| `redirect_uri`          | yes           | Exactly one of the registered URIs. A desktop app's `http://127.0.0.1` matches any port                         |
| `scope`                 | yes           | Space-separated. `openid` for an ID token, `offline_access` for a refresh token, `roles` for the person's roles |
| `state`                 | yes           | Random; compare it when the browser comes back                                                                  |
| `code_challenge`        | yes           | The verifier's SHA-256, base64url                                                                               |
| `code_challenge_method` | yes           | `S256`                                                                                                          |
| `nonce`                 | with `openid` | Random; the ID token carries it back                                                                            |
| `resource`              | no            | One API's identifier (RFC 8707). Without it, the access token is for the application itself                     |
| `prompt`                | no            | `login` to ask again, `none` to fail rather than show a page, `consent`                                         |
| `login_hint`            | no            | An address to fill in                                                                                           |
| `ui_locales`            | no            | `en`, `ru`, … for the pages' language                                                                           |
| `max_age`               | no            | Seconds since the last sign-in before asking again                                                              |

The person signs in on the sign-in pages (with whatever the application's login flow asks for), agrees if consent is needed, and comes back:

```http
HTTP/1.1 302 Found
Location: https://shop.example.com/callback?code=Sp1…&state=…&iss=https%3A%2F%2Fid.example.com
```

Check that `state` is yours and `iss` is the issuer. A refusal comes back as `?error=access_denied&state=…`.

> [!NOTE]
> A `request` object or a `registration` parameter is refused, never ignored. Push the request instead (next section) to keep its parameters off the address bar.

### Optional: push the request first (PAR)

A `web` application should push its request from its server (RFC 9126), authenticated, and send the browser with a handle only:

```bash
curl -s https://id.example.com/oauth2/par \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d response_type=code -d redirect_uri="$REDIRECT_URI" \
  -d scope="openid profile email" -d state="$STATE" -d nonce="$NONCE" \
  -d code_challenge="$CODE_CHALLENGE" -d code_challenge_method=S256
```

```json
{ "request_uri": "urn:ietf:params:oauth:request_uri:6eS…", "expires_in": 90 }
```

Then send the browser to `/oauth2/authorize?client_id=…&request_uri=…`. An application can be made to require this (`require_pushed_authorization_requests`).

### 3. Exchange the code

Within two minutes, at the token endpoint. A code is used once: a second use revokes what the first issued.

```bash
# A web application with a client secret
curl -s https://id.example.com/oauth2/token \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d grant_type=authorization_code \
  -d code="$CODE" \
  -d redirect_uri="$REDIRECT_URI" \
  -d code_verifier="$CODE_VERIFIER"
```

```bash
# An SPA, a mobile or a desktop app: no secret, only its client_id
curl -s https://id.example.com/oauth2/token \
  -d grant_type=authorization_code -d client_id="$CLIENT_ID" \
  -d code="$CODE" -d redirect_uri="$REDIRECT_URI" -d code_verifier="$CODE_VERIFIER"
```

Check the ID token before trusting it: its signature (by the JWKS), `iss`, `aud` (your client ID), `exp`, and that `nonce` is yours.

> [!TIP]
> A browser application (an SPA) calls the token endpoint from the page: CORS is open on the provider's endpoints. Its request must come from one of the application's **allowed origins** — by default, its redirect URIs' origins.

## Client credentials

A service with no person behind it — a backend job, a payment service, an agent — gets a token as itself. Only `machine` applications may, and they get **no refresh token** and tokens of **at most 15 minutes, for exactly one API**: ask again as one runs out.

### With a client secret

```bash
curl -s https://id.example.com/oauth2/token \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d grant_type=client_credentials \
  -d resource=https://orders.example.com \
  -d scope="orders:read orders:write"
```

```json
{
	"access_token": "eyJ…",
	"token_type": "Bearer",
	"expires_in": 900,
	"scope": "orders:read orders:write"
}
```

Without `scope`, the token carries the API's default scopes the application is allowed. A secret is refused if sent from a browser (a request with an `Origin`).

### With a private key (`private_key_jwt`)

The default for a machine: the admin panel makes its key pair and you keep the private half. For each request, sign a fresh JWT:

| Claim        | Value                                   |
| ------------ | --------------------------------------- |
| `iss`, `sub` | The client ID                           |
| `aud`        | The issuer, `https://id.example.com`    |
| `exp`        | At most five minutes ahead              |
| `jti`        | Unique: each assertion is accepted once |
| `iat`        | Optional                                |

Signed with ES256, PS256 or RS256 (RSA keys of 2048 to 4096 bits), with the key's `kid` in the header. Then:

```bash
curl -s https://id.example.com/oauth2/token \
  -d grant_type=client_credentials \
  -d resource=urn:id:admin-api \
  -d client_assertion_type=urn:ietf:params:oauth:client-assertion-type:jwt-bearer \
  -d client_assertion="$ASSERTION"
```

```go
// Go, with github.com/golang-jwt/jwt/v5
claims := jwt.MapClaims{
	"iss": clientID, "sub": clientID, "aud": issuer,
	"exp": time.Now().Add(time.Minute).Unix(), "iat": time.Now().Unix(),
	"jti": uuid.NewString(),
}
token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
token.Header["kid"] = keyID
assertion, err := token.SignedString(privateKey)
```

A request authenticates one way only: a secret _or_ an assertion, never both.

## Device authorization

For a TV or a terminal with no browser (RFC 8628). The application is a `desktop` one.

```bash
curl -s https://id.example.com/oauth2/device_authorization \
  -d client_id="$CLIENT_ID" -d scope="openid profile offline_access"
```

```json
{
	"device_code": "GmRhm…",
	"user_code": "WDJB-MJHT",
	"verification_uri": "https://id.example.com/device",
	"verification_uri_complete": "https://id.example.com/device?user_code=WDJB-MJHT",
	"expires_in": 300,
	"interval": 5
}
```

Show the person `user_code` and `verification_uri` (or a QR code of `verification_uri_complete`), then poll every `interval` seconds:

```bash
curl -s https://id.example.com/oauth2/token \
  -d grant_type=urn:ietf:params:oauth:grant-type:device_code \
  -d device_code="$DEVICE_CODE" -d client_id="$CLIENT_ID"
```

Until the person allows it, the answer is `{"error":"authorization_pending"}`; `slow_down` means add five seconds to the interval; `access_denied` and `expired_token` end it.

## Refreshing a token

With `offline_access` granted, the token answer carries a refresh token. Each refresh **rotates** it: use the new one next time.

```bash
curl -s https://id.example.com/oauth2/token \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d grant_type=refresh_token -d refresh_token="$REFRESH_TOKEN"
```

A refresh token used twice revokes its whole family — every token descended from the same sign-in — unless the second use comes within 30 seconds, when it gets the same successor (so two tabs refreshing at once do not sign the person out). A refused refresh is `invalid_grant`; its `error_description` is `the account is blocked` when an administrator blocked the person.

## Token exchange

A service handed a person's token can trade it for a token to another API, acting for the same person (RFC 8693). It may only where an administrator has added a rule on that API (APIs → the API → Token exchange).

```bash
curl -s https://id.example.com/oauth2/token \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d grant_type=urn:ietf:params:oauth:grant-type:token-exchange \
  -d subject_token="$USER_ACCESS_TOKEN" \
  -d subject_token_type=urn:ietf:params:oauth:token-type:access_token \
  -d resource=https://reports.example.com
```

The answer is an access token (`issued_token_type` says so), never a refresh token. Its `sub` is the person, `act.sub` the service; its scopes never exceed what the handed token held and the rule allows, and it expires no later than the handed token.

## Using a token

Send the access token as a bearer token. It is the only scheme accepted.

```bash
curl -s https://orders.example.com/orders -H "Authorization: Bearer $ACCESS_TOKEN"
curl -s https://id.example.com/oauth2/userinfo -H "Authorization: Bearer $ACCESS_TOKEN"
```

An access token is a JWT (`typ: at+jwt`) whose claims say who and what:

```json
{
	"iss": "https://id.example.com",
	"sub": "4b2f8f0e-6d5c-4a8e-9a57-1d2f5f0b9c11",
	"aud": "https://orders.example.com",
	"azp": "shop-web",
	"client_id": "shop-web",
	"scope": "openid profile orders:read",
	"iat": 1765396400,
	"exp": 1765400000,
	"roles": ["editor"],
	"global_roles": ["staff"]
}
```

`roles` and `global_roles` appear only when the token asked for the `roles` scope and the application asserts roles ([Roles](/en/roles#roles-in-tokens)). How an API checks a token is in [Checking tokens](/en/validating-tokens).

## Revoking a token

```bash
curl -s https://id.example.com/oauth2/revoke \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d token="$REFRESH_TOKEN" -d token_type_hint=refresh_token
```

Revoking a refresh token ends its family; the answer is `200` whether or not the token was live (RFC 7009). To sign the person out of the sign-in pages too, send the browser to `/oauth2/logout` ([Sessions](/en/sessions#signing-out)).
