# Threat model

What ID protects, where trust changes hands, who attacks it, and which rule
answers each threat. The rules are the **Security invariants** in
`CLAUDE.md`; each one named here is quoted by its opening words, so it can
be found there. A threat with no invariant is listed under
[Gaps](#gaps-threats-not-yet-answered), with the phase that answers it.

Keep this file true: a change that adds an asset, a boundary or an invariant
updates it.

## Assets

| Asset                                                                     | Where it lives                                                                     | Harm if lost                                                                    |
| ------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| `ID_SECRET_KEY`                                                           | The API's environment                                                              | Opens every sealed value: provider secrets, SMTP password, TOTP seeds, tag key. |
| Token signing keys                                                        | Postgres, sealed (`signing_keys`)                                                  | Anyone can mint ID and access tokens for any user and any application.          |
| Users' passwords                                                          | Postgres, Argon2id                                                                 | Account takeover here and, through reuse, elsewhere.                            |
| Second factors: TOTP seeds, recovery codes, passkey credentials           | Postgres; seeds sealed, recovery codes keyed hashes, passkeys public keys          | A stolen password becomes enough.                                               |
| Sessions, codes, refresh tokens, reset and verification links             | Postgres, SHA-256 of 256 random bits                                               | Sign-in as the user without any credential.                                     |
| Access and ID tokens in flight                                            | Clients and APIs                                                                   | Calls to APIs as the user until expiry or revocation.                           |
| Administrators' accounts and API tokens                                   | Postgres                                                                           | Every user, every application, every setting.                                   |
| Application credentials: client secrets, redirect URIs, introspector list | Postgres                                                                           | Impersonate an application; send codes and tokens to an attacker.               |
| Federation settings: social and SSO providers, SAML metadata              | Postgres, secrets sealed                                                           | Sign in as anyone at a domain the connection holds.                             |
| Personal data: names, addresses, the activity log                         | Postgres (`users`, `user_fields`, `audit_logs`) and its backups (`make db-backup`) | Privacy breach; account enumeration.                                            |
| Availability of sign-in                                                   | Both apps, the API and Postgres (Redis is optional)                                | Nobody signs in to any application that depends on the server.                  |

## Trust boundaries

```
 Browser ──(1)──▶ Infrastructure (TLS, routing) ──(2)──▶ web/id, web/admin (SvelteKit)
                                                              │
                                                             (3) API_PATHS only, X-Forwarded-For set by the app
                                                              ▼
 Client apps, APIs ──(1)──▶ … ──▶ web/id ──────────────▶ API :8080 (every API, never published)
                                                              │
                                                             (4)
                                                              ▼
                                                   Postgres          Redis (optional cache)
                                                              │
                                                             (5) outbound.NewFederationClient
                                                              ▼
                       Social providers, SSO (OIDC, SAML), back-channel logout URIs, SMTP, Pwned Passwords
```

1. **The internet to the infrastructure.** Nothing on the far side is
   trusted. TLS ends here (`DEPLOY.md`).
2. **The infrastructure to the apps.** The apps trust the infrastructure
   only to say the caller's address, and only through `ADDRESS_HEADER` when it
   is configured.
3. **The apps to the API.** The API believes `X-Forwarded-For` only from the
   apps' own addresses (`ID_TRUSTED_PROXIES`: loopback, in development and in
   `docker-compose.yml` alike, where every container is on the host's network). The app drops whatever
   the client sent in that header. Only the paths in each app's `API_PATHS`
   cross, so the admin API, on the same port as the rest, is reached only
   through the admin panel. The port itself is on loopback unless configured
   otherwise, and is never published (ADR 0016).
4. **The API to its data.** Postgres and Redis listen on the server's
   loopback, each behind its own password, which only the API is given. The API runs as a role that may only read and write rows.
   Redis holds nothing that is not also in Postgres, and no session, code or
   token is ever read from it.
5. **The API to the outside.** Every URL an administrator or user supplies
   is reached through `outbound.NewFederationClient`, which refuses private,
   link-local and metadata addresses when it dials.

## Attackers

| Attacker                                   | Can                                                                                                |
| ------------------------------------------ | -------------------------------------------------------------------------------------------------- |
| **A1** Anonymous on the internet           | Send any request to the apps; register accounts; run credential stuffing from many addresses.      |
| **A2** A malicious web page                | Make the user's browser send requests and form posts with its cookies; frame pages; open popups.   |
| **A3** A malicious or compromised client   | Hold a real `client_id`, or claim to; ask for any scope, resource and redirect URI.                |
| **A4** A network or token thief            | Read a token or code from a log, a referrer, browser history, a device or a proxy.                 |
| **A5** A sibling subdomain                 | Run code on another host under the same registrable domain and set cookies for the parent domain.  |
| **A6** A malicious identity provider       | Answer social and SSO sign-ins with any claims; point metadata or endpoints at internal addresses. |
| **A7** A user attacking another user       | Register an address first; know the victim's address and some of their history.                    |
| **A8** An administrator without full power | Use the panel within their role, and try to go beyond it.                                          |
| **A9** Someone with a database copy        | Read a backup or a replica: every row, but not the API's environment.                              |

Out of scope: an attacker with the API's environment (`ID_SECRET_KEY`) or
code execution on the API, who owns the server; a compromised user device or
browser; denial of service by volume, which is the infrastructure's to absorb.

## Threats and what answers them

### Credentials and sign-in

| Threat                                                                    | Attacker | Answered by                                                                                                                |
| ------------------------------------------------------------------------- | -------- | -------------------------------------------------------------------------------------------------------------------------- |
| Password guessing and credential stuffing against one account             | A1       | "A user's sign-in is throttled, never locked …" — counted before checked, longer waits past the free failures.             |
| Locking a victim out by failing on purpose                                | A1, A7   | The same: never locked, and the known-browser cookie gives the owner a budget a stranger's failures do not spend.          |
| Guessing a second factor after the password                               | A1       | The same count covers the second factor; a right password does not clear it.                                               |
| Learning which addresses have accounts, by wording or timing              | A1       | "Unknown accounts cost the same as wrong passwords"; registering a taken address answers as a fresh one would.             |
| Offline cracking after a database leak                                    | A9       | "Passwords are Argon2id"; "Secrets are stored hashed or sealed, never plain."                                              |
| Pre-registering a victim's address and keeping access after they claim it | A7       | "The first proof of an address ends what came before it"; social sign-in never makes an account for an unverified address. |
| An administrator's password guessed                                       | A1       | Administrators are throttled the same way, on a keyed hash of the username.                                                |
| A token seen before an administrator's second factor used after it        | A4       | "An administrator's session is new once its second factor passes."                                                         |
| Racing two first-time setups to create two super admins                   | A1       | "The panel is set up once" — counted under an advisory lock.                                                               |

### Sessions and cookies

| Threat                                                                           | Attacker | Answered by                                                                                                                                 |
| -------------------------------------------------------------------------------- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| Session fixation or tossing from a sibling subdomain                             | A5       | "Session cookies are read through `session.Token` …" — `__Host-` cookies over https, duplicates treated as none.                            |
| Cross-site request forgery against the account and admin APIs                    | A2       | "Browsers are held to exact origin lists"; state-changing requests must be JSON.                                                            |
| Clickjacking the Consent or Agreements page                                      | A2       | "The apps run no script they did not ship" — `frame-ancestors 'none'`.                                                                      |
| Logging a user out by linking to the logout endpoint                             | A2       | "A logout without `id_token_hint` asks first."                                                                                              |
| A blocked user acting through what they had, or finishing a sign-in begun before | A4       | "A blocked user is frozen" — one transaction ends sessions, tokens, devices, links, codes and waiting sign-ins; unblocking ends them again. |
| A session or token living on after the user ends it                              | A4       | "An access token ends with what it was issued in" — revocations read from Postgres, never a cache.                                          |
| Script injection stealing what a page shows                                      | A2, A8   | Content Security Policy without `unsafe-inline`; "An uploaded picture is what its bytes are" (no SVG logos).                                |

### The API's one port

| Threat                                                                         | Attacker | Answered by                                                                                                                                              |
| ------------------------------------------------------------------------------ | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Reaching the admin API through the sign-in site, by its path or an escaped one | A1       | `web/id` does not pass `/api/v1/admin` on; no escaped path climbs to it (`TestNoPathOfTheIDAppReachesTheAdminAPI`).                                      |
| One site's origin used to change something through the other's API             | A2, A5   | A router each, with its own CSRF origin and cookies (`TestEachSiteTakesChangesFromItsOwnOriginOnly`).                                                    |
| Reaching the API's port directly                                               | A1       | Loopback by default; the compose stack publishes only the apps. An operator who publishes it exposes the admin API, which then rests on its own sign-in. |

### Authorization and tokens

| Threat                                                                                      | Attacker | Answered by                                                                                                                            |
| ------------------------------------------------------------------------------------------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| Open redirect, or a code sent to an attacker's redirect URI                                 | A3       | "Redirect targets are exact-matched redirect URIs"; `request` and `registration` refused, never ignored.                               |
| A desktop app's any-port `localhost` redirect, which a resolver can point off the machine   | A4       | Only `127.0.0.1` and `[::1]` match on any port (`AllowsRedirect`, RFC 8252 §8.3); `localhost` matches exactly or not at all.           |
| Authorization code interception and injection                                               | A3, A4   | "Every client uses PKCE"; RFC 9207 `iss` on the response; "Single-use means one atomic `UPDATE` …".                                    |
| Replaying a code or refresh token                                                           | A4       | "Single-use means one atomic `UPDATE` …" — replay revokes what was issued, or the family.                                              |
| A token issued bound to a key, before DPoP was removed, used as a bearer token              | A4       | A token naming a key (`cnf`) is refused at every endpoint until it expires; the upgrade ended bound refresh tokens (ADR 0014).         |
| Making the server verify a huge RSA key from a client or provider                           | A1       | "A key from outside is between `jose.MinRSABits` (2048) and `jose.MaxRSABits` (4096) long."                                            |
| An application accepting terms or consent on the user's behalf                              | A3       | "Only the person, in their own browser, accepts terms or allows an application."                                                       |
| Skipping a second factor the flow requires                                                  | A3, A7   | "A flow that requires a second factor is met only by a session that passed one of the account's own."                                  |
| One client reading another's tokens by introspection                                        | A3       | "Introspection answers a token's own client, or the API's."                                                                            |
| A service acting for users it was never allowed to, or with more than they granted          | A3       | "A token is exchanged only as an administrator's rule says."                                                                           |
| Registering a rogue client                                                                  | A1       | "Registering a client takes an initial access token."                                                                                  |
| A server's client secret used from a web page                                               | A2, A3   | A machine allows no origin: a request carrying `Origin` is refused (`AllowsOrigin`, ADR 0012).                                         |
| A public client given a secret, or a confidential one left with none, through the admin API | A3       | A method the profile does not allow is refused (`Profile.AuthMethods`, `application_auth_method_invalid`), never changed into another. |
| An update that leaves a field out quietly dropping a client's keys or redirect URIs         | A3       | An update keeps what it leaves out, and the whole application it would leave is validated (`applyTo`, ADR 0013).                       |
| A replaced secret that leaked staying usable for its whole overlap                          | A2       | `DELETE /applications/{id}/secret/previous` stops it at once; every change of credential is in the application's log.                  |
| A client registering for bound tokens and quietly getting bearer ones                       | A3       | `dpop_bound_access_tokens` is refused at registration with `invalid_client_metadata` (ADR 0014).                                       |
| A browser app's client ID used from another site to redeem or refresh its tokens            | A2       | Its allowed origins, or its redirect URIs' origins: no other site, sibling subdomain or sandboxed frame (ADR 0012).                    |
| Guessing a device user code                                                                 | A1       | "Every one-time thing is taken with one conditional UPDATE" — user codes are keyed hashes and entering them is rate-limited.           |

### Federation

| Threat                                                                                                                                                                                              | Attacker | Answered by                                                                                                                                                                                       |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| SSRF through a provider URL, SAML metadata or back-channel logout URI                                                                                                                               | A6, A8   | "Outbound requests to admin- or user-supplied URLs" — `outbound.NewFederationClient`; a logout token follows no redirect.                                                                         |
| Hammering a provider's key endpoint by naming unknown keys                                                                                                                                          | A1, A6   | The same: refetched at most once a minute per key set.                                                                                                                                            |
| An identity provider passing off an address it never verified (a missing `email_verified`, or an address read from a claim it does not cover)                                                       | A6, A7   | "An OpenID Connect SSO provider vouches for an address only by saying so."                                                                                                                        |
| A connection signing in addresses at domains it does not own                                                                                                                                        | A6       | "An SSO connection signs in only addresses it may."                                                                                                                                               |
| A connection taking over existing accounts                                                                                                                                                          | A6       | "An SSO connection takes over an existing account only at a proved domain."                                                                                                                       |
| A provider-signed assertion the SAML library mishandles: no `<Issuer>` (a panic) or a `<NameID>` in another namespace (a spoofed subject); `crewjam/saml` v0.5.1, GO-2026-6909, fixed in no release | A6       | "A SAML response signs in only the browser that started it, once" — an Issuer on every assertion and every NameID in SAML's namespace, checked before the library parses (`checkSAMLAssertions`). |
| SAML response replay, injection or login CSRF                                                                                                                                                       | A2, A6   | "A SAML response signs in only the browser that started it, once."                                                                                                                                |
| An identity provider claiming a second factor it did not perform                                                                                                                                    | A6       | The SSO part of the second-factor invariant: only when the connection trusts the provider, from a signed value.                                                                                   |

### Data at rest and in the logs

| Threat                                                        | Attacker | Answered by                                                                                                                            |
| ------------------------------------------------------------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| Reading provider secrets, seeds or SMTP passwords from a copy | A9       | "Secrets are stored hashed or sealed, never plain" — sealed under a key the copy does not hold.                                        |
| Moving a sealed value to another row or column to open it     | A9, A8   | The same: sealed with table, column and row as additional data.                                                                        |
| Internal details reaching the browser                         | A1       | "Nothing internal reaches a browser"; the request log records the path, never the query string.                                        |
| An administrator going beyond their role                      | A8       | Every admin route behind `session.Require` and the permission it needs (`How things are added`); the activity log records each change. |
| An administrator reading or changing cache entries directly   | A8       | The panel has no cache inspector (removed in Phase 1): Redis is reached only by the server, with no route to read or edit its keys.    |

## Gaps: threats not yet answered

| Gap                                                                                                                                                                                                                                                                                                   | Phase that answers it |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------- |
| A leaked client secret is a full credential until it is rotated (rotation may overlap the next one, so without downtime, and the old one can be stopped early); its tokens last at most fifteen minutes for a server. A service starts with its own key instead (ADR 0013); a web app may choose one. | 2                     |
| A stolen access token works for whoever holds it until it expires or is revoked: tokens are bearer tokens (ADR 0014). Refresh tokens are rotated and a reused one ends its family; access tokens last an hour at most, fifteen minutes for a server.                                                  | Accepted (ADR 0014)   |
| An API checking access tokens locally does not see a revocation until the token expires: at most an hour (the default is 10 minutes).                                                                                                                                                                 | 4                     |
| Signing-in, token and failure counts are not observable, so an attack in progress is not seen.                                                                                                                                                                                                        | 9                     |

Each gap is checked again when its phase lands; a gap found to be wrong is
removed from this list with the reason in the pull request.
