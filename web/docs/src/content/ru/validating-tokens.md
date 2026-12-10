---
title: Проверка токенов
description: Как ваш API проверяет access token — локально по опубликованным ключам или спрашивая сервер, — и как приложение узнаёт, что человек вышел.
section: guides
order: 2
icon: ri-shield-check-line
---

API (resource server) регистрируется в панели администратора в разделе **APIs** с **идентификатором** — его `resource`, например `https://orders.example.com`. У каждого токена для него ровно такой `aud`. Проверить токен можно двумя способами:

|           | Локально, по JWT                                                      | Через introspection                                                             |
| --------- | --------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| Стоимость | Без вызовов: ключи кешируются                                         | Один вызов на токен (кешируйте ответ ненадолго)                                 |
| Отзыв     | Не виден, пока токен не истечёт (не более часа; 15 минут для machine) | Виден сразу: отозванный токен, завершённая сессия, заблокированный пользователь |
| Нужно     | JWKS                                                                  | Собственный конфиденциальный клиент API, указанный для него                     |

## Локально

Отклоните токен, если не выполнено хоть одно:

1. **Заголовок:** `typ` равен `at+jwt` (у ID-токена `JWT`, и он никогда не является access token); `alg` — тот, которым подписывает API (RS256, если не изменён), — никогда не `none`.
2. **Подпись** ключом, указанным в `kid`, из `https://id.example.com/.well-known/jwks.json`. Загружайте набор заново только для незнакомого `kid`, не чаще раза в минуту.
3. **`iss`** точно равен `https://id.example.com`.
4. **`aud`** содержит собственный идентификатор API.
5. **`exp`** в будущем (допустимое расхождение часов — не больше минуты), а `iat` — нет.
6. **`scope`** содержит то, что нужно маршруту.
7. Токен с **`act`** — это сервис, действующий от имени `sub` (обмен токена): решите, разрешает ли маршрут такой вызов.

```ts
// Node, с jose
import { createRemoteJWKSet, jwtVerify } from 'jose';

const issuer = 'https://id.example.com';
const keys = createRemoteJWKSet(new URL(`${issuer}/.well-known/jwks.json`));

export async function verify(token: string, scope: string) {
	const { payload } = await jwtVerify(token, keys, {
		issuer,
		audience: 'https://orders.example.com',
		typ: 'at+jwt',
		algorithms: ['RS256'],
		clockTolerance: 60
	});
	if (
		!String(payload.scope ?? '')
			.split(' ')
			.includes(scope)
	)
		throw new Error('insufficient_scope');
	return payload;
}
```

```go
// Go, с github.com/lestrrat-go/jwx/v3
keys, _ := jwk.NewCache(ctx, httprc.NewClient())
_ = keys.Register(ctx, issuer+"/.well-known/jwks.json")

token, err := jwt.Parse([]byte(raw),
	jwt.WithKeySet(keys.CachedSet(issuer+"/.well-known/jwks.json")),
	jwt.WithIssuer(issuer),
	jwt.WithAudience("https://orders.example.com"),
	jwt.WithAcceptableSkew(time.Minute),
)
```

Вкладка **Token validation** каждого API в панели администратора содержит такой код, собранный из его собственных настроек, для Spring Boot, Go, Python, JavaScript и SvelteKit.

## Через introspection {#by-introspection}

Создайте приложение `web` или `machine` для backend вашего API и укажите его в разделе API **Token introspection** (`PUT /api/v1/admin/apis/:id/introspectors`). Затем:

```bash
curl -s https://id.example.com/oauth2/introspect \
  -u "$API_CLIENT_ID:$API_CLIENT_SECRET" \
  -d token="$ACCESS_TOKEN"
```

```json
{
	"active": true,
	"iss": "https://id.example.com",
	"sub": "4b2f8f0e-6d5c-4a8e-9a57-1d2f5f0b9c11",
	"aud": ["https://orders.example.com"],
	"client_id": "shop-3f9a1c",
	"scope": "orders:read",
	"exp": 1765400000,
	"iat": 1765396400,
	"token_type": "Bearer"
}
```

Всё недействующее даёт `{"active": false}` без объяснения причины. `aud` и `scope` всё равно проверяйте. Собственное приложение токена тоже может его проверить. Отправьте `Accept: application/token-introspection+jwt`, чтобы получить подписанный ответ (RFC 9701): JWT с `typ` `token-introspection+jwt`, вашим client ID в `aud` и ответом в `token_introspection`.

## Уведомление о выходе {#being-told-of-a-logout}

Приложение с **`backchannel_logout_uri`** получает logout token, отправленный от сервера к серверу, когда завершается сессия, через которую в него был выполнен вход (OpenID Connect Back-Channel Logout): человек вышел, администратор завершил сессию, пароль изменён или сброшен, пользователь заблокирован или удалён.

```http
POST /backchannel-logout HTTP/1.1
Host: shop.example.com
Content-Type: application/x-www-form-urlencoded

logout_token=eyJhbGciOiJSUzI1NiIs…
```

Проверьте его как ID-токен (подпись, `iss`, `aud` — ваш client ID), убедитесь, что в нём есть событие back-channel и нет `nonce`, завершите свою сессию для его `sid` или `sub` и ответьте `200`. Любой ответ, кроме `4xx`, повторяется с растущими паузами в течение суток; одно и то же уведомление изредка может прийти дважды. Сессия, которая просто истекла, уведомлений не шлёт. Панель администратора показывает каждое уведомление в разделе приложения **Logouts** (`GET /api/v1/admin/applications/:id/logout-deliveries`).
