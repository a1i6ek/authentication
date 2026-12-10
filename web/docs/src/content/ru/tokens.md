---
title: Получение токена
description: Все способы получить access token — для человека через authorization code с PKCE, для сервиса через client credentials, для устройства, обновлением и обменом.
section: auth
order: 1
icon: ri-key-2-line
---

Токены выдаёт провайдер по адресу приложения входа (issuer). Какой grant использовать, зависит от того, для кого токен:

| Токен для…                                    | Grant                                                      | Профиль приложения                |
| --------------------------------------------- | ---------------------------------------------------------- | --------------------------------- |
| Человека в браузере или мобильном приложении  | [Authorization code с PKCE](#authorization-code-with-pkce) | `web`, `spa`, `native`, `desktop` |
| Человека на телевизоре или в командной строке | [Авторизация устройства](#device-authorization)            | `desktop`                         |
| Сервиса, действующего от своего имени         | [Client credentials](#client-credentials)                  | `machine`                         |
| Того же человека, позже                       | [Refresh token](#refreshing-a-token)                       | Любое с `refresh_token`           |
| Того же человека, для другого API             | [Обмен токена](#token-exchange)                            | `web`, `machine`                  |

Ответ с токеном всегда одной формы:

```json
{
	"access_token": "eyJhbGciOiJSUzI1NiIsImtpZCI6…",
	"token_type": "Bearer",
	"expires_in": 3600,
	"refresh_token": "Xq2…",
	"id_token": "eyJhbGciOiJSUzI1NiIs…",
	"scope": "openid profile email orders:read"
}
```

`refresh_token` приходит только с `offline_access` и только приложению, которому разрешено обновление; `id_token` — только с `openid`.

## Перед началом

Приложение регистрируется в панели администратора (Applications → Create) или через API администрирования ([Регистрация](/ru/registration#applications)). Вам понадобятся:

- его **client ID**;
- его **redirect URI**, точно как зарегистрирован;
- для приложения `web` или `machine` — его **client secret** или **закрытый ключ**;
- для токена к API — **идентификатор** этого API (его `resource`) и scopes, разрешённые приложению.

## Authorization code с PKCE {#authorization-code-with-pkce}

Способ, которым любое приложение выполняет вход человека. **PKCE с `S256` обязателен для каждого клиента**, в том числе конфиденциального.

### 1. Создайте verifier и challenge

```bash
CODE_VERIFIER=$(openssl rand -base64 48 | tr -d '=+/' | cut -c1-64)
CODE_CHALLENGE=$(printf '%s' "$CODE_VERIFIER" | openssl dgst -sha256 -binary | openssl base64 | tr '+/' '-_' | tr -d '=')
STATE=$(openssl rand -hex 16)
NONCE=$(openssl rand -hex 16)
```

```ts
// В браузере или Node 20+
const bytes = crypto.getRandomValues(new Uint8Array(32));
const verifier = btoa(String.fromCharCode(...bytes)).replace(
	/[+/=]/g,
	(c) => ({ '+': '-', '/': '_', '=': '' })[c]!
);
const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(verifier));
const challenge = btoa(String.fromCharCode(...new Uint8Array(digest)))
	.replace(/\+/g, '-')
	.replace(/\//g, '_')
	.replace(/=+$/, '');
```

Сохраните verifier, `state` и `nonce` там, где их найдёт обработчик callback (серверная сессия или `sessionStorage` в SPA).

### 2. Отправьте браузер на endpoint авторизации {#2-send-the-browser-to-the-authorization-endpoint}

```http
GET https://id.example.com/oauth2/authorize
  ?response_type=code
  &client_id=shop-web
  &redirect_uri=https%3A%2F%2Fshop.example.com%2Fcallback
  &scope=openid%20profile%20email%20offline_access%20orders%3Aread
  &resource=https%3A%2F%2Forders.example.com
  &state=…&nonce=…
  &code_challenge=…&code_challenge_method=S256
```

| Параметр                | Обязателен | Что                                                                                                        |
| ----------------------- | ---------- | ---------------------------------------------------------------------------------------------------------- |
| `response_type`         | да         | `code`                                                                                                     |
| `client_id`             | да         | Client ID приложения                                                                                       |
| `redirect_uri`          | да         | Точно один из зарегистрированных URI. `http://127.0.0.1` desktop-приложения совпадает с любым портом       |
| `scope`                 | да         | Через пробел. `openid` — для ID-токена, `offline_access` — для refresh token, `roles` — для ролей человека |
| `state`                 | да         | Случайное значение; сравните его, когда браузер вернётся                                                   |
| `code_challenge`        | да         | SHA-256 от verifier, base64url                                                                             |
| `code_challenge_method` | да         | `S256`                                                                                                     |
| `nonce`                 | с `openid` | Случайное значение; ID-токен вернёт его                                                                    |
| `resource`              | нет        | Идентификатор одного API (RFC 8707). Без него access token выдаётся для самого приложения                  |
| `prompt`                | нет        | `login` — спросить снова, `none` — ошибка вместо страницы, `consent`                                       |
| `login_hint`            | нет        | Адрес для подстановки                                                                                      |
| `ui_locales`            | нет        | `en`, `ru`, … — язык страниц                                                                               |
| `max_age`               | нет        | Сколько секунд с последнего входа допустимо, прежде чем спросить снова                                     |

Человек входит на страницах входа (тем способом, который требует сценарий входа приложения), даёт согласие, если оно нужно, и возвращается:

```http
HTTP/1.1 302 Found
Location: https://shop.example.com/callback?code=Sp1…&state=…&iss=https%3A%2F%2Fid.example.com
```

Проверьте, что `state` ваш, а `iss` — это issuer. Отказ возвращается как `?error=access_denied&state=…`.

> [!NOTE]
> Объект `request` или параметр `registration` отклоняются, а не игнорируются. Чтобы параметры не попадали в адресную строку, отправьте запрос заранее (следующий раздел).

### Необязательно: сначала отправьте запрос (PAR)

Приложению `web` стоит отправлять запрос со своего сервера (RFC 9126), с аутентификацией, а браузер направлять только с handle:

```bash
curl -s https://id.example.com/oauth2/par \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d response_type=code -d redirect_uri="$REDIRECT_URI" \
  -d scope="openid profile email" -d state="$STATE" -d nonce="$NONCE" \
  -d code_challenge="$CODE_CHALLENGE" -d code_challenge_method=S256
```

```json
{ "request_uri": "urn:ietf:params:oauth:request_uri:6eS…", "expires_in": 90 }
```

Затем отправьте браузер на `/oauth2/authorize?client_id=…&request_uri=…`. Приложению можно сделать это обязательным (`require_pushed_authorization_requests`).

### 3. Обменяйте код

В течение двух минут, на endpoint токенов. Код используется один раз: повторное использование отзывает всё, что было выдано по первому.

```bash
# Web-приложение с client secret
curl -s https://id.example.com/oauth2/token \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d grant_type=authorization_code \
  -d code="$CODE" \
  -d redirect_uri="$REDIRECT_URI" \
  -d code_verifier="$CODE_VERIFIER"
```

```bash
# SPA, мобильное или desktop-приложение: без секрета, только client_id
curl -s https://id.example.com/oauth2/token \
  -d grant_type=authorization_code -d client_id="$CLIENT_ID" \
  -d code="$CODE" -d redirect_uri="$REDIRECT_URI" -d code_verifier="$CODE_VERIFIER"
```

Прежде чем доверять ID-токену, проверьте подпись (по JWKS), `iss`, `aud` (ваш client ID), `exp` и что `nonce` ваш.

> [!TIP]
> Браузерное приложение (SPA) вызывает endpoint токенов прямо со страницы: CORS на endpoints провайдера открыт. Запрос должен идти с одного из **разрешённых origins** приложения — по умолчанию это origins его redirect URI.

## Client credentials {#client-credentials}

Сервис без человека за ним — фоновая задача, платёжный сервис, агент — получает токен от своего имени. Это могут только приложения `machine`, и они получают **без refresh token** токены **не дольше 15 минут, ровно для одного API**: запрашивайте новый, когда старый истекает.

### С client secret

```bash
curl -s https://id.example.com/oauth2/token \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d grant_type=client_credentials \
  -d resource=https://orders.example.com \
  -d scope="orders:read orders:write"
```

```json
{
	"access_token": "eyJ…",
	"token_type": "Bearer",
	"expires_in": 900,
	"scope": "orders:read orders:write"
}
```

Без `scope` токен несёт scopes API по умолчанию, разрешённые приложению. Секрет отклоняется, если отправлен из браузера (запрос с `Origin`).

### С закрытым ключом (`private_key_jwt`) {#with-a-private-key-private_key_jwt}

Вариант по умолчанию для machine: панель создаёт пару ключей, закрытая половина остаётся у вас. Для каждого запроса подпишите новый JWT:

| Claim        | Значение                                          |
| ------------ | ------------------------------------------------- |
| `iss`, `sub` | Client ID                                         |
| `aud`        | Issuer, `https://id.example.com`                  |
| `exp`        | Не более чем на пять минут вперёд                 |
| `jti`        | Уникальный: каждый assertion принимается один раз |
| `iat`        | Необязательно                                     |

Подпись ES256, PS256 или RS256 (ключи RSA от 2048 до 4096 бит), с `kid` ключа в заголовке. Затем:

```bash
curl -s https://id.example.com/oauth2/token \
  -d grant_type=client_credentials \
  -d resource=urn:id:admin-api \
  -d client_assertion_type=urn:ietf:params:oauth:client-assertion-type:jwt-bearer \
  -d client_assertion="$ASSERTION"
```

```go
// Go, с github.com/golang-jwt/jwt/v5
claims := jwt.MapClaims{
	"iss": clientID, "sub": clientID, "aud": issuer,
	"exp": time.Now().Add(time.Minute).Unix(), "iat": time.Now().Unix(),
	"jti": uuid.NewString(),
}
token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
token.Header["kid"] = keyID
assertion, err := token.SignedString(privateKey)
```

Запрос аутентифицируется только одним способом: секретом _или_ assertion, никогда обоими.

## Авторизация устройства {#device-authorization}

Для телевизора или терминала без браузера (RFC 8628). Приложение — `desktop`.

```bash
curl -s https://id.example.com/oauth2/device_authorization \
  -d client_id="$CLIENT_ID" -d scope="openid profile offline_access"
```

```json
{
	"device_code": "GmRhm…",
	"user_code": "WDJB-MJHT",
	"verification_uri": "https://id.example.com/device",
	"verification_uri_complete": "https://id.example.com/device?user_code=WDJB-MJHT",
	"expires_in": 300,
	"interval": 5
}
```

Покажите человеку `user_code` и `verification_uri` (или QR-код `verification_uri_complete`) и опрашивайте каждые `interval` секунд:

```bash
curl -s https://id.example.com/oauth2/token \
  -d grant_type=urn:ietf:params:oauth:grant-type:device_code \
  -d device_code="$DEVICE_CODE" -d client_id="$CLIENT_ID"
```

Пока человек не разрешил, ответ — `{"error":"authorization_pending"}`; `slow_down` — увеличьте интервал на пять секунд; `access_denied` и `expired_token` завершают процесс.

## Обновление токена {#refreshing-a-token}

Если выдан `offline_access`, ответ содержит refresh token. Каждое обновление **меняет** его: в следующий раз используйте новый.

```bash
curl -s https://id.example.com/oauth2/token \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d grant_type=refresh_token -d refresh_token="$REFRESH_TOKEN"
```

Refresh token, использованный дважды, отзывает всё своё семейство — все токены, ведущие к тому же входу, — если только второе использование не пришло в течение 30 секунд: тогда оно получает того же преемника (так две вкладки, обновляющие одновременно, не выводят человека из системы). Отказ в обновлении — `invalid_grant`; его `error_description` равен `the account is blocked`, если администратор заблокировал человека.

## Обмен токена {#token-exchange}

Сервис, получивший токен человека, может обменять его на токен к другому API, действуя от имени того же человека (RFC 8693). Это возможно, только если администратор добавил правило для этого API (APIs → API → Token exchange).

```bash
curl -s https://id.example.com/oauth2/token \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d grant_type=urn:ietf:params:oauth:grant-type:token-exchange \
  -d subject_token="$USER_ACCESS_TOKEN" \
  -d subject_token_type=urn:ietf:params:oauth:token-type:access_token \
  -d resource=https://reports.example.com
```

В ответ приходит access token (об этом говорит `issued_token_type`), никогда не refresh token. Его `sub` — человек, `act.sub` — сервис; его scopes не превышают того, что было у переданного токена и что разрешает правило, и истекает он не позже переданного токена.

## Использование токена

Передавайте access token как bearer-токен. Другие схемы не принимаются.

```bash
curl -s https://orders.example.com/orders -H "Authorization: Bearer $ACCESS_TOKEN"
curl -s https://id.example.com/oauth2/userinfo -H "Authorization: Bearer $ACCESS_TOKEN"
```

Access token — это JWT (`typ: at+jwt`), claims которого говорят, кто и что:

```json
{
	"iss": "https://id.example.com",
	"sub": "4b2f8f0e-6d5c-4a8e-9a57-1d2f5f0b9c11",
	"aud": "https://orders.example.com",
	"azp": "shop-web",
	"client_id": "shop-web",
	"scope": "openid profile orders:read",
	"iat": 1765396400,
	"exp": 1765400000,
	"roles": ["editor"],
	"global_roles": ["staff"]
}
```

`roles` и `global_roles` появляются, только если запрошен scope `roles` и приложение передаёт роли ([Роли](/ru/roles#roles-in-tokens)). Как API проверяет токен — в разделе [Проверка токенов](/ru/validating-tokens).

## Отзыв токена

```bash
curl -s https://id.example.com/oauth2/revoke \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d token="$REFRESH_TOKEN" -d token_type_hint=refresh_token
```

Отзыв refresh token завершает его семейство; ответ `200`, был ли токен действующим или нет (RFC 7009). Чтобы человек вышел и со страниц входа, отправьте браузер на `/oauth2/logout` ([Сессии](/ru/sessions#signing-out)).
