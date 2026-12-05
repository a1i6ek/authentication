# Auth examples

Five applications that sign people in with Auth: three web apps (Go, Spring
Boot, SvelteKit) that also serve an API taking its access tokens, and two
mobile apps (Flutter, React Native with Expo) that call those APIs.

- **A web application** (Auth profile `web`): it signs people in with the
  authorization code flow, PKCE (S256) and its client secret, and keeps the
  tokens on its own server, never in the browser.
- **An API**: `GET /api/orders` takes only an Auth access token for the Orders
  API (`https://orders.example.com`) that carries `orders:read`. It checks
  the signature against Auth's keys, `typ` `at+jwt` (so an ID token is
  refused), the issuer, the audience, the expiry, then the scope.
- **A mobile app** (Auth profile `native`): it signs people in through the
  system browser with PKCE and no client secret (an app cannot keep one),
  comes back to its own private-use scheme, keeps the tokens in the Keychain
  or Keystore, and calls an API with the access token.

The home page of each web app calls its own API with the signed-in person's
access token, so one page shows both working. All three APIs accept the same
audience, so a token from any of the five works at all three.

| App             | Runs on                  | Sign-in                                 | API check                                 |
| --------------- | ------------------------ | --------------------------------------- | ----------------------------------------- |
| `go-app`        | http://localhost:4000    | `golang.org/x/oauth2`, `go-oidc`        | `go-oidc` verifier, audience = the API    |
| `spring-app`    | http://localhost:4100    | Spring Security `oauth2Login`           | Spring Security resource server, `at+jwt` |
| `sveltekit-app` | http://localhost:4200    | `openid-client` in server routes        | `jose` in a server route                  |
| `flutter_app`   | iOS or Android           | `flutter_appauth` (AppAuth)             | calls the Go app's API                    |
| `expo-app`      | iOS or Android           | `expo-auth-session`                     | calls the Go app's API                    |

The web apps are made from the console's own quickstarts (each application's
Connect tab and the API's Token validation tab), filled out into whole apps.
The Spring Boot app builds with Maven (`pom.xml`) through the Maven Wrapper,
which fetches Maven 3.9.16 on first run and checks its SHA-256, so nothing
but Java 25 needs installing; its settings are in
`src/main/resources/application.properties`, read from `.env`.

`make check-examples`, from the repository's root, builds and type-checks
them (Flutter only where the Flutter SDK is installed).

## How they work

### The whole picture

Every app signs people in at Auth and gets an access token for the Orders
API. The three web apps each serve that API too; the two mobile apps call
the Go app's. Every API checks tokens itself, with Auth's public keys.

```mermaid
flowchart LR
    person([Person])

    subgraph auth [Auth]
        signin[Sign-in pages<br/>the issuer]
        token[Token endpoint]
        jwks[Public keys<br/>/.well-known/jwks.json]
    end

    subgraph web [Web apps: profile web, with a client secret]
        go[go-app :4000<br/>/api/orders]
        spring[spring-app :4100<br/>/api/orders]
        sk[sveltekit-app :4200<br/>/api/orders]
    end

    subgraph mobile [Mobile apps: profile native, no secret]
        flutter[flutter_app]
        expo[expo-app]
    end

    person -- browser --> go & spring & sk
    person -- phone --> flutter & expo
    go & spring & sk & flutter & expo -- sign in, PKCE --> signin
    go & spring & sk & flutter & expo -- code for tokens --> token
    flutter & expo -- Bearer access token --> go
    go & spring & sk -. check tokens with .-> jwks
```

Two kinds of token go to two places:

| Token        | Audience                        | Who reads it                     | What for                      |
| ------------ | ------------------------------- | -------------------------------- | ----------------------------- |
| ID token     | the app's client ID             | the app that signed in           | who signed in (email, name)   |
| Access token | `https://orders.example.com`    | any of the three `/api/orders`   | permission: `orders:read`     |

An API refuses an ID token (its `typ` is `JWT`, not `at+jwt`) and a token for
another audience, so neither can be used in place of the other.

### go-app: Go, golang.org/x/oauth2 and go-oidc

The server does everything: the browser only ever holds opaque cookies.
Each sign-in is a one-time transaction on the server (state, nonce, PKCE
verifier), taken once by the callback; each session a record sealed with
`SESSION_KEY` (AES-256-GCM) in Redis, shared by every instance, idle after
30 minutes and ended after 12 hours. Without `REDIS_URL` it keeps them in the
process, and only on `localhost`.

```mermaid
sequenceDiagram
    actor P as Person (browser)
    participant G as go-app :4000
    participant V as Auth (issuer)
    participant K as Auth JWKS

    P->>G: GET /login
    G->>G: new state, nonce and PKCE verifier,<br/>a transaction in Redis behind the go_tx cookie
    G-->>P: 302 to /oauth2/authorize<br/>(client_id, redirect_uri, scope openid profile email offline_access orders:read,<br/>resource https://orders.example.com, code_challenge S256, state, nonce)
    P->>V: GET /oauth2/authorize
    V-->>P: sign-in pages
    P->>V: email, password (and second factor if the flow asks)
    V-->>P: 302 to http://localhost:4000/callback?code&state
    P->>G: GET /callback?code&state
    G->>G: take the transaction once; state matches?
    G->>V: POST /oauth2/token (code, code_verifier)<br/>client ID and secret in HTTP Basic
    V-->>G: access_token, refresh_token, id_token
    G->>K: keys (fetched once, cached)
    G->>G: verify the ID token: signature, issuer,<br/>audience = client ID, nonce
    G->>G: new session id, tokens sealed in Redis
    G-->>P: 303 to / with go_session cookie (HttpOnly, SameSite=Lax)

    P->>G: GET /
    G->>V: refresh, if the access token is about to expire<br/>(one at a time per session; the rotated token kept)
    G->>G: GET /api/orders with Authorization: Bearer access token
    Note over G: /api/orders checks typ at+jwt, signature,<br/>issuer, audience = Orders API, expiry, scope orders:read
    G-->>P: page: who signed in, and the API's answer

    P->>G: POST /logout (with the session's CSRF token)
    G->>V: POST /oauth2/revoke (the refresh token)
    G->>G: end the session, clear the cookie
    G-->>P: 303 to /oauth2/logout?id_token_hint&post_logout_redirect_uri
    P->>V: GET /oauth2/logout
    V-->>P: Auth session ended, 302 back to http://localhost:4000/
```

### spring-app: Spring Boot, Spring Security

Two security filter chains share one app: `/api/**` is a stateless resource
server, everything else signs people in with `oauth2Login`. Spring keeps the
tokens in the person's HTTP session, which Spring Session keeps in Redis (the
`SESSION` cookie), each attribute sealed with `SESSION_KEY`. Sign-out is a
POST with the CSRF token that revokes the refresh token first; refreshes take
a per-session lock in Redis. The API takes bearer tokens only (Auth issues
no others, ADR 0014): a token bound to a key (a `cnf` claim) is refused,
never read as a bearer one.

```mermaid
sequenceDiagram
    actor P as Person (browser)
    participant W as Web chain<br/>oauth2Login
    participant A as API chain /api/**<br/>resource server
    participant V as Auth (issuer)

    Note over W,V: at start-up: discovery from ISSUER/.well-known/openid-configuration
    P->>W: GET / (not signed in)
    W-->>P: 302 to /oauth2/authorization/auth
    P->>W: GET /oauth2/authorization/auth
    W->>W: state, nonce and PKCE verifier in the HTTP session<br/>(withPkce, plus resource=https://orders.example.com)
    W-->>P: 302 to Auth /oauth2/authorize
    P->>V: sign in
    V-->>P: 302 to http://localhost:4100/callback?code&state
    P->>W: GET /callback
    W->>V: POST /oauth2/token (code, code_verifier)<br/>client_secret_basic, over HTTP/1.1
    V-->>W: access_token, id_token
    W->>W: verify the ID token (OidcIdTokenDecoderFactory),<br/>keep the authorized client in the session
    W-->>P: 302 to / with SESSION (a new id)

    P->>W: GET /
    W->>A: GET /api/orders, Authorization: Bearer access token (RestClient)
    A->>A: JwtDecoder: at+jwt, issuer, audience,<br/>expiry, then SCOPE_orders:read
    A-->>W: 200 orders
    W-->>P: page: who signed in, and the API's answer

    P->>W: POST /logout (with the CSRF token)
    W->>V: POST /oauth2/revoke (the refresh token)
    W-->>P: OidcClientInitiatedLogoutSuccessHandler:<br/>302 to Auth /oauth2/logout?id_token_hint
    P->>V: Auth session ended
    V-->>P: 302 back to http://localhost:4100/
```

### sveltekit-app: SvelteKit, openid-client and jose

Server routes do the flow; the page's `load` runs on the server too, so the
access token never reaches the browser, and page data holds only what the
page shows. Sign-ins and sessions are kept like the Go app's: one-time
transactions and sealed sessions in Redis behind `sk_tx` and `sk_session`,
refreshed one at a time, revoked on sign-out (a POST, which SvelteKit refuses
from another origin). Signed-in pages are `Cache-Control: private, no-store`.

```mermaid
sequenceDiagram
    actor P as Person (browser)
    participant L as /login<br/>+server.ts
    participant C as /callback<br/>+server.ts
    participant H as hooks.server.ts<br/>and / +page.server.ts
    participant API as /api/orders<br/>+server.ts
    participant V as Auth (issuer)

    P->>L: GET /login
    L->>L: PKCE verifier, state, nonce<br/>in sk_pkce, sk_state, sk_nonce cookies
    L-->>P: 302 to Auth /oauth2/authorize (redirect external)
    P->>V: sign in
    V-->>P: 302 to http://localhost:4200/callback?code&state
    P->>C: GET /callback
    C->>V: authorizationCodeGrant: POST /oauth2/token<br/>(code, verifier, client secret in Basic)
    V-->>C: access_token, id_token
    C->>C: openid-client checks state, and the ID token's<br/>issuer, audience, expiry and nonce
    C->>C: new session: email, tokens
    C-->>P: 303 to / with sk_session cookie (HttpOnly)

    P->>H: GET /
    H->>H: hook finds the session by sk_session
    H->>API: fetch /api/orders, Authorization: Bearer access token
    API->>API: jose jwtVerify: at+jwt, RS256, issuer,<br/>audience, expiry, then scope orders:read
    API-->>H: 200 orders
    H-->>P: page: who signed in, and the API's answer

    P->>C: POST /logout (form)
    Note over P,V: the session is ended here, then at Auth<br/>(end session URL with id_token_hint), and the browser comes back to /
```

### flutter_app: Flutter, flutter_appauth

AppAuth opens the system browser (`ASWebAuthenticationSession` on iOS,
Custom Tabs on Android), so the app never sees the password. It exchanges the
code itself, with PKCE and no secret.

```mermaid
sequenceDiagram
    actor P as Person (phone)
    participant F as flutter_app
    participant B as System browser
    participant V as Auth (issuer)
    participant S as Keychain / Keystore
    participant G as go-app /api/orders

    P->>F: tap Sign in
    F->>V: discovery (issuer)
    F->>B: authorizeAndExchangeCode: open /oauth2/authorize<br/>(PKCE S256, resource, scope ... orders:read)
    B->>V: sign in
    V-->>B: 302 to com.example.ordersflutter:/callback?code&state
    B-->>F: the OS hands the callback to the app (its scheme)
    F->>V: POST /oauth2/token (code, code_verifier, client_id), no secret
    V-->>F: access_token, id_token
    F->>S: keep the tokens (flutter_secure_storage)
    F->>G: GET /api/orders, Authorization: Bearer access token
    G-->>F: 200 orders
    F-->>P: who signed in, and the API's answer

    P->>F: tap Sign out
    F->>V: POST /oauth2/revoke (the refresh token, client_id, no secret)
    F->>B: endSession: /oauth2/logout?id_token_hint
    B->>V: Auth session ended
    V-->>B: back to com.example.ordersflutter:/callback
    F->>S: delete the tokens
```

### expo-app: React Native with Expo, expo-auth-session

The same flow as Flutter's, in JavaScript: `expo-auth-session` builds the
request with PKCE, `expo-web-browser` opens the system browser, and the app
exchanges the code itself.

```mermaid
sequenceDiagram
    actor P as Person (phone)
    participant E as expo-app
    participant B as System browser<br/>(expo-web-browser)
    participant V as Auth (issuer)
    participant S as SecureStore
    participant G as go-app /api/orders

    E->>V: useAutoDiscovery(issuer)
    P->>E: tap Sign in
    E->>B: promptAsync: /oauth2/authorize<br/>(usePKCE, extraParams resource, scope ... orders:read)
    B->>V: sign in
    V-->>B: 302 to com.example.ordersexpo:/callback?code&state
    B-->>E: response type success, params.code
    E->>V: exchangeCodeAsync: POST /oauth2/token<br/>(code, code_verifier, client_id), no secret
    V-->>E: access_token, id_token
    E->>S: keep the tokens
    E->>G: GET /api/orders, Authorization: Bearer access token
    G-->>E: 200 orders
    E-->>P: who signed in, and the API's answer

    P->>E: tap Sign out
    E->>V: revokeAsync (the refresh token, when there is one)
    E->>B: openAuthSessionAsync: /oauth2/logout?id_token_hint
    B->>V: Auth session ended
    E->>S: delete the tokens
```

### How an API decides

All three `/api/orders` make the same checks (each library in its own order;
the answer is the same). `check.sh` tries each case against each API.

```mermaid
flowchart TD
    start([GET /api/orders]) --> scheme{Authorization: Bearer?}
    scheme -- no, or another scheme --> u1[401]
    scheme -- yes --> typ{typ is at+jwt?}
    typ -- no: an ID token --> u2[401]
    typ -- yes --> sig{signed by an Auth key<br/>from its JWKS?}
    sig -- no: forged --> u3[401]
    sig -- yes --> claims{issuer is Auth,<br/>audience is the Orders API,<br/>not expired?}
    claims -- no: another API's token --> u4[401]
    claims -- yes --> scope{scope holds orders:read?}
    scope -- no --> f[403]
    scope -- yes --> ok[200 orders]
```

## 1. Register them

You need a running Auth: its sign-in app's address is the **issuer**
(`http://localhost:5173` under `make dev`), and its panel's address the
**admin URL** (`http://localhost:5174`).

**With the script**, on a development server where administrators may sign
in without a second factor:

```sh
ADMIN_URL=http://localhost:5174 ISSUER=http://localhost:5173 \
ADMIN_EMAIL=you@example.com ADMIN_PASSWORD=… ./register.sh
```

It makes the Orders API (scope `orders:read`, role checks off, so the
scopes an application is allowed decide), three web applications and two
mobile ones allowed that scope, a person to sign in as (`demo@example.com` /
`demo-password-1`), and writes each app's settings: `.env` for the web apps
and Expo, `config.json` for Flutter.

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
4. For the mobile apps: Applications → New application → Mobile app, with
   callback URL `com.example.ordersflutter:/callback` (Flutter) or
   `com.example.ordersexpo:/callback` (Expo), the same as its post-logout
   redirect URI, and the Orders API allowed as above. There is no secret.
5. In each app folder, copy `.env.example` to `.env` (Flutter:
   `config.example.json` to `config.json`) and fill it in.

## 2. Run them

```sh
cd go-app && go run .                    # http://localhost:4000
cd spring-app && ./mvnw spring-boot:run   # http://localhost:4100 (Java 25)
cd sveltekit-app && npm install && npm run dev   # http://localhost:4200
```

Open each, sign in, and the page shows who you are and what its API
answered. Signing out ends the app's session and Auth's, then comes back.

### The mobile apps

They call the Go app's API, so run it too. On the iOS simulator `localhost`
is your machine. On an Android emulator it is the emulator: forward the
ports first, so the issuer and the API answer at the same addresses,

```sh
adb reverse tcp:5173 tcp:5173 && adb reverse tcp:4000 tcp:4000
```

**Expo** needs a development build, not Expo Go: the sign-in comes back to
the app's own scheme, which Expo Go cannot register. With Xcode or Android
Studio installed:

```sh
cd expo-app && npm install
npx expo run:ios          # or: npx expo run:android
```

**Flutter** keeps only `lib/` and `pubspec.yaml` here; make the platform
projects once, then tell them the app's scheme:

```sh
cd flutter_app
flutter create --platforms=android,ios --org com.example --project-name orders_flutter .
```

- iOS, `ios/Runner/Info.plist`: register the scheme, and allow plain http to
  your machine while developing:

  ```xml
  <key>CFBundleURLTypes</key>
  <array>
    <dict>
      <key>CFBundleURLSchemes</key>
      <array><string>com.example.ordersflutter</string></array>
    </dict>
  </array>
  <key>NSAppTransportSecurity</key>
  <dict><key>NSAllowsLocalNetworking</key><true/></dict>
  ```

- Android, `android/app/build.gradle.kts`, in `defaultConfig`:

  ```kotlin
  manifestPlaceholders["appAuthRedirectScheme"] = "com.example.ordersflutter"
  ```

  and, for plain http while developing, `android:usesCleartextTraffic="true"`
  on `<application>` in `android/app/src/main/AndroidManifest.xml`.

Then `flutter run --dart-define-from-file=config.json`.

Every app asks for `offline_access`, so it gets a refresh token: the
register script allows it on each application and on the Orders API. Each
app refreshes one request at a time (a lock in Redis for the web apps, one
shared refresh in flight for the mobile ones) and keeps the rotated refresh
token: sending the old one twice would look like a stolen token, and Auth
would end the whole family.

If Spring Boot cannot reach the issuer on `localhost` while the others can,
the Auth dev server is listening on IPv6 (`[::1]`) only and Java is trying
IPv4: run it with `JAVA_TOOL_OPTIONS=-Djava.net.preferIPv6Addresses=true`.

## 3. Check the APIs

With the three apps running:

```sh
ADMIN_URL=http://localhost:5174 ISSUER=http://localhost:5173 \
ADMIN_EMAIL=you@example.com ADMIN_PASSWORD=… ./check.sh
```

It makes short-lived service clients, asks Auth for their tokens, and calls
every API: a token with `orders:read` must get 200; one without the scope
403; one for another API, a forged one, none at all, or one sent under
another scheme, 401. It deletes what it made.

## Before production

- The mobile apps' plain-http allowances (`NSAllowsLocalNetworking`,
  cleartext traffic, `allowInsecureConnections`) are for a development
  machine: a released app talks https only.

- Serve every app over https, and set `BASE_URL` (and the redirect URI in
  Auth) to the https address; cookies are then sent `Secure`.
- Keep the client secret in your secret store, not a file; rotate it under
  the application's Credentials.
- Set `REDIS_URL` and `SESSION_KEY` (`openssl rand -base64 32`) for every
  web app: the Go and SvelteKit apps refuse to start anywhere but
  `localhost` without them; the Spring app always uses Redis. Set
  `COOKIE_SECURE=true` for Spring over https.
- Signing out revokes the refresh token, but an access token already issued
  lives out its lifetime (10 minutes by default): keep it short.
