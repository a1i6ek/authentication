# Vard examples

Three applications that sign people in with Vard and accept its access
tokens: one in Go, one in Spring Boot, one in SvelteKit. Each is both halves
of an integration:

- **A web application** (Vard profile `web`): it signs people in with the
  authorization code flow, PKCE (S256) and its client secret, and keeps the
  tokens on its own server, never in the browser.
- **An API**: `GET /api/orders` takes only a Vard access token for the Orders
  API (`https://orders.example.com`) that carries `orders:read`. It checks
  the signature against Vard's keys, `typ` `at+jwt` (so an ID token is
  refused), the issuer, the audience, the expiry, then the scope.

The home page of each calls its own API with the signed-in person's access
token, so one page shows both working. All three accept the same audience, so
a token from one app's sign-in works at the other two's APIs.

| App              | Port | Sign-in                                  | API check                                  |
| ---------------- | ---- | ---------------------------------------- | ------------------------------------------ |
| `go-app`         | 4000 | `golang.org/x/oauth2`, `go-oidc`         | `go-oidc` verifier, audience = the API     |
| `spring-app`     | 4100 | Spring Security `oauth2Login`            | Spring Security resource server, `at+jwt`  |

The Spring Boot app builds with Maven (`pom.xml`) through the Maven Wrapper,
which fetches Maven 3.9.16 on first run and checks its SHA-256, so nothing
but Java 25 needs installing. Its settings are in
`src/main/resources/application.properties`, read from `.env`.
| `sveltekit-app`  | 4200 | `openid-client` in server routes         | `jose` in a server route                   |

They are made from the console's own quickstarts (each application's
Connect tab and the API's Token validation tab), filled out into whole apps.
`make check-examples`, from the repository's root, builds and type-checks
all three.

## 1. Register them

You need a running Vard: its sign-in app's address is the **issuer**
(`http://localhost:5173` under `make dev`), and its panel's address the
**admin URL** (`http://localhost:5174`).

**With the script**, on a development server where administrators may sign
in without a second factor:

```sh
ADMIN_URL=http://localhost:5174 ISSUER=http://localhost:5173 \
ADMIN_EMAIL=you@example.com ADMIN_PASSWORD=… ./register.sh
```

It makes the Orders API (scope `orders:read`, role checks off, so the
scopes an application is allowed decide), three web applications allowed
that scope, a person to sign in as (`demo@example.com` /
`demo-password-1`), and writes each app's `.env`.

**Or in the console**, by hand:

1. APIs → New API: name *Orders API*, identifier `https://orders.example.com`,
   a scope `orders:read`. Under Advanced, turn role-based access off (or give
   your users a role granting the scope).
2. Applications → New application → Web application, once per app: callback
   URL `http://localhost:4000/callback` (Go), `http://localhost:4100/callback`
   (Spring Boot), `http://localhost:4200/callback` (SvelteKit). Copy the
   client ID and secret.
3. On each application: API access → Orders API → allow `orders:read`, and
   Settings → Post-logout redirect URIs → its address with a `/`
   (`http://localhost:4000/`).
4. In each app folder, copy `.env.example` to `.env` and fill it in.

## 2. Run them

```sh
cd go-app && go run .                    # http://localhost:4000
cd spring-app && ./mvnw spring-boot:run   # http://localhost:4100 (Java 25)
cd sveltekit-app && npm install && npm run dev   # http://localhost:4200
```

Open each, sign in, and the page shows who you are and what its API
answered. Signing out ends the app's session and Vard's, then comes back.

If Spring Boot cannot reach the issuer on `localhost` while the others can,
the Vard dev server is listening on IPv6 (`[::1]`) only and Java is trying
IPv4: run it with `JAVA_TOOL_OPTIONS=-Djava.net.preferIPv6Addresses=true`.

## 3. Check the APIs

With the three apps running:

```sh
ADMIN_URL=http://localhost:5174 ISSUER=http://localhost:5173 \
ADMIN_EMAIL=you@example.com ADMIN_PASSWORD=… ./check.sh
```

It makes short-lived service clients, asks Vard for their tokens, and calls
every API: a token with `orders:read` must get 200; one without the scope
403; one for another API, a forged one, none at all, or one sent under
another scheme, 401. It deletes what it made.

## Before production

- Serve every app over https, and set `BASE_URL` (and the redirect URI in
  Vard) to the https address; cookies are then sent `Secure`.
- Keep the client secret in your secret store, not a file; rotate it under
  the application's Credentials.
- The sessions here are in memory: one process, lost on restart. Use your
  framework's session store (Redis, a database) for more.
