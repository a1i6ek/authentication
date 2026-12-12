---
title: 'Admin API: пользователи и роли'
description: Endpoints для пользователей, их полей, сессий и блокировки, ролей пользователей и тех, у кого они есть.
section: reference
order: 4
icon: ri-team-line
---

На `https://admin.example.com/api/v1/admin`. Каждый endpoint здесь принимает cookie сессии администратора **или** токен Admin API; в колонке прав — что нужно вызывающему (для токена — scope). См. [Роли и права](/ru/roles).

## Пользователи

| Endpoint                                                   | Право         | Что                                                                                                                                          |
| ---------------------------------------------------------- | ------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/users`                                  | `users.read`  | Страница пользователей: `search`, `verified`, `role`, `limit` (≤ 200), `offset`                                                              |
| `POST /api/v1/admin/users`                                 | `users.write` | Создаёт пользователя ([поля](/ru/registration#creating-a-user)); `201 {"user"}`                                                              |
| `GET /api/v1/admin/users/:id`                              | `users.read`  | Один пользователь, с социальными аккаунтами и признаками наличия пароля и двухэтапной проверки                                               |
| `PATCH /api/v1/admin/users/:id`                            | `users.write` | Меняет указанное в теле; пустой `password` сохраняет текущий                                                                                 |
| `DELETE /api/v1/admin/users/:id`                           | `users.write` | Удаляет пользователя и завершает всё, что у него было                                                                                        |
| `PUT /api/v1/admin/users/:id/block`                        | `users.write` | Блокирует: сразу завершает сессии, токены, устройства, ссылки, коды и ожидающие входы                                                        |
| `DELETE /api/v1/admin/users/:id/block`                     | `users.write` | Снимает блокировку, снова завершая то же самое                                                                                               |
| `DELETE /api/v1/admin/users/:id/sessions`                  | `users.write` | Выводит пользователя из системы везде                                                                                                        |
| `DELETE /api/v1/admin/users/:id/two-step`                  | `users.write` | Удаляет его вторые факторы, чтобы он настроил их заново                                                                                      |
| `DELETE /api/v1/admin/users/:id/social-accounts/:identity` | `users.write` | Отключает от него социальный аккаунт; `409 user_social_account_only_way_in`, если это единственный способ входа аккаунта без адреса и номера |

Пользователь в ответе API:

```json
{
	"id": "4b2f8f0e-6d5c-4a8e-9a57-1d2f5f0b9c11",
	"email": "grace@example.com",
	"is_email_verified": true,
	"phone": "",
	"is_phone_verified": false,
	"username": "grace",
	"first_name": "Grace",
	"last_name": "Hopper",
	"is_active": true,
	"is_blocked": false,
	"is_password_temporary": false,
	"has_password": true,
	"two_step_enabled": false,
	"social_accounts": [],
	"last_login_at": "2026-12-10T10:12:44Z",
	"agreements_accepted_at": null,
	"data": { "department": "Engineering" },
	"roles": [],
	"created_at": "2026-01-14T09:30:00Z",
	"updated_at": "2026-12-10T10:12:44Z"
}
```

## Поля пользователей

Собственные поля организации у каждого пользователя, хранятся в `data`.

| Endpoint                               | Право               | Что                                                                                  |
| -------------------------------------- | ------------------- | ------------------------------------------------------------------------------------ |
| `GET /api/v1/admin/user-fields`        | `users.read`        | Все поля                                                                             |
| `POST /api/v1/admin/user-fields`       | `user_fields.write` | `{"name", "label", "type", "is_required", "is_unique", "min", "max", "starts_with"}` |
| `PATCH /api/v1/admin/user-fields/:id`  | `user_fields.write` | Меняет поле                                                                          |
| `DELETE /api/v1/admin/user-fields/:id` | `user_fields.write` | Удаляет поле и его значения                                                          |

## Сессии

| Endpoint                                 | Право         | Что                                                           |
| ---------------------------------------- | ------------- | ------------------------------------------------------------- |
| `GET /api/v1/admin/user-sessions`        | `users.read`  | Действующие сессии людей, сначала новые, постранично          |
| `DELETE /api/v1/admin/user-sessions/:id` | `users.write` | Завершает одну, уведомляя её приложения (back-channel logout) |

## Роли пользователей

| Endpoint                                             | Право                                                 | Что                                                                                   |
| ---------------------------------------------------- | ----------------------------------------------------- | ------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/user-roles`                       | `users.read` или `applications.read`                  | Роли, видимые вызывающему: `search`, `default`, `limit` (≤ 500), `offset`             |
| `GET /api/v1/admin/user-roles/:id`                   | `users.read` или `applications.read`                  | Одна роль, с тем, что она включает и даёт                                             |
| `POST /api/v1/admin/user-roles`                      | `user_roles.write` (для её приложения)                | `{"application_id", "name", "description", "is_default", "inherits", "api_scopes"}`   |
| `PATCH /api/v1/admin/user-roles/:id`                 | `user_roles.write`                                    | То же тело; `application_id` не меняется                                              |
| `DELETE /api/v1/admin/user-roles/:id`                | `user_roles.write`                                    | Снимает роль со всех                                                                  |
| `GET /api/v1/admin/users/:id/roles`                  | `users.read`                                          | Что передали бы токены: `roles` и `effective_roles` для `global` и каждого приложения |
| `GET /api/v1/admin/users/:id/role-mappings`          | `users.read`                                          | Все роли, выданные напрямую (`assigned`) или через другие (`via`)                     |
| `POST /api/v1/admin/users/:id/role-mappings`         | `role_assignments.write` (для приложения каждой роли) | `{"roles": [<id ролей>]}`: выдаёт их                                                  |
| `DELETE /api/v1/admin/users/:id/role-mappings/:role` | `role_assignments.write`                              | Снимает одну                                                                          |

Право, действующее на одно приложение, распространяется только на роли этого приложения; для глобальных ролей нужно право на всю панель. Руководство: [Роли и права](/ru/roles#user-roles).
