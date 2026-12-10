# Deploying ID on a server

One Linux machine. Docker runs the API and the two apps
(`docker-compose.yml`); Postgres, Redis, nginx and Prometheus are the
server's own, installed and run however you like.

```
internet ─▶ nginx (TLS) ─▶ 127.0.0.1:3000  id       ─┐
                       └─▶ 127.0.0.1:3001  admin    ─┴▶ 127.0.0.1:8080  api
                                                                   │
                         Postgres, Redis on the host (localhost) ◀─┘
                         Prometheus scrapes 127.0.0.1:9464
```

- **Host networking.** Every container is on the host's network, so the API
  reaches Postgres and Redis at `localhost` as `.env.prod` says, and nginx reaches
  the apps on loopback. Docker publishes nothing.
- **Everything binds to 127.0.0.1.** The compose file fixes the API at
  `127.0.0.1:8080`, whatever `.env.prod` says: that port carries the admin API and
  must never be reachable from outside (ADR 0016). Only nginx listens on the
  internet.
- **The API believes only the apps** about who is calling
  (`ID_TRUSTED_PROXIES`, fixed to loopback), and the apps believe only
  nginx's `X-Real-IP`.
- **Containers** run as unprivileged users with no capabilities, read-only
  filesystems, `no-new-privileges`, memory and process limits, and capped
  logs.

## What you need

- Docker Engine with the Compose plugin, and git.
- PostgreSQL 14+ and, optionally, Redis 6.2+, both listening on localhost.
- nginx, with certificates for two names: the sign-in pages (the issuer,
  such as `id.example.com`) and the panel (`admin.example.com`).
- A firewall that lets in 22, 80 and 443 only:
  `sudo ufw allow OpenSSH && sudo ufw allow 80,443/tcp && sudo ufw enable`.

## The database

A database, an owner that migrates it, and a role the server runs as, which
reads and writes rows and nothing more. The server makes that role itself on
its first start, from `ID_DB_DSN`, when it migrates as the owner:

```sql
-- openssl rand -hex 32 for each password. CREATEROLE lets the server make
-- id_app; without it, make id_app here (LOGIN PASSWORD '…') instead.
CREATE ROLE id LOGIN CREATEROLE PASSWORD '…';
CREATE DATABASE id OWNER id;
```

```sh
ID_DB_MIGRATE_DSN=postgres://id:…@localhost:5432/id?sslmode=disable
ID_DB_DSN=postgres://id_app:…@localhost:5432/id?sslmode=disable
```

Use hex passwords: a `/` or `+` makes the URL unparseable. Give Redis a
password (`requirepass`) and set `ID_REDIS_PASSWORD`; leave
`ID_REDIS_HOST` empty to run without it.

## First deployment

The repository is private, so the server needs to be able to read it: give it
a deploy key of its own, without write access.

```sh
git clone git@github.com:a1i6ek/id.git && cd id
make env-prod        # .env.prod from .env.example: production mode, its own key, private
$EDITOR .env.prod
make start-prod      # builds, starts, waits until healthy
```

`.env.prod` is the server's one file of settings: Docker builds the apps
with the addresses in it and hands the rest to the API, which
`docker-compose.prod.yml` holds to production mode (`ID_ENV=production`),
whatever the file says. `make start-prod` refuses to start while an address
is still `example.com` or not https. `.env.example` explains each setting.
On a server set at least:

| Setting                                 | To                                                                                             |
| --------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ID_ISSUER`                             | `https://id.example.com`                                                                       |
| `ID_ADMIN_URL`                          | `https://admin.example.com`                                                                    |
| `ID_SECRET_KEY`                         | `openssl rand -base64 32` — back it up, keep it forever                                        |
| `ID_DB_DSN`, `ID_DB_MIGRATE_DSN`        | as above                                                                                       |
| `ID_REDIS_HOST`, `ID_REDIS_PASSWORD`    | your Redis, or an empty host for none                                                          |
| `ID_ADMIN_MFA`                          | `required`                                                                                     |
| `ID_ORGANIZATION_*`, `ID_SMTP_*`, phone | your company, mail server and phone channels; the admin panel takes over each once saved there |

`ID_SECRET_KEY` unlocks the signing keys and every sealed secret: without
it every token and session is lost. The addresses are built into the apps,
so after changing `ID_ISSUER` or `ID_ADMIN_URL` rebuild
(`make start-prod`).

Then open `https://admin.example.com/new-super-admin` and make the first
administrator straight away: until someone has, whoever opens that page
first can.

The server refuses to start on plain http addresses other than localhost.
`ID_ALLOW_INSECURE_HTTP` lets plain http through for a test setup, with a
warning at every start; never set it on a real server. It never lets a weak
`ID_SECRET_KEY` through.

## nginx

One server block per site. The apps require `X-Real-IP`: it is how they,
the activity log and the rate limit know the caller.

```nginx
server {
    listen 443 ssl;
    http2 on;
    server_name id.example.com;            # admin.example.com: port 3001
    ssl_certificate     /etc/letsencrypt/live/id.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/id.example.com/privkey.pem;
    client_max_body_size 1m;

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

WhatsApp's webhook is `https://id.example.com/webhooks/whatsapp`; its verify
token and app secret are on the admin panel's Phone page.

## Updating

```sh
git pull
make db-backup               # first, always
make start-prod              # rebuilds what changed, migrates the database on start
```

### From Auth: `compose.yaml` and `AUTH_` settings

The project is now named ID, and the stack no longer runs Postgres or Redis.
Before pulling, dump the old database, then restore it into the server's own:

```sh
docker compose -f compose.yaml --env-file compose.env exec -T postgres \
  pg_dump -U auth -d auth --format=custom --no-owner >auth.dump
docker compose -f compose.yaml --env-file compose.env down
git pull
pg_restore -d "postgres://id:…@localhost:5432/id" --no-owner --no-acl auth.dump
```

Then write `.env.prod` from `compose.env`. Every setting is renamed from `AUTH_`
to `ID_` (`sed 's/^AUTH_/ID_/'`); `PUBLIC_URL` is `ID_ISSUER` and
`ADMIN_URL` is `ID_ADMIN_URL`. Keep the secret key exactly. Point nginx at
3000 and 3001, with `X-Real-IP`.

What the rename changes for those already using it:

- **Everyone signs in again**, once: the cookies are named `id_…`.
- **The system APIs are `urn:id:admin-api` and `urn:id:account-api`**; the
  server renames them on start. An application asking for `resource=urn:auth:…`
  has to ask for the new name.
- **Metrics are `id_…`**, not `auth_…`: update Prometheus' rules and
  dashboards.
- **Redis keys start `id:`**; the old ones expire on their own.
- **The console is the admin app** (`web/admin`, image `id-admin`, compose
  service `admin`); its saved translations move over when the server migrates.
- **An SSO domain still being proved** needs its TXT record at
  `_id-challenge.<domain>`. Proved domains stay proved.

### From a version before 2026-12-02

- **The API has one port** (ADR 0016), 8080, and the admin API is on it. Never
  publish it. A firewall rule on 8081 protects nothing now, and a proxy sent
  straight to the API must refuse `/api/v1/admin`. Remove `ID_ADMIN_ADDR`,
  which does nothing: the server warns while it is set.
- **Outside containers, `ID_ADDR` is `127.0.0.1:8080` by default.** If it is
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

The server refuses to start with a weak `ID_SECRET_KEY`, whatever else is set: a
key made only of hex digits needs at least 64 characters, and any other key at
least 43 characters and 16 distinct ones. A key made with `openssl rand -base64
32` (as `.env.example` says) or `openssl rand -hex 32` passes. The key
cannot be changed: under a new one nothing stored opens, so an installation
with a weak key starts again with a fresh database.

## Rotating the secret key

`ID_SECRET_KEY` seals every stored secret. To replace it, say after a
suspected leak (ADR 0007):

1. `make db-backup`.
2. In `.env.prod`, move the current key into `ID_OLD_SECRET_KEYS` and set a new
   `ID_SECRET_KEY` (`openssl rand -base64 32`).
3. `make start-prod`: the server seals new secrets under the new key and still
   opens the old ones.
4. `scripts/compose.sh prod exec api /app/id keys reseal`: it seals every stored secret
   again under the new key, in batches, and says how many in each table. It
   can be stopped and run again.
5. Empty `ID_OLD_SECRET_KEYS` and `make start-prod` again. The old key opens
   nothing any more.

## Backups

`make db-backup` runs `pg_dump` against the database in `.env.prod` (as
`ID_DB_MIGRATE_DSN` when set) and writes `backups/id-<time>.dump`,
keeping the newest 14 (`KEEP=30 make db-backup` for more). Run it from cron,
and copy the dumps off the machine: they hold every user and every sealed
secret.

```
15 3 * * * cd /srv/id && make db-backup >>/var/log/id-backup.log 2>&1
```

Restoring is in the comment at the top of `scripts/db-backup.sh`.

## Checking it

```sh
make docker-ps                         # every container healthy
make docker-logs service=api           # the API's log
curl -sI https://id.example.com/.well-known/openid-configuration   # 200, with HSTS
```

Prometheus scrapes `127.0.0.1:9464/metrics` (`ID_METRICS_ADDR`), on this
machine only.
