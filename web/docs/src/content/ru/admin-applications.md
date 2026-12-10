---
title: 'Admin API: приложения и API'
description: Endpoints для приложений, их секретов и разрешённых им API, а также для API, их scopes, introspectors и правил обмена токенов.
section: reference
order: 5
icon: ri-apps-line
---

На `https://admin.example.com/api/v1/admin`, с cookie сессии или токеном Admin API.

## Приложения

Маршрутам приложений нужно `applications.read` **хотя бы для одного приложения**; затем каждый проверяет запрошенное, так что администратор с правом на одно приложение видит и меняет только его.

| Endpoint                                                | Право                                | Что                                                                                                      |
| ------------------------------------------------------- | ------------------------------------ | -------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/applications`                        | `applications.read`                  | Приложения, видимые вызывающему: `search`, `profile`, `enabled`, `limit` (≤ 500), `offset`               |
| `POST /api/v1/admin/applications`                       | `applications.write` (на всю панель) | `{"profile", "name", "redirect_uris"}` и всё, что нужно задать; `201 {"application", "client_secret"}`   |
| `GET /api/v1/admin/applications/:id`                    | `applications.read`                  | Одно приложение со всеми настройками                                                                     |
| `PATCH /api/v1/admin/applications/:id`                  | `applications.write`                 | Меняет указанное в теле; остальное сохраняется                                                           |
| `DELETE /api/v1/admin/applications/:id`                 | `applications.write` (на всю панель) | Удаляет его и всё, что оно выдало                                                                        |
| `POST /api/v1/admin/applications/:id/secret`            | `applications.write`                 | Новый client secret, показывается один раз; `{"overlap_seconds"}` оставляет старый действующим до недели |
| `DELETE /api/v1/admin/applications/:id/secret/previous` | `applications.write`                 | Немедленно прекращает действие старого секрета                                                           |
| `GET /api/v1/admin/applications/:id/apis`               | `applications.read`                  | API, которые оно может вызывать, и с какими scopes                                                       |
| `PUT /api/v1/admin/applications/:id/apis/:api`          | `applications.write`                 | `{"scopes": [<id scopes>]}`: разрешает API (системный API — только супер-админ)                          |
| `DELETE /api/v1/admin/applications/:id/apis/:api`       | `applications.write`                 | Забирает API                                                                                             |
| `POST /api/v1/admin/applications/:id/token-preview`     | `applications.read`                  | `{"user_id", "audience", "scope"}`: что будет в токене и почему                                          |
| `GET /api/v1/admin/applications/:id/logs`               | `applications.read`                  | Его события: входы, токены, изменения                                                                    |
| `GET /api/v1/admin/applications/:id/logout-deliveries`  | `applications.read`                  | Отправленные ему уведомления back-channel logout и их результат                                          |

### Настройки

Что принимают `POST` и `PATCH`, названия по RFC 7591. Любое поле можно не указывать: новое приложение берёт значения профиля по умолчанию, а изменение сохраняет текущие. Настройка, недопустимая для профиля, отклоняется.

| Поле                                                                                                  | Что                                                                                                |
| ----------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `profile`                                                                                             | `web`, `spa`, `native`, `desktop` или `machine`; только при создании                               |
| `name`, `description`, `logo_url`, `website_url`, `privacy_url`, `terms_url`                          | Как его видят люди на страницах входа                                                              |
| `redirect_uris`, `post_logout_redirect_uris`                                                          | Точные URI, до 20 каждого вида                                                                     |
| `allowed_origins`                                                                                     | Origins, с которых его браузерный код может вызывать провайдер                                     |
| `token_auth_method`                                                                                   | `client_secret_basic`, `client_secret_post`, `private_key_jwt` или `none`, как допускает профиль   |
| `jwks`, `jwks_uri`                                                                                    | Его открытые ключи для `private_key_jwt`; одно очищает другое                                      |
| `grant_types`, `scopes`                                                                               | Что ему можно использовать и запрашивать                                                           |
| `access_token_lifetime`, `id_token_lifetime`, `refresh_token_lifetime`, `refresh_token_idle_lifetime` | Секунды; `0` — значение по умолчанию                                                               |
| `assert_roles`, `require_role_assignment`                                                             | Роли в его токенах; отказ пользователям без его ролей ([Роли](/ru/roles#roles-that-decide-access)) |
| `allow_registration`, `is_enabled`, `login_flow_id`                                                   | Регистрация, вкл./выкл. и его сценарий входа (`""` — по умолчанию)                                 |
| `backchannel_logout_uri`                                                                              | Куда отправлять logout tokens                                                                      |
| `require_pushed_authorization_requests`                                                               | Отклонять вход, не отправленный через `/oauth2/par`                                                |
| `ios_app_ids`, `android_apps`, `allow_development_redirects`                                          | Passkeys мобильного приложения и `exp://` Expo Go во время разработки                              |
| `id_token_signed_response_alg`                                                                        | `RS256`, `PS256` или `ES256`                                                                       |

## API

| Endpoint                                    | Право                                | Что                                                                                                                                          |
| ------------------------------------------- | ------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/apis`                    | `apis.read` или `applications.write` | API и их scopes                                                                                                                              |
| `POST /api/v1/admin/apis`                   | `apis.write`                         | Регистрирует API (ниже)                                                                                                                      |
| `GET /api/v1/admin/apis/:id`                | `apis.read` или `applications.write` | Один API                                                                                                                                     |
| `PATCH /api/v1/admin/apis/:id`              | `apis.write`                         | Меняет его; `scopes` заменяет его scopes                                                                                                     |
| `DELETE /api/v1/admin/apis/:id`             | `apis.write`                         | Удаляет его. Системные API удалить нельзя                                                                                                    |
| `GET /api/v1/admin/apis/:id/applications`   | `apis.read` или `applications.write` | Приложения, которым он разрешён, и их scopes                                                                                                 |
| `GET /api/v1/admin/apis/:id/introspectors`  | `apis.read` или `applications.write` | Клиенты, которые могут проверять его токены                                                                                                  |
| `PUT /api/v1/admin/apis/:id/introspectors`  | `apis.write`                         | `{"application_ids": […]}`: заменяет их                                                                                                      |
| `GET /api/v1/admin/apis/:id/exchange-rules` | `apis.read` или `applications.write` | Его правила обмена токенов                                                                                                                   |
| `PUT /api/v1/admin/apis/:id/exchange-rules` | `apis.write`                         | `{"rules": [{"application_id", "subject_application_id", "scopes"}]}`: кто может обменивать чьи токены на токены этого API и с какими scopes |
| `GET /api/v1/admin/apis/:id/logs`           | `apis.read`                          | Выданные для него токены                                                                                                                     |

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

| Поле                   | Что                                                                               |
| ---------------------- | --------------------------------------------------------------------------------- |
| `identifier`           | Его `resource` и `aud` каждого токена: URL или URN, уникальный, потом не меняется |
| `signing_algorithm`    | `RS256`, `PS256` или `ES256`: асимметричный, поэтому у API нет ключа подписи      |
| `token_lifetime`       | Секунды, от 60 до максимума сервера                                               |
| `allow_offline_access` | Могут ли токены для него приходить с refresh token                                |
| `enforce_roles`        | Пользователи получают его scopes только через роли, которые их дают               |
| `scopes`               | `name`, `description`, `is_default` (в каждом токене для него без запроса)        |
