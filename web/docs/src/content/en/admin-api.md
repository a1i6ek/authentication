---
title: Admin API from a program
description: Give a service, a script or an agent its own token for the admin API, with only the permissions it needs, and manage users, roles and applications with it.
section: guides
order: 1
icon: ri-terminal-box-line
---

A program managing the server — an HR sync, a provisioning script, a support tool — should not sign in as a person. It gets its own **`machine` application**, is allowed the **Admin API** with the permissions it needs as scopes, and asks for a token with `client_credentials`.

```text
Program → POST https://id.example.com/oauth2/token        (client_credentials, resource=urn:id:admin-api)
        ← access token, 15 minutes, scopes = its permissions
Program → GET  https://admin.example.com/api/v1/admin/…   (Authorization: Bearer …)
```

Tokens come from the **issuer** (the sign-in app's address); the admin API answers on the **admin panel's** address.

## 1. Make the application

In the admin panel: **Applications → Create → Server or service**. The panel makes a key pair in your browser, registers the public half, and has you download the private half — the server never sees it. Or use the built-in **`admin-cli`** application, made for this: it starts with no key, so generate or register one under its Credentials.

Through the admin API itself (by a super admin, or another program with `applications.write`):

```bash
curl -s https://admin.example.com/api/v1/admin/applications \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{"profile": "machine", "name": "HR sync"}'
# → {"application": {"id": "…", "client_id": "hr-sync-…"}, "client_secret": "…"}
```

## 2. Allow it the Admin API

Under the application's **API access**, allow **Admin API** (`urn:id:admin-api`) and tick the permissions it needs — nothing more. Through the API, by the scopes' ids:

```bash
# The Admin API and its scopes
curl -s "https://admin.example.com/api/v1/admin/apis?search=admin" -H "Authorization: Bearer $ADMIN_TOKEN"

curl -s -X PUT https://admin.example.com/api/v1/admin/applications/$APP_ID/apis/$ADMIN_API_ID \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{"scopes": ["<id of users.read>", "<id of users.write>", "<id of role_assignments.write>"]}'
```

> [!WARNING]
> Allowing an application a system API is a super admin's alone, and so is taking it away.

## 3. Get a token

```bash
TOKEN=$(curl -s https://id.example.com/oauth2/token \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d grant_type=client_credentials \
  -d resource=urn:id:admin-api \
  -d scope="users.read users.write role_assignments.write" \
  | jq -r .access_token)
```

With a key instead of a secret, send a signed assertion ([Getting a token](/en/tokens#with-a-private-key-private_key_jwt)). The token lives at most **15 minutes** and has no refresh token: ask again as it runs out. Without `scope`, it carries every Admin API scope the application is allowed.

## 4. Call the admin API

```bash
curl -s "https://admin.example.com/api/v1/admin/users?search=grace" -H "Authorization: Bearer $TOKEN"
```

The token's scopes are the caller's permissions, checked on every call; scopes the application is no longer allowed are dropped at once, even from a live token. A token is refused with `401 token_refused` (and `WWW-Authenticate: Bearer error="invalid_token"`) when it is invalid, expired, for another API, or its application has lost the Admin API.

## What a token may do

A token caller acts as a **service administrator** with its permissions. It can reach every endpoint guarded by a permission — users, roles, applications, APIs, login flows, languages, providers, the organisation and the activity log. It can **never** reach:

- the endpoints about the signed-in administrator (`/me`, `/mfa`, `/sessions`);
- the super admin's endpoints: administrators, administrator roles, security, mail, phone, one-time codes and signing keys.

Every change a token makes is recorded in the activity log under its application's name.

## Examples

### Create a user and give them a role

```bash
USER_ID=$(curl -s https://admin.example.com/api/v1/admin/users \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"email": "grace@example.com", "is_email_verified": true, "first_name": "Grace", "last_name": "Hopper"}' \
  | jq -r .user.id)

ROLE_ID=$(curl -s "https://admin.example.com/api/v1/admin/user-roles?search=editor" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.roles[0].id')

curl -s https://admin.example.com/api/v1/admin/users/$USER_ID/role-mappings \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d "{\"roles\": [\"$ROLE_ID\"]}"
```

### Block someone who left

```bash
curl -s -X PUT https://admin.example.com/api/v1/admin/users/$USER_ID/block -H "Authorization: Bearer $TOKEN"
```

Blocking ends their sessions, tokens, devices, emailed links and codes, and waiting sign-ins in one step; `DELETE /api/v1/admin/users/:id/block` unblocks.

### In Go

```go
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"golang.org/x/oauth2/clientcredentials"
)

func main() {
	config := clientcredentials.Config{
		ClientID:       "hr-sync-3f9a1c",
		ClientSecret:   "…",
		TokenURL:       "https://id.example.com/oauth2/token",
		Scopes:         []string{"users.read"},
		EndpointParams: map[string][]string{"resource": {"urn:id:admin-api"}},
	}
	// The client asks for a new token whenever the last one runs out.
	client := config.Client(context.Background())

	response, err := client.Get("https://admin.example.com/api/v1/admin/users?limit=10")
	if err != nil {
		panic(err)
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(response.Body)
	fmt.Println(response.Status, string(body))
}
```

### In TypeScript

```ts
const issuer = 'https://id.example.com';
const admin = 'https://admin.example.com/api/v1/admin';

async function token(): Promise<string> {
	const response = await fetch(`${issuer}/oauth2/token`, {
		method: 'POST',
		headers: {
			'content-type': 'application/x-www-form-urlencoded',
			authorization: `Basic ${btoa(`${process.env.CLIENT_ID}:${process.env.CLIENT_SECRET}`)}`
		},
		body: new URLSearchParams({ grant_type: 'client_credentials', resource: 'urn:id:admin-api' })
	});
	if (!response.ok) throw new Error(`token: ${response.status}`);
	return (await response.json()).access_token;
}

const users = await fetch(`${admin}/users?search=grace`, {
	headers: { authorization: `Bearer ${await token()}` }
}).then((response) => response.json());
```
