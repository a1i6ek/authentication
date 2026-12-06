# Deploying Auth on a server

One machine running Docker. The stack speaks plain HTTP; TLS and routing are
the infrastructure's, in front of it.

```
infrastructure ─▶ 127.0.0.1:3000  id       ─┐
               └▶ 127.0.0.1:3001  console  ─┤ edge network
                                   api ─────┘ (and out: mail, SSO, logout)
                                    │
                      postgres, redis   data network (internal, no way out)
```

- **Published:** only the two apps, on loopback. Postgres, Redis and the API
  publish nothing; the apps cannot reach Postgres or Redis.
- **The API runs as `auth_app`**, a database role that reads and writes rows
  and nothing more; it migrates as `auth`, the owner, and makes `auth_app`
  (with `POSTGRES_APP_PASSWORD`) on its first start.
- **The API believes only the two apps** about who is calling
  (`AUTH_TRUSTED_PROXIES`, their fixed addresses).
- **Containers** run as unprivileged users with no capabilities, read-only
  filesystems (the apps and the API), `no-new-privileges`, memory and process
  limits, and capped logs.

## What you need

- A Linux server with Docker Engine and the Compose plugin, and git.
- Two DNS names pointing at it: one for the sign-in pages (the issuer, such as
  `id.example.com`) and one for the panel (`admin.example.com`).
- A firewall that lets in 22, 80 and 443 only:
  `sudo ufw allow OpenSSH && sudo ufw allow 80,443/tcp && sudo ufw enable`.

## First deployment

The repository is private, so the server needs to be able to read it: give it
a deploy key of its own, without write access.

```sh
git clone git@github.com:a1i6ek/authentication.git && cd authentication

# compose.env, with new secrets — back it up: AUTH_SECRET_KEY unlocks the
# signing keys, and without it every token and session is lost.
make docker-env public=https://id.example.com admin=https://admin.example.com
$EDITOR compose.env          # your company (AUTH_ORGANIZATION_*), mail server
                             # (AUTH_SMTP_*) and phone channels (AUTH_TELEGRAM_*,
                             # AUTH_WHATSAPP_*); the console takes over each once saved there.
                             # WhatsApp's webhook is https://id.example.com/webhooks/whatsapp:
                             # its verify token and app secret are on the console's Phone page

make docker-up               # build and start; waits until everything is healthy
```

Route `PUBLIC_URL` to `ID_PUBLISH` and `ADMIN_URL` to `CONSOLE_PUBLISH`,
then open
`https://admin.example.com/new-super-admin` and make the first administrator
straight away: until someone has, whoever opens that page first can.
Every administrator sets up an authenticator app at their first sign-in:
`compose.env` says `AUTH_ADMIN_MFA=required`, which a super admin can change
later in Administrators › Two-factor sign-in.

The server refuses to start on plain http addresses other than localhost.
`AUTH_ALLOW_INSECURE_HTTP` lets plain http through for a test setup, with a
warning at every start; never set it on a real server. It never lets a weak
`AUTH_SECRET_KEY` through: a key of hex digits alone under 64 characters, or
any other key under 43 characters or with fewer than 16 distinct characters,
always stops the server.

## Updating

```sh
git pull
make db-backup               # first, always
make docker-up               # rebuilds what changed, migrates the database on start
```

### From a version before 2026-12-02

- **The API has one port** (ADR 0016), 8080, and the admin API is on it. Never
  publish it. A firewall rule on 8081 protects nothing now, and a proxy sent
  straight to the API must refuse `/api/v1/admin`. Remove `AUTH_ADMIN_ADDR`,
  which does nothing: the server warns while it is set.
- **Outside containers, `AUTH_ADDR` is `127.0.0.1:8080` by default.** If it is
  set to `:8080`, change it. If the apps run on another machine, set it to an
  internal address.
- **The API does not describe itself any more** (ADR 0018):
  `/api/v1/account/openapi.json` and `/api/v1/admin/openapi.json` are gone.

### A database from before v0.0.1

The migrations were squashed into one setup for v0.0.1
(`internal/database/migrations/setup`), with tables and columns renamed,
and goose now records versions in `schema_migrations`. A database an earlier version made names changes in its history this
server does not have, so the server refuses it at start and says so; it is
not stepped forward. Back it up and start on a new, empty database: its rows
are not carried over. A development database is rebuilt with `make db-reset`.
What changed in each release before then is in the git history.

### A weak secret key

The server refuses to start with a weak `AUTH_SECRET_KEY`, whatever else is set: a
key made only of hex digits needs at least 64 characters, and any other key at
least 43 characters and 16 distinct ones. A key made with `openssl rand -base64
32` (what `make docker-env` writes) or `openssl rand -hex 32` passes. The key
cannot be changed: under a new one nothing stored opens, so an installation
with a weak key starts again with a fresh database.

## Rotating the secret key

`AUTH_SECRET_KEY` seals every stored secret. To replace it, say after a
suspected leak (ADR 0007):

1. `make db-backup`.
2. In `compose.env`, move the current key into `AUTH_OLD_SECRET_KEYS` and set
   a new `AUTH_SECRET_KEY` (`openssl rand -base64 32`).
3. `make docker-up`: the server seals new secrets under the new key and still
   opens the old ones.
4. `docker compose exec api /app/auth keys reseal`: it seals every stored secret
   again under the new key, in batches, and says how many in each table. It
   can be stopped and run again.
5. Empty `AUTH_OLD_SECRET_KEYS` and `make docker-up` again. The old key opens
   nothing any more.

## Backups

`make db-backup` writes `backups/auth-<time>.dump` and keeps the newest
14 (`KEEP=30 make db-backup` for more). Run it from cron, and copy the dumps
off the machine: they hold every user and every sealed secret.

```
15 3 * * * cd /srv/auth && make db-backup >>/var/log/auth-backup.log 2>&1
```

Restoring is in the comment at the top of `scripts/db-backup.sh`.

## Checking it

```sh
make docker-ps                         # every container healthy
make docker-logs service=api           # the API's log
curl -sI https://id.example.com/.well-known/openid-configuration   # 200, with HSTS
```

Prometheus scrapes the API at `api:9464/metrics` from the internal
`auth_metrics` network: run it in a compose project of its own that joins
that network as external. Nothing publishes the port.

## Settings

Everything is in `compose.env`; `compose.env.example` explains each. The ones
a server must not just change: `AUTH_SECRET_KEY`, which seals every stored
secret (rotate it as below), and `POSTGRES_PASSWORD` and
`POSTGRES_APP_PASSWORD`, which the database and `auth_app` were made with. `ID_PUBLISH` and
`CONSOLE_PUBLISH` stay on loopback: Docker opens a published port past ufw.
