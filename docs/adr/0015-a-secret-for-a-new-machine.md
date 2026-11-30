# 0015 A secret for a new machine

- **Status:** Accepted (2026-11-30); changes the `machine` default of
  [0013](0013-applications-from-a-name-and-a-callback.md) back to that of
  [0012](0012-secrets-for-servers-origins-for-browsers.md)

## Context

ADR 0013 started every new machine client on `private_key_jwt`, with a key
pair made in the browser and its private half downloaded as a file. In use,
that made the simplest integration — a service asking for a token — the
hardest one: the key file has to be carried to the service, the service needs
a JWT library to sign assertions, and a lost file means a new key. Most
services already keep a secret in their environment and send it as HTTP
Basic. ADR 0012's reasoning holds: a secret is 256 random bits, stored only
as a hash, shown once, rotated with an overlap, and sent only over TLS to
the token endpoint.

## Decision

A new machine client starts with `client_secret_basic`: a client ID and a
secret shown once (`model.NewApplication`). The panel's wizard makes no key.

Strict mode stays one choice away under Credentials: `private_key_jwt` with
a registered public key. Choosing a method is client authentication only;
whether its tokens are bound to a key (proof of possession) is a separate
setting, and neither implies the other.

Nothing changes for existing clients: the default applies only to new ones,
and a machine created with keys and no method still signs with its keys.

## Alternatives rejected

- **Keep the key as the default (0013).** Secure, but the cost lands on every
  integration, while the risk it removes (a secret read from a service's
  environment) is the same risk as a key file read from the same place.
- **Make the panel ask.** One more question on every new service, answered
  "secret" almost always.

## Consequences

- Admin API callers creating a machine with no method and no keys get a
  secret in the response again, as before 0013.
- The threat model's machine rows describe a secret by default, with
  `private_key_jwt` as the stricter option.
