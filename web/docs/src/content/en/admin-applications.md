---
title: 'Admin API: applications and APIs'
description: Endpoints for applications, their secrets and the APIs they may call, and for APIs, their scopes, introspectors and token-exchange rules.
section: reference
order: 5
icon: ri-apps-line
---

On `https://admin.example.com/api/v1/admin`, with a session cookie or an Admin API token.

## Applications

The application routes need `applications.read` **for some application**; each then checks the one asked for, so an administrator holding it for one application sees and changes that one only.

| Endpoint                                                | Permission                         | What                                                                                                    |
| ------------------------------------------------------- | ---------------------------------- | ------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/applications`                        | `applications.read`                | The applications the caller may see: `search`, `profile`, `enabled`, `limit` (≤ 500), `offset`          |
| `POST /api/v1/admin/applications`                       | `applications.write` (whole panel) | `{"profile", "name", "redirect_uris"}` and anything else to set; `201 {"application", "client_secret"}` |
| `GET /api/v1/admin/applications/:id`                    | `applications.read`                | One application, with all its settings                                                                  |
| `PATCH /api/v1/admin/applications/:id`                  | `applications.write`               | Changes what the body names; the rest is kept                                                           |
| `DELETE /api/v1/admin/applications/:id`                 | `applications.write` (whole panel) | Deletes it and everything it issued                                                                     |
| `POST /api/v1/admin/applications/:id/secret`            | `applications.write`               | A new client secret, shown once; `{"overlap_seconds"}` lets the old one keep working up to a week       |
| `DELETE /api/v1/admin/applications/:id/secret/previous` | `applications.write`               | Stops the old secret now                                                                                |
| `GET /api/v1/admin/applications/:id/apis`               | `applications.read`                | The APIs it may call, and with which scopes                                                             |
| `PUT /api/v1/admin/applications/:id/apis/:api`          | `applications.write`               | `{"scopes": [<scope ids>]}`: allows it an API (a system API: super admin only)                          |
| `DELETE /api/v1/admin/applications/:id/apis/:api`       | `applications.write`               | Takes the API away                                                                                      |
| `POST /api/v1/admin/applications/:id/token-preview`     | `applications.read`                | `{"user_id", "audience", "scope"}`: what a token would carry, and why                                   |
| `GET /api/v1/admin/applications/:id/logs`               | `applications.read`                | Its activity: sign-ins, tokens, changes                                                                 |
| `GET /api/v1/admin/applications/:id/logout-deliveries`  | `applications.read`                | The back-channel logout notices sent to it, and how each went                                           |

### Settings

What `POST` and `PATCH` take, named after RFC 7591. Every field may be left out: a new application takes its profile's defaults, and an update keeps what it has. A setting the profile does not allow is refused.

| Field                                                                                                 | What                                                                                                   |
| ----------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------ |
| `profile`                                                                                             | `web`, `spa`, `native`, `desktop` or `machine`; on create only                                         |
| `name`, `description`, `logo_url`, `website_url`, `privacy_url`, `terms_url`                          | How people see it on the sign-in pages                                                                 |
| `redirect_uris`, `post_logout_redirect_uris`                                                          | Exact URIs, up to 20 each                                                                              |
| `allowed_origins`                                                                                     | Origins its browser code may call the provider from                                                    |
| `token_auth_method`                                                                                   | `client_secret_basic`, `client_secret_post`, `private_key_jwt` or `none`, as the profile allows        |
| `jwks`, `jwks_uri`                                                                                    | Its public keys for `private_key_jwt`; giving one clears the other                                     |
| `grant_types`, `scopes`                                                                               | What it may use and ask for                                                                            |
| `access_token_lifetime`, `id_token_lifetime`, `refresh_token_lifetime`, `refresh_token_idle_lifetime` | Seconds; `0` is the default                                                                            |
| `assert_roles`, `require_role_assignment`                                                             | Roles in its tokens; refuse users with none of its roles ([Roles](/en/roles#roles-that-decide-access)) |
| `allow_registration`, `is_enabled`, `login_flow_id`                                                   | Sign-up, on/off, and its login flow (`""` for the default)                                             |
| `backchannel_logout_uri`                                                                              | Where to post logout tokens                                                                            |
| `require_pushed_authorization_requests`                                                               | Refuse a sign-in not pushed through `/oauth2/par`                                                      |
| `ios_app_ids`, `android_apps`, `allow_development_redirects`                                          | A mobile app's passkeys, and Expo Go's `exp://` while developing                                       |
| `id_token_signed_response_alg`                                                                        | `RS256`, `PS256` or `ES256`                                                                            |

## APIs

| Endpoint                                    | Permission                          | What                                                                                                                                 |
| ------------------------------------------- | ----------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `GET /api/v1/admin/apis`                    | `apis.read` or `applications.write` | The APIs and their scopes                                                                                                            |
| `POST /api/v1/admin/apis`                   | `apis.write`                        | Registers an API (below)                                                                                                             |
| `GET /api/v1/admin/apis/:id`                | `apis.read` or `applications.write` | One API                                                                                                                              |
| `PATCH /api/v1/admin/apis/:id`              | `apis.write`                        | Changes it; `scopes` replaces its scopes                                                                                             |
| `DELETE /api/v1/admin/apis/:id`             | `apis.write`                        | Removes it. The system APIs cannot be removed                                                                                        |
| `GET /api/v1/admin/apis/:id/applications`   | `apis.read` or `applications.write` | The applications allowed it, and their scopes                                                                                        |
| `GET /api/v1/admin/apis/:id/introspectors`  | `apis.read` or `applications.write` | The clients that may introspect its tokens                                                                                           |
| `PUT /api/v1/admin/apis/:id/introspectors`  | `apis.write`                        | `{"application_ids": […]}`: replaces them                                                                                            |
| `GET /api/v1/admin/apis/:id/exchange-rules` | `apis.read` or `applications.write` | Its token-exchange rules                                                                                                             |
| `PUT /api/v1/admin/apis/:id/exchange-rules` | `apis.write`                        | `{"rules": [{"application_id", "subject_application_id", "scopes"}]}`: who may exchange whose tokens for this API, with which scopes |
| `GET /api/v1/admin/apis/:id/logs`           | `apis.read`                         | Tokens issued for it                                                                                                                 |

```bash
curl -s https://admin.example.com/api/v1/admin/apis \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{
    "name": "Orders",
    "identifier": "https://orders.example.com",
    "signing_algorithm": "RS256",
    "token_lifetime": 3600,
    "allow_offline_access": true,
    "enforce_roles": false,
    "scopes": [
      { "name": "orders:read", "description": "Read orders", "is_default": true },
      { "name": "orders:write", "description": "Place and change orders", "is_default": false }
    ]
  }'
```

| Field                  | What                                                                            |
| ---------------------- | ------------------------------------------------------------------------------- |
| `identifier`           | Its `resource` and every token's `aud`: a URL or URN, unique, not changed later |
| `signing_algorithm`    | `RS256`, `PS256` or `ES256`: asymmetric, so the API never holds a signing key   |
| `token_lifetime`       | Seconds, 60 up to the server's maximum                                          |
| `allow_offline_access` | Whether tokens for it may come with a refresh token                             |
| `enforce_roles`        | Users get its scopes only through roles granting them                           |
| `scopes`               | `name`, `description`, `is_default` (in every token for it, unasked)            |
