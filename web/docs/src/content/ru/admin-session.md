---
title: 'Admin API: настройка и ваш аккаунт'
description: Endpoints API администрирования для первого администратора, входа, собственного аккаунта вошедшего администратора, вторых факторов и сессий.
section: reference
order: 3
icon: ri-admin-line
---

По адресу панели администратора, под `https://admin.example.com/api/v1/admin`. Эти endpoints относятся к **человеку в панели администратора**: они принимают только cookie сессии администратора, никогда токен. Как проходит вход: [Сессии](/ru/sessions#an-administrators-session).

## Первичная настройка

Доступна, только пока нет ни одного администратора.

| Endpoint                   | Что                                                                                                                                      |
| -------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/setup`  | `{"required": true}`, пока администратора нет                                                                                            |
| `POST /api/v1/admin/setup` | `{"email", "password", "first_name", "last_name"}`: создаёт первого администратора, супер-админа. Отклоняется, как только есть хоть один |

## Вход

| Endpoint                              | Тело                   | Что                                                                            |
| ------------------------------------- | ---------------------- | ------------------------------------------------------------------------------ |
| `POST /api/v1/admin/auth/login`       | `username`, `password` | `{"admin"}` после входа или `{"next": "mfa"}` / `{"next": "enroll"}`           |
| `GET /api/v1/admin/auth/session`      |                        | `{"state", "mfa_required"}`; `state` — `none`, `mfa`, `enroll` или `signed_in` |
| `POST /api/v1/admin/auth/mfa`         | `code` или `passkey`   | Завершает вход, ожидающий второго фактора; токен сессии заменяется             |
| `POST /api/v1/admin/auth/mfa/passkey` |                        | Вызов passkey для этого второго фактора                                        |
| `POST /api/v1/admin/auth/logout`      |                        | Завершает эту сессию                                                           |

## Ваш аккаунт

| Endpoint                              | Тело                                                                                       | Что                                                                                      |
| ------------------------------------- | ------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/me`                |                                                                                            | Вы: имена, `roles`, `permissions`, `scoped_permissions`, `is_super_admin`, `mfa_enabled` |
| `PATCH /api/v1/admin/me`              | `first_name`, `last_name`, `email`, `avatar_url` и `current_password`, если меняется адрес | Ваш профиль                                                                              |
| `POST /api/v1/admin/me/password`      | `current_password`, `new_password`                                                         | Новый пароль                                                                             |
| `GET /api/v1/admin/organization/logo` |                                                                                            | Логотип организации для шапки панели                                                     |

## Вторые факторы

| Endpoint                                 | Что                                                                                  |
| ---------------------------------------- | ------------------------------------------------------------------------------------ |
| `GET /api/v1/admin/mfa`                  | Ваши факторы. Доступно и входу, ожидающему их настройки (`enroll`)                   |
| `POST /api/v1/admin/mfa/totp`            | Начинает настройку приложения-аутентификатора: секрет и URI `otpauth://`             |
| `POST /api/v1/admin/mfa/totp/confirm`    | `{"code"}`: настроено; отвечает кодами восстановления, которые показываются один раз |
| `DELETE /api/v1/admin/mfa/totp`          | Удаляет приложение-аутентификатор                                                    |
| `POST /api/v1/admin/mfa/recovery-codes`  | Новые коды восстановления; старые перестают действовать                              |
| `POST /api/v1/admin/mfa/passkeys`        | Начинает добавление passkey                                                          |
| `POST /api/v1/admin/mfa/passkeys/finish` | Ответ браузера: добавлен                                                             |
| `DELETE /api/v1/admin/mfa/passkeys/:id`  | Удаляет passkey                                                                      |

## Ваши сессии

| Endpoint                            | Что                                                         |
| ----------------------------------- | ----------------------------------------------------------- |
| `GET /api/v1/admin/sessions`        | Где вы вошли: адрес, браузер, даты и какая сессия `current` |
| `DELETE /api/v1/admin/sessions/:id` | Завершает одну                                              |
| `DELETE /api/v1/admin/sessions`     | Завершает все, кроме этой                                   |
