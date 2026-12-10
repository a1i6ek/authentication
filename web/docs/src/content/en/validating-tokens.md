---
title: Checking tokens
description: How your API checks an access token — locally against the published keys, or by asking the server — and how an application hears that someone signed out.
section: guides
order: 2
icon: ri-shield-check-line
---

An API (a resource server) is registered in the admin panel under **APIs**, with an **identifier** — its `resource`, such as `https://orders.example.com`. Every token for it has exactly that `aud`. It can check a token two ways:

|            | Locally, by the JWT                                                          | By introspection                                                |
| ---------- | ---------------------------------------------------------------------------- | --------------------------------------------------------------- |
| Cost       | No call: the keys are cached                                                 | One call per token (cache the answer briefly)                   |
| Revocation | Not seen until the token expires (an hour at most; 15 minutes for a machine) | Seen at once: a revoked token, an ended session, a blocked user |
| Needs      | The JWKS                                                                     | A confidential client of the API's own, listed for it           |

## Locally

Refuse the token if any of these fails:

1. **The header:** `typ` is `at+jwt` (an ID token is `JWT`, and is never an access token); `alg` is the one the API signs with (RS256 unless changed) — never `none`.
2. **The signature,** by the key `kid` names in `https://id.example.com/.well-known/jwks.json`. Fetch the set again only for a `kid` you do not hold, at most once a minute.
3. **`iss`** is exactly `https://id.example.com`.
4. **`aud`** holds the API's own identifier.
5. **`exp`** is in the future (allow a minute of clock skew at most), and `iat` is not.
6. **`scope`** holds what the route needs.
7. A token with **`act`** is one service acting for `sub` (token exchange): decide whether the route allows it.

```ts
// Node, with jose
import { createRemoteJWKSet, jwtVerify } from 'jose';

const issuer = 'https://id.example.com';
const keys = createRemoteJWKSet(new URL(`${issuer}/.well-known/jwks.json`));

export async function verify(token: string, scope: string) {
	const { payload } = await jwtVerify(token, keys, {
		issuer,
		audience: 'https://orders.example.com',
		typ: 'at+jwt',
		algorithms: ['RS256'],
		clockTolerance: 60
	});
	if (
		!String(payload.scope ?? '')
			.split(' ')
			.includes(scope)
	)
		throw new Error('insufficient_scope');
	return payload;
}
```

```go
// Go, with github.com/lestrrat-go/jwx/v3
keys, _ := jwk.NewCache(ctx, httprc.NewClient())
_ = keys.Register(ctx, issuer+"/.well-known/jwks.json")

token, err := jwt.Parse([]byte(raw),
	jwt.WithKeySet(keys.CachedSet(issuer+"/.well-known/jwks.json")),
	jwt.WithIssuer(issuer),
	jwt.WithAudience("https://orders.example.com"),
	jwt.WithAcceptableSkew(time.Minute),
)
```

Each API's **Token validation** tab in the admin panel has this code made from its own settings, for Spring Boot, Go, Python, JavaScript and SvelteKit.

## By introspection

Make a `web` or `machine` application for the API's backend and list it under the API's **Token introspection** (`PUT /api/v1/admin/apis/:id/introspectors`). Then:

```bash
curl -s https://id.example.com/oauth2/introspect \
  -u "$API_CLIENT_ID:$API_CLIENT_SECRET" \
  -d token="$ACCESS_TOKEN"
```

```json
{
	"active": true,
	"iss": "https://id.example.com",
	"sub": "4b2f8f0e-6d5c-4a8e-9a57-1d2f5f0b9c11",
	"aud": ["https://orders.example.com"],
	"client_id": "shop-3f9a1c",
	"scope": "orders:read",
	"exp": 1765400000,
	"iat": 1765396400,
	"token_type": "Bearer"
}
```

Anything not live answers `{"active": false}`, with no reason given. Still check `aud` and `scope`. A token's own application may introspect it too. Send `Accept: application/token-introspection+jwt` to have the answer signed (RFC 9701): a JWT with `typ` `token-introspection+jwt`, your client ID as `aud`, and the answer under `token_introspection`.

## Being told of a logout

An application with a **`backchannel_logout_uri`** gets a logout token posted to it, server to server, when a session it signed someone in through ends (OpenID Connect Back-Channel Logout): the person signed out, an administrator ended the session, a password changed or was reset, the user was blocked or deleted.

```http
POST /backchannel-logout HTTP/1.1
Host: shop.example.com
Content-Type: application/x-www-form-urlencoded

logout_token=eyJhbGciOiJSUzI1NiIs…
```

Verify it as an ID token (signature, `iss`, `aud` your client ID), check it has the back-channel event and no `nonce`, end your own session for its `sid` or `sub`, and answer `200`. Anything but a `4xx` is tried again, waiting longer each time, for a day; the same notice may rarely come twice. A session that only expires sends none. The admin panel lists each notice under the application's **Logouts** (`GET /api/v1/admin/applications/:id/logout-deliveries`).
