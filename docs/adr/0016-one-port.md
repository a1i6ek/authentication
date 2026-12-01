# 0016 One port for every API

- **Status:** Accepted (2026-12-01)

## Context

The server listened twice: `VARD_ADDR` for the provider and the account API,
and `VARD_ADMIN_ADDR` for the admin API. That meant two ports to configure,
check and keep free, and a different `API_URL` for each app.

The second listener kept the admin API off the public one. But browsers reach
neither: each app's server passes on only its own `API_PATHS`, and `web/id`'s
do not include the admin API. In the compose stack, both apps could already
reach both ports.

Each listener also had its own cookies (`Secure`, `__Host-`), CSRF origin,
HSTS and rate limits. Those belong to the sites, not to the ports.

## Decision

The server listens once, on `VARD_ADDR`, and both apps have the same
`API_URL`. `httpapi.New` sends `/api/v1/admin` and everything under it to the
admin router, and everything else to the public one. Each router keeps its
own cookies, CSRF origin, HSTS and rate limits. The health checks are on the
public router.

`VARD_ADDR` is `127.0.0.1:8080` by default, as the admin listener's address
was on loopback before. The container image sets `:8080`, and compose does not
publish it. `make dev` and `make start` always use loopback.

`VARD_ADMIN_ADDR` does nothing. A server that still has it starts, and warns.

## Alternatives rejected

- **One router with middleware per group.** A route in the wrong group would
  get the other site's cookies or origin, and what runs outside the groups,
  such as HSTS, would have to know both sites.
- **Keeping the admin listener as an option.** Two ways to run the server, to
  test and to document.
- **Refusing to start while `VARD_ADMIN_ADDR` is set.** Every installation
  would stop on upgrade over a setting that can be removed later.

## Consequences

- One port to configure and check, and one `API_URL`.
- The network can no longer tell the admin API apart by port. A firewall rule
  on 8081 protects nothing now. Publishing 8080 publishes the admin API,
  first-administrator setup included; a proxy sent straight to it must refuse
  `/api/v1/admin`.
- An installation without containers whose apps run on another machine must
  set `VARD_ADDR` to an internal interface.
- The apps' `API_PATHS` are what keep the admin API off the sign-in site, so
  tests hold that list, and the escaped paths that might get around it.
