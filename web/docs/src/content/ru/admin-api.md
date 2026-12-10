---
title: Admin API из программы
description: Дайте сервису, скрипту или агенту собственный токен для API администрирования — только с нужными правами — и управляйте с его помощью пользователями, ролями и приложениями.
section: guides
order: 1
icon: ri-terminal-box-line
---

Программа, управляющая сервером, — синхронизация с HR-системой, скрипт подготовки учётных записей, инструмент поддержки — не должна входить как человек. Она получает собственное **приложение `machine`**, ей разрешается **Admin API** с нужными правами в виде scopes, и она запрашивает токен через `client_credentials`.

```text
Программа → POST https://id.example.com/oauth2/token        (client_credentials, resource=urn:id:admin-api)
          ← access token, 15 минут, scopes = её права
Программа → GET  https://admin.example.com/api/v1/admin/…   (Authorization: Bearer …)
```

Токены выдаёт **issuer** (адрес приложения входа); API администрирования отвечает по адресу **панели администратора**.

## 1. Создайте приложение

В панели администратора: **Applications → Create → Server or service**. Панель создаёт пару ключей в вашем браузере, регистрирует открытую половину и предлагает скачать закрытую — сервер её никогда не видит. Или используйте встроенное приложение **`admin-cli`**, созданное для этого: оно создаётся без ключа, поэтому сгенерируйте или зарегистрируйте ключ в его разделе Credentials.

Через сам API администрирования (супер-админом или другой программой с `applications.write`):

```bash
curl -s https://admin.example.com/api/v1/admin/applications \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{"profile": "machine", "name": "HR sync"}'
# → {"application": {"id": "…", "client_id": "hr-sync-…"}, "client_secret": "…"}
```

## 2. Разрешите ему Admin API

В разделе приложения **API access** разрешите **Admin API** (`urn:id:admin-api`) и отметьте нужные права — и ничего больше. Через API — по id scopes:

```bash
# Admin API и его scopes
curl -s "https://admin.example.com/api/v1/admin/apis?search=admin" -H "Authorization: Bearer $ADMIN_TOKEN"

curl -s -X PUT https://admin.example.com/api/v1/admin/applications/$APP_ID/apis/$ADMIN_API_ID \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{"scopes": ["<id of users.read>", "<id of users.write>", "<id of role_assignments.write>"]}'
```

> [!WARNING]
> Разрешить приложению системный API может только супер-админ — и только он может это разрешение отозвать.

## 3. Получите токен

```bash
TOKEN=$(curl -s https://id.example.com/oauth2/token \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d grant_type=client_credentials \
  -d resource=urn:id:admin-api \
  -d scope="users.read users.write role_assignments.write" \
  | jq -r .access_token)
```

С ключом вместо секрета отправьте подписанный assertion ([Получение токена](/ru/tokens#with-a-private-key-private_key_jwt)). Токен живёт не дольше **15 минут** и не имеет refresh token: запрашивайте новый, когда старый истекает. Без `scope` он несёт все scopes Admin API, разрешённые приложению.

## 4. Вызывайте API администрирования

```bash
curl -s "https://admin.example.com/api/v1/admin/users?search=grace" -H "Authorization: Bearer $TOKEN"
```

Scopes токена — это права вызывающего, они проверяются при каждом вызове; scopes, которые приложению больше не разрешены, отбрасываются сразу, даже у действующего токена. Токен отклоняется с `401 token_refused` (и `WWW-Authenticate: Bearer error="invalid_token"`), если он недействителен, истёк, выдан для другого API или его приложение лишилось Admin API.

## Что может токен

Вызывающий с токеном действует как **сервисный администратор** со своими правами. Ему доступен каждый endpoint, защищённый правом, — пользователи, роли, приложения, API, сценарии входа, языки, провайдеры, организация и журнал событий. Ему **никогда** не доступны:

- endpoints о вошедшем администраторе (`/me`, `/mfa`, `/sessions`);
- endpoints супер-админа: администраторы, роли администраторов, безопасность, почта, телефон, одноразовые коды и ключи подписи.

Каждое изменение, сделанное токеном, записывается в журнал событий под именем его приложения.

## Примеры

### Создать пользователя и выдать роль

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

### Заблокировать уволившегося

```bash
curl -s -X PUT https://admin.example.com/api/v1/admin/users/$USER_ID/block -H "Authorization: Bearer $TOKEN"
```

Блокировка за один шаг завершает сессии, токены, устройства, ссылки и коды из писем и ожидающие входы; `DELETE /api/v1/admin/users/:id/block` снимает блокировку.

### На Go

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
	// Клиент сам запрашивает новый токен, когда старый истекает.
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

### На TypeScript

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
