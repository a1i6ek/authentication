---
title: Endpoints провайдера
description: Все endpoints OAuth 2.0 и OpenID Connect, с параметрами и ответами, по адресу issuer.
section: reference
order: 1
icon: ri-global-line
---

Все — по адресу issuer, `https://id.example.com`. Они следуют своим спецификациям: на вход формы, на выход JSON, ошибки OAuth (`{"error", "error_description"}`), а не problem details. CORS на них открыт, без учётных данных.

## Discovery и ключи

| Endpoint                                      | Что                                                                                                                 |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| `GET /.well-known/openid-configuration`       | Документ discovery: все endpoints, grants, scopes, claims и поддерживаемые алгоритмы                                |
| `GET /.well-known/jwks.json`                  | Открытые ключи, которыми подписаны токены (RS256, PS256, ES256). Кешируйте; загружайте заново для незнакомого `kid` |
| `GET /.well-known/apple-app-site-association` | Приложения iOS, которым разрешены passkeys на этом домене (`webcredentials`), из настроек приложений                |
| `GET /.well-known/assetlinks.json`            | То же для приложений Android (`get_login_creds`)                                                                    |

## Авторизация

### `GET /oauth2/authorize`

Начинает вход. Также `POST /oauth2/authorize` с теми же параметрами в форме. Параметры и ответы: [Получение токена](/ru/tokens#2-send-the-browser-to-the-authorization-endpoint).

| Параметр                                      | Примечания                                           |
| --------------------------------------------- | ---------------------------------------------------- |
| `response_type`                               | Только `code`                                        |
| `client_id`, `redirect_uri`, `scope`, `state` | Обязательны                                          |
| `code_challenge`, `code_challenge_method`     | Обязательны, `S256`                                  |
| `nonce`                                       | Обязателен с `openid`                                |
| `resource`                                    | Идентификатор одного API                             |
| `prompt`                                      | `none`, `login`, `consent`; `none` — только отдельно |
| `max_age`, `login_hint`, `ui_locales`         | Необязательны                                        |
| `request_uri`                                 | Handle от `/oauth2/par` вместо параметров            |

Отвечает `302` на страницы входа (`/login?…&request=<handle>`, [как](/ru/sessions#how-a-sign-in-reaches-the-pages)) или на `redirect_uri` с `code`, `state` и `iss` либо с `error`.

### `POST /oauth2/par`

Отправляет запрос авторизации заранее (RFC 9126), с аутентификацией клиента и параметрами, которые принимает `/oauth2/authorize`. Отвечает `201 {"request_uri", "expires_in": 90}`.

### `POST /oauth2/device_authorization`

Начинает вход устройства (RFC 8628) с `client_id` и `scope` (и `resource`). Отвечает `device_code`, `user_code`, `verification_uri`, `verification_uri_complete`, `expires_in` и `interval`.

## Токены

### `POST /oauth2/token`

| `grant_type`                                      | Принимает                                                                                                 |
| ------------------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| `authorization_code`                              | `code`, `redirect_uri`, `code_verifier`                                                                   |
| `refresh_token`                                   | `refresh_token`, при желании более узкий `scope`                                                          |
| `client_credentials`                              | `resource` (один), при желании `scope`                                                                    |
| `urn:ietf:params:oauth:grant-type:device_code`    | `device_code`                                                                                             |
| `urn:ietf:params:oauth:grant-type:token-exchange` | `subject_token`, `subject_token_type`, `resource`, при желании `scope`, `actor_token`, `actor_token_type` |

А также аутентификацию клиента: только `client_id` (публичный клиент), HTTP Basic с секретом (`client_secret_basic`), `client_secret_post` или `client_assertion_type` и `client_assertion` (`private_key_jwt`). Отвечает `access_token`, `token_type`, `expires_in`, `scope` и, в зависимости от grant, `refresh_token`, `id_token` или `issued_token_type`. Примеры для каждого: [Получение токена](/ru/tokens).

### `POST /oauth2/revoke`

Отзывает токен (RFC 7009): `token`, при желании `token_type_hint`, и аутентификация клиента. Refresh token отзывается вместе со своим семейством. Отвечает `200`, был ли токен действующим или нет.

### `POST /oauth2/introspect`

Сообщает, действует ли токен (RFC 7662), собственному конфиденциальному клиенту токена или клиенту, указанному для его API: `token` и аутентификация клиента. `Accept: application/token-introspection+jwt` подписывает ответ (RFC 9701). См. [Проверка токенов](/ru/validating-tokens#by-introspection).

### `POST /oauth2/register`

Регистрирует клиента (RFC 7591) с bearer-токеном для Admin API, несущим `applications.write`. Принимает метаданные клиента в JSON (`client_name`, `application_type`, `redirect_uris`, `grant_types`, `token_endpoint_auth_method`, `jwks` или `jwks_uri`, `scope`, `backchannel_logout_uri`, …); отвечает `201` с `client_id` и, для конфиденциального клиента, `client_secret`. См. [Регистрация](/ru/registration#dynamic-registration-rfc-7591).

## Вошедший человек

### `GET /oauth2/userinfo`

Claims человека для access token с `openid` (также `POST /oauth2/userinfo`). Содержимое зависит от scopes:

| Scope     | Claims                                                    |
| --------- | --------------------------------------------------------- |
| всегда    | `sub`                                                     |
| `profile` | `name`, `given_name`, `family_name`, `preferred_username` |
| `email`   | `email`, `email_verified`                                 |
| `phone`   | `phone_number` (E.164), `phone_number_verified`           |
| `roles`   | `roles`, `global_roles`, если приложение передаёт роли    |

У человека без адреса claim `email` отсутствует совсем. Идентифицируйте людей по `sub`, никогда не по адресу, номеру или имени пользователя.

### `GET /oauth2/logout`

Выход по инициативе приложения (также `POST /oauth2/logout`): `id_token_hint`, `post_logout_redirect_uri`, `state`, при желании `client_id`, `logout_hint` и `ui_locales`. Без `id_token_hint` человека сначала спрашивают. См. [Сессии](/ru/sessions#signing-out).

## Вход через внешних провайдеров

Шаги входа, на которые ссылаются страницы входа. Ваше приложение их не вызывает.

| Endpoint                             | Что                                                                                           |
| ------------------------------------ | --------------------------------------------------------------------------------------------- |
| `GET /oauth2/social/:slug/start`     | Отправляет браузер к социальному провайдеру (Google, Apple, Yandex, VK, Telegram, любой OIDC) |
| `GET /oauth2/social/:slug/callback`  | Куда провайдер возвращает браузер                                                             |
| `POST /oauth2/social/:slug/callback` | То же для провайдеров, отправляющих ответ формой (Apple)                                      |
| `GET /oauth2/sso/:slug/start`        | Отправляет браузер к провайдеру удостоверений организации (OIDC или SAML)                     |
| `GET /oauth2/sso/:slug/callback`     | Возврат от провайдера OIDC                                                                    |
| `POST /oauth2/sso/:slug/acs`         | Assertion, отправленный провайдером SAML (привязка HTTP-POST)                                 |
| `GET /oauth2/sso/:slug/acs`          | Возврат браузера после отправки assertion, где он и проверяется                               |
| `GET /oauth2/sso/:slug/metadata`     | Метаданные SAML service provider этого сервера, для провайдера удостоверений                  |
| `GET /oauth2/sso/:slug/jwks`         | Ключи, которыми этот сервер подписывает запросы к этому провайдеру                            |

## Webhooks

| Endpoint                  | Что                                                                                    |
| ------------------------- | -------------------------------------------------------------------------------------- |
| `GET /webhooks/whatsapp`  | Проверка webhook со стороны Meta: отвечает только с verify token, заданным в панели    |
| `POST /webhooks/whatsapp` | Отчёты о доставке кодов входа через WhatsApp, принимаются только с подписью app secret |
