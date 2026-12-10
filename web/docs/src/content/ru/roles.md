---
title: Роли и права
description: Выдавайте пользователям роли, читайте их из токенов, позвольте ролям решать, какие scopes API получает пользователь, и управляйте тем, что могут администраторы.
section: auth
order: 4
icon: ri-shield-user-line
---

Есть два вида ролей для двух видов аккаунтов:

|                 | Роли пользователей                                          | Роли администраторов                                      |
| --------------- | ----------------------------------------------------------- | --------------------------------------------------------- |
| Кто их имеет    | Люди (пользователи)                                         | Администраторы панели                                     |
| Что означают    | Кто человек в ваших приложениях (`editor`, `billing-admin`) | Что администратору можно в панели и API администрирования |
| Кто читает      | Ваши приложения и API, из токенов                           | Сервер, при каждом вызове API администрирования           |
| Где управляются | `/api/v1/admin/user-roles`                                  | `/api/v1/admin/admin-roles` (только супер-админы)         |

## Роли пользователей {#user-roles}

У роли пользователя есть **имя** — строчные латинские буквы, цифры, `_` и `-`, начинается с буквы, не длиннее 64, — и **область**:

- **Глобальная** (`application_id: null`): одно значение везде, например `staff`. Токены передают её как `global_roles`.
- **Приложения** (`application_id: "<id>"`): имеет смысл для этого приложения, например `editor` магазина. Её передают только токены этого приложения, как `roles`.

Роль также может

- **включать другие роли** (`inherits`): иметь `admin`, включающую `editor`, значит иметь обе. Токены передают все достижимые роли;
- быть **ролью по умолчанию** (`is_default`): выдаётся каждому пользователю, созданному без собственных ролей;
- **давать scopes API** (`api_scopes`): если API требует ролей, пользователь получает его scope только через роль, которая его даёт.

### Создание роли

```bash
curl -s https://admin.example.com/api/v1/admin/user-roles \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{
    "application_id": "0b7e…",
    "name": "editor",
    "description": "Edits the catalogue",
    "is_default": false,
    "inherits": ["9a41…"],
    "api_scopes": ["c3f0…"]
  }'
```

```json
{
	"id": "5d2e…",
	"application_id": "0b7e…",
	"name": "editor",
	"description": "Edits the catalogue",
	"is_default": false,
	"inherits": [{ "id": "9a41…", "name": "viewer", "application_id": "0b7e…" }],
	"inherited_roles": [{ "id": "9a41…", "name": "viewer", "application_id": "0b7e…" }],
	"api_scopes": [{ "id": "c3f0…", "name": "catalogue:write", "api_id": "77aa…" }],
	"user_count": 0,
	"created_at": "2026-12-10T10:00:00Z",
	"updated_at": "2026-12-10T10:00:00Z"
}
```

`application_id` читается только при создании: область роли не меняется. `PATCH /api/v1/admin/user-roles/:id` принимает то же тело; `inherits` заменяет включённые роли, а без `api_scopes` выданные scopes сохраняются. `DELETE /api/v1/admin/user-roles/:id` снимает роль со всех.

`GET /api/v1/admin/user-roles` возвращает роли (`search`, `default`, `limit`, `offset`); администратор видит только роли приложений, которые ему видны.

### Выдача ролей пользователю {#giving-a-user-roles}

```bash
# Выдать роли — глобальные и приложений одинаково, по id
curl -s https://admin.example.com/api/v1/admin/users/$USER_ID/role-mappings \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{"roles": ["5d2e…", "e810…"]}'

# Снять одну
curl -s -X DELETE https://admin.example.com/api/v1/admin/users/$USER_ID/role-mappings/5d2e… \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

### Чтение ролей пользователя

Два взгляда на одно и то же:

- `GET /api/v1/admin/users/:id/roles` — что передали бы токены, по областям:

  ```json
  {
  	"global": { "roles": ["staff"], "effective_roles": ["staff"] },
  	"applications": [
  		{
  			"id": "0b7e…",
  			"client_id": "shop-3f9a1c",
  			"name": "Shop",
  			"roles": ["editor"],
  			"effective_roles": ["editor", "viewer"]
  		}
  	]
  }
  ```

- `GET /api/v1/admin/users/:id/role-mappings` — все роли и как они получены: `assigned` (выданы напрямую) и `via` (через какие роли).

`GET /api/v1/admin/users?role=<id роли>` показывает пользователей с этой ролью.

### Роли в токенах {#roles-in-tokens}

Токен несёт роли, когда верно **оба** условия:

1. приложение **передаёт роли** (`assert_roles: true` у приложения), и
2. при входе запрошен scope **`roles`**.

Тогда access token, ID-токен и `/oauth2/userinfo` содержат

```json
{
	"roles": ["editor", "viewer"],
	"global_roles": ["staff"]
}
```

— `roles` — роли этого приложения (со всеми включёнными), `global_roles` — глобальные. Роли других приложений не появляются никогда. У токена `machine` нет пользователя, а значит и ролей.

```bash
# Запросить их
open "https://id.example.com/oauth2/authorize?response_type=code&client_id=shop-3f9a1c&scope=openid%20roles&…"
```

```ts
// Проверить их в вашем API после проверки токена
const claims = await verify(token);
if (!claims.roles?.includes('editor')) throw new Response('Forbidden', { status: 403 });
```

> [!NOTE]
> Роли читаются при выдаче токена. Выданная или снятая роль появится в следующем токене — после ближайшего обновления, не позже срока жизни access token.

### Роли, которые решают доступ {#roles-that-decide-access}

Две настройки превращают роли из информации в правило:

| Настройка                 | У чего     | Эффект                                                                                                                     |
| ------------------------- | ---------- | -------------------------------------------------------------------------------------------------------------------------- |
| `require_role_assignment` | Приложение | Пользователь **без единой** роли приложения не получает токен: вход отклоняется                                            |
| `enforce_roles`           | API        | Пользователь получает scope API, только если его даёт одна из его ролей (`api_scopes`); разрешения приложения недостаточно |

`POST /api/v1/admin/applications/:id/token-preview` с `{"user_id", "audience", "scope"}` показывает, что будет в токене и почему каждый scope выдан или нет, — самый быстрый способ проверить настройку.

## Роли администраторов {#administrator-roles}

Администратор имеет роли, дающие **права**. Роль может действовать на всю панель или **на одно приложение** — тогда она даёт только те права, которые можно ограничить приложением, и только для него.

### Права администраторов {#administrator-permissions}

| Право                    | Позволяет администратору                                                                | На приложение |
| ------------------------ | --------------------------------------------------------------------------------------- | ------------- |
| `activity.read`          | Видеть счётчики панели и журнал событий                                                 |               |
| `users.read`             | Видеть пользователей и их поля                                                          |               |
| `users.write`            | Создавать, изменять, блокировать и удалять пользователей; завершать их сессии           |               |
| `user_fields.write`      | Добавлять, менять и удалять поля пользователей                                          |               |
| `organization.read`      | Видеть организацию                                                                      |               |
| `organization.write`     | Менять название организации, домен, адрес поддержки и логотип                           |               |
| `social.read`            | Видеть социальных провайдеров                                                           |               |
| `social.write`           | Регистрировать социальных провайдеров и менять их ключи                                 |               |
| `login_flows.read`       | Видеть сценарии входа                                                                   |               |
| `login_flows.write`      | Писать сценарии входа и выбирать сценарий по умолчанию                                  |               |
| `sso.read`               | Видеть корпоративных провайдеров удостоверений, их домены и сопоставления ролей         |               |
| `sso.write`              | Подключать, менять и удалять провайдеров удостоверений                                  |               |
| `languages.read`         | Видеть языки и их тексты                                                                |               |
| `languages.write`        | Добавлять, переводить и удалять языки                                                   |               |
| `apis.read`              | Видеть API, их scopes и какие приложения могут их использовать                          |               |
| `apis.write`             | Регистрировать, менять и удалять API и их scopes                                        |               |
| `applications.read`      | Видеть приложения и определённые ими роли                                               | да            |
| `applications.write`     | Менять приложение и заменять его секрет; на все приложения — ещё создавать и удалять их | да            |
| `user_roles.write`       | Создавать, менять и удалять роли: приложения или глобальные, если право на всю панель   | да            |
| `role_assignments.write` | Выдавать пользователям роли и снимать их, аналогично                                    | да            |

`GET /api/v1/admin/admin-permissions` возвращает этот каталог с группой каждого права и тем, можно ли его ограничить приложением.

### Супер-админ

Встроенная роль `super_admin`, действующая на всю панель, даёт всё перечисленное **и** то, чего не даёт ни одно право: администраторов и их роли, настройки безопасности, почту, телефон, одноразовые коды и ключи подписи. Эти endpoints отвечают только сессии супер-админа — никогда токену.

### Управление ролями администраторов

```bash
curl -s https://admin.example.com/api/v1/admin/admin-roles \
  -b admin.txt -H 'Content-Type: application/json' \
  -d '{"name": "support", "description": "Helps people sign in", "permissions": ["users.read", "users.write", "activity.read"]}'
```

`GET /api/v1/admin/admin-roles` возвращает их, `PATCH /api/v1/admin/admin-roles/:id` заменяет права роли, `DELETE /api/v1/admin/admin-roles/:id` удаляет её. Роли выдаются администраторам как `assignments` в `POST /api/v1/admin/admins` и `PATCH /api/v1/admin/admins/:id` ([Регистрация](/ru/registration#more-administrators)).

### Что может вошедший администратор

```bash
curl -s https://admin.example.com/api/v1/admin/me -b admin.txt
```

```json
{
	"id": "…",
	"username": "ops@example.com",
	"roles": ["support"],
	"permissions": ["activity.read", "users.read", "users.write"],
	"scoped_permissions": { "0b7e…": ["applications.read", "role_assignments.write"] },
	"is_super_admin": false,
	"mfa_enabled": true
}
```

Панель скрывает то, что администратору недоступно, но сервер всё равно проверяет каждый вызов: отсутствие права даёт `403 forbidden`.

### Права программы

Программа, вызывающая API администрирования с токеном, имеет права, названные **scopes** её токена: scopes Admin API — это права выше (`users.read`, `applications.write`, …), ограниченные теми, что разрешены приложению. Она действует как сервисный администратор — никогда не как супер-админ. См. [Admin API из программы](/ru/admin-api).
