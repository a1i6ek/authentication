# Deploying ID on a server

One Linux machine. Docker runs the API and the two apps
(`docker-compose.yml`); Postgres, Redis, nginx and Prometheus are the
server's own, installed and run however you like.

```
internet ─▶ nginx (TLS) ─▶ 127.0.0.1:3000  id-app    ─┐
                       └─▶ 127.0.0.1:3001  admin-app ─┴▶ id-server:8080
                                                              │
          Postgres, Redis on the host (host.docker.internal) ◀┘
          Prometheus scrapes 127.0.0.1:9464
```

- **A network of their own.** The three containers share the `id` network
  (172.30.0.0/24). The apps and the metrics are published on the host's
  loopback alone, so `docker ps` lists them; nginx reaches the apps there.
- **The API is published nowhere.** Port 8080 carries the admin API and must
  never be reachable from outside (ADR 0016): only the two apps reach it,
  over the network. The compose file fixes it whatever `.env.prod` says.
- **The API believes only the apps** about who is calling
  (`ID_TRUSTED_PROXIES`, fixed to their two addresses), and the apps believe
  only nginx's `X-Real-IP`.
- **Postgres and Redis are the host's,** reached at `host.docker.internal`,
  so `.env.prod` names that host, not `localhost`.
- **Containers** run as unprivileged users with no capabilities, read-only
  filesystems, `no-new-privileges`, memory and process limits, and capped
  logs.

## What you need

- Docker Engine with the Compose plugin, and git.
- PostgreSQL 14+ and, optionally, Redis 6.2+, both reachable from the
  containers (below).
- nginx, with certificates for two names: the sign-in pages (the issuer,
  such as `id.example.com`) and the panel (`admin.example.com`).
- A firewall that lets in 22, 80 and 443 only:
  `sudo ufw allow OpenSSH && sudo ufw allow 80,443/tcp && sudo ufw enable`
  (behind Cloudflare, 80 and 443 from its ranges alone: below).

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
ID_DB_MIGRATE_DSN=postgres://id:…@host.docker.internal:5432/id?sslmode=disable
ID_DB_DSN=postgres://id_app:…@host.docker.internal:5432/id?sslmode=disable
ID_REDIS_HOST=host.docker.internal
ID_REDIS_USERNAME=id
ID_REDIS_PASSWORD=…
```

Use hex passwords: a `/` or `+` makes the URL unparseable. Give the server a
Redis user of its own, held to its prefix and kept from `FLUSHALL`, `KEYS`
and the like, in `redis.conf`:

```text
user default off
user id on >… ~id:* &* +@all -@dangerous
```

`~id:*` is `ID_REDIS_PREFIX`'s default: change both together. With only
`requirepass`, set the password and leave `ID_REDIS_USERNAME` empty. Leave `ID_REDIS_HOST` empty to run without Redis.

The containers come from 172.30.0.0/24, so Postgres and Redis have to listen
beyond loopback, and the firewall lets in that network alone:

```sh
# postgresql.conf: listen_addresses = '*'
# pg_hba.conf:     host  id  all  172.30.0.0/24  scram-sha-256
# redis.conf:      bind 0.0.0.0, with requirepass set
sudo ufw allow from 172.30.0.0/24 to any port 5432,6379 proto tcp
```

ufw's default denies everyone else, so neither is on the internet.

## First deployment

The repository is private, so the server needs to be able to read it: give it
a deploy key of its own, without write access.

```sh
git clone git@github.com:a1i6ek/id.git && cd id
cp .env.example .env.prod && chmod 600 .env.prod
$EDITOR .env.prod
docker compose up -d --build --wait   # or: make docker-up
```

`.env.prod` is the server's one file of settings (no `.env.local` there:
the scripts would read it instead). `docker-compose.yml` includes the
stack (`docker-compose.stack.yml`) with it, so a plain `docker compose up`
builds the apps with the addresses in it and hands the rest to the API, `MODE` included: `prod`
on a server (the default when unset). The server refuses `MODE=dev` unless
every address is on the machine itself.
`.env.example` lists each one with its default. On a server set at least:

| Setting                                   | To                                                                                             |
| ----------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ID_ISSUER`                               | `https://id.example.com`                                                                       |
| `ID_ADMIN_URL`                            | `https://admin.example.com`                                                                    |
| `ID_SECRET_KEY`                           | `openssl rand -base64 32` — back it up, keep it forever                                        |
| `ID_DB_DSN`, `ID_DB_MIGRATE_DSN`          | as above                                                                                       |
| `ID_REDIS_HOST`, `_USERNAME`, `_PASSWORD` | your Redis and the server's user in it, as above, or an empty host for none                    |
| `ID_ADMIN_MFA`                            | `required`                                                                                     |
| `ID_ORGANIZATION_*`, `ID_SMTP_*`, phone   | your company, mail server and phone channels; the admin panel takes over each once saved there |

`ID_SECRET_KEY` unlocks the signing keys and every sealed secret: without
it every token and session is lost. The addresses are built into the apps,
so after changing `ID_ISSUER` or `ID_ADMIN_URL` rebuild
(`docker compose up -d --build`).

Then open `https://admin.example.com/new-super-admin` and make the first
administrator straight away: until someone has, whoever opens that page
first can.

The server refuses to start on plain http addresses other than localhost.
`ID_ALLOW_INSECURE_HTTP` lets plain http through for a test setup, with a
warning at every start; never set it on a real server. It never lets a weak
`ID_SECRET_KEY` through.

## nginx

One server block per site. The apps require `X-Real-IP`: it is how they,
the activity log and the rate limit know the caller. Never set
`ID_ADDRESS_HEADER` on a server: empty, it makes every caller nginx.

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

An app opened at `127.0.0.1:3000` directly, past nginx, answers 500: no
`X-Real-IP`. Test through the domain, or send one:
`curl -H 'X-Real-IP: 192.0.2.1' http://127.0.0.1:3000/login`.

## Behind Cloudflare

Cloudflare's proxy in front of nginx needs four things, or every caller
looks like a Cloudflare server (one shared rate limit, a wrong activity
log) or sign-in breaks.

**The caller's address.** nginx takes it from `CF-Connecting-IP`, believed
only from Cloudflare's ranges; `X-Real-IP $remote_addr` then carries it on
unchanged. Rerun now and then: the ranges change, rarely.

```sh
{ for ip in $(curl -fsS https://www.cloudflare.com/ips-v4) $(curl -fsS https://www.cloudflare.com/ips-v6); do
    echo "set_real_ip_from $ip;"
  done
  echo "real_ip_header CF-Connecting-IP;"
} | sudo tee /etc/nginx/conf.d/cloudflare-real-ip.conf
sudo nginx -t && sudo systemctl reload nginx
```

**Only Cloudflare reaches nginx.** Otherwise the server's address skips it.
In place of `ufw allow 80,443/tcp`:

```sh
for ip in $(curl -fsS https://www.cloudflare.com/ips-v4) $(curl -fsS https://www.cloudflare.com/ips-v6); do
  sudo ufw allow proto tcp from "$ip" to any port 80,443
done
```

Or turn on Authenticated Origin Pulls and have nginx require Cloudflare's
client certificate.

**TLS: Full (strict),** with a Cloudflare Origin CA certificate in nginx for
both names. Never Flexible: Cloudflare would reach nginx over plain http
while the apps are built for https.

**Nothing that rewrites pages or challenges programs:**

- Rocket Loader and Email Address Obfuscation off: they inject scripts the
  pages' CSP refuses.
- No bot challenge where a program calls: a WAF skip rule for `/oauth2/*`,
  `/.well-known/*`, `/api/*` and `/webhooks/whatsapp`, or Bot Fight Mode off.
- No Cache Everything rule: pages are `no-store`, which Cloudflare respects.

Both names proxied (orange cloud). Universal SSL covers one level only, so
name the panel `admin-id.example.com`, not `admin.id.example.com`.
Cloudflare Access in front of the panel's name keeps its sign-in page to
your team.

## Updating

```sh
git pull
make db-backup               # first, always
make docker-up               # rebuilds what changed, migrates the database on start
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
- **The console is the admin app** (`web/admin`, image `admin-app`, compose
  service `admin-app`); its saved translations move over when the server migrates.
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
3. `make docker-up`: the server seals new secrets under the new key and still
   opens the old ones.
4. `docker compose exec id-server /app/id keys reseal`: it seals every stored secret
   again under the new key, in batches, and says how many in each table. It
   can be stopped and run again.
5. Empty `ID_OLD_SECRET_KEYS` and `make docker-up` again. The old key opens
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
make docker-ps                         # every container healthy, with its address
make docker-logs service=id-server           # the API's log
curl -sI https://id.example.com/.well-known/openid-configuration   # 200, with HSTS
```

Prometheus scrapes `127.0.0.1:9464/metrics` (`ID_METRICS_ADDR`), on this
machine only.
