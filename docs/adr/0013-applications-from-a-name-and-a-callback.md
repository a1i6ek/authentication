# 0013 Applications from a name and a callback

- **Status:** Accepted (2026-11-30); changes the default of [0012](0012-secrets-for-servers-origins-for-browsers.md) for `machine`; its DPoP rules superseded by [0014](0014-bearer-tokens-only.md); its `machine` default changed by [0015](0015-a-secret-for-a-new-machine.md)
- **Date:** 2026-11-30

## Context

Making an application took the whole settings form: grants, scopes, token
lifetimes, the authentication method, DPoP and PAR, before anyone had
written a line of code. The settings a profile starts with lived in the
console (`blank()`), not the server: an API caller had to send every one,
and the server took what it was sent.

The admin API's `PATCH` was a full replace: a field left out was emptied or
reset. A rename that sent only the name cleared the redirect URIs and the
keys, and moved a `private_key_jwt` web app onto a secret without a word.

ADR 0012 made a client secret the default for a machine. Its reason was that
a service could not connect at all, since nothing helped it make or keep a
key. The console now makes the key pair in the browser, registers its public
half and saves its private half as a file, so a key is as quick to get as a
secret, and the stronger default costs nothing.

Some records and the code disagreed on DPoP. ADR 0005 says no profile
requires it, but `Application.Normalize` has always bound an SPA's and a
mobile app's tokens, and a strict machine's. ADR 0001 and the threat model
said there were no server nonces, but the token, PAR and userinfo endpoints
issue them and check them last.

## Decision

**The server decides what a profile starts with** (`model.NewApplication`):

| Profile   | Authenticates with                      | Grants                | Scopes               | DPoP     |
| --------- | --------------------------------------- | --------------------- | -------------------- | -------- |
| `web`     | a client secret (`client_secret_basic`) | code, refresh         | openid profile email | optional |
| `spa`     | nothing: PKCE                           | code, refresh         | openid profile email | always   |
| `native`  | nothing: PKCE                           | code, refresh         | openid profile email | always   |
| `desktop` | nothing: PKCE                           | code, refresh, device | openid profile email | optional |
| `machine` | its key (`private_key_jwt`)             | `client_credentials`  | none                 | always   |

So making one takes a profile, a name and, for a client that signs people
in, a redirect URI. Every client uses PKCE (S256), which has no setting.

**Every field of the create and update bodies may be left out.** An update
keeps what it leaves out, and a new application takes its profile's
settings. The whole application it would leave is still normalized and
validated, as ADR 0005 has it.

**A method the profile does not allow is refused** with
`application_auth_method_invalid`, never changed into one it does. A public
client uses `none`. A web app or a machine uses a client secret (Basic or
in the body) or `private_key_jwt`.

**A machine starts with its key**, in strict mode, with DPoP-bound tokens.
A client secret stays available, chosen under Credentials or sent as
`token_auth_method`, with everything ADR 0012 says about it. Dynamic
registration (RFC 7591) keeps the RFC's default: a service with no method
and no keys gets a secret.

**Credentials are changed on their own, and recorded:** rotating a secret,
stopping the one a rotation replaced before its overlap ends
(`DELETE /applications/{id}/secret/previous`), replacing keys
(`application.keys_replaced`), and changing the method
(`application.auth_method_changed`).

**An application notes when it last got a token** (`last_used_at`), at most
once a minute, in one conditional `UPDATE` that no cache depends on.

**DPoP, as enforced:** always for `spa`, `native` and a machine on
`private_key_jwt`; optional for every other client, which asks for it with
`dpop_bound_access_tokens`. Proofs carry the server's nonce.

## Alternatives rejected

- **Keeping the defaults in the console.** Every other caller of the admin
  API would have to repeat them, and could get them wrong.
- **A separate "simple create" endpoint.** It would be two contracts for one
  thing. Optional fields on the one endpoint do the same.
- **A secret by default for a machine (ADR 0012).** Its reason, that a key
  was too hard to get, no longer holds. A key the server never sees cannot
  leak from it.
- **Moving credentials into a table of their own.** A client has one method
  at a time and one source of keys, and a secret's overlap is two columns.
  A table would add joins to every token request for no rule it could keep
  better.

## Consequences

- **Breaking, for admin API callers:** a machine created without a method or
  keys now uses `private_key_jwt` and cannot get tokens until it registers
  a key. A caller wanting a secret sends
  `"token_auth_method": "client_secret_basic"`. Existing applications keep
  their method.
- **Breaking, for admin API callers relying on the full replace:** an update
  that leaves a field out no longer clears it. To clear a list, send it
  empty.
- The console makes an application in three steps: its kind, its name and
  callback, and a page of values to copy. Everything technical is under
  Settings, Advanced.
- Activity shows what was done to the application. Each token request is
  not recorded, only when it last got one.
