---
title: 'Admin API: настройки и администраторы'
description: Endpoints для журнала событий, организации, провайдеров входа, сценариев входа, языков, а также настроек и администраторов супер-админа.
section: reference
order: 6
icon: ri-settings-3-line
---

На `https://admin.example.com/api/v1/admin`. Endpoints, защищённые правом, принимают cookie сессии или токен Admin API; endpoints **супер-админа** — только cookie сессии супер-админа.

## События

| Endpoint                        | Право           | Что                                                                                              |
| ------------------------------- | --------------- | ------------------------------------------------------------------------------------------------ |
| `GET /api/v1/admin/overview`    | `activity.read` | Счётчики панели: пользователи, входы, ошибки по дням                                             |
| `GET /api/v1/admin/logs`        | `activity.read` | Журнал событий, сначала новые: фильтры `actor`, `q`, `ip`, `from`, `to`; листание через `before` |
| `GET /api/v1/admin/logs/export` | `activity.read` | То же самое файлом                                                                               |

## Организация

| Endpoint                                 | Право                | Что                                                                                                  |
| ---------------------------------------- | -------------------- | ---------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/organization`         | `organization.read`  | Название, slug, контакты поддержки, условия, политика и часовой пояс                                 |
| `PATCH /api/v1/admin/organization`       | `organization.write` | `{"name", "slug", "support_email", "support_phone", "terms_url", "privacy_url", "timezone", "data"}` |
| `PUT /api/v1/admin/organization/logo`    | `organization.write` | Логотип — собственными байтами файла PNG или JPEG                                                    |
| `DELETE /api/v1/admin/organization/logo` | `organization.write` | Удаляет логотип                                                                                      |

## Социальные провайдеры

| Endpoint                                        | Право          | Что                                                                                                                                                                                                                                                                                                           |
| ----------------------------------------------- | -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/social-providers`            | `social.read`  | Провайдеры, через которых люди могут входить                                                                                                                                                                                                                                                                  |
| `GET /api/v1/admin/social-providers/:id`        | `social.read`  | Один, без секрета                                                                                                                                                                                                                                                                                             |
| `GET /api/v1/admin/social-providers/:id/secret` | `social.write` | Его секрет; записывается в журнал как изменение                                                                                                                                                                                                                                                               |
| `POST /api/v1/admin/social-providers`           | `social.write` | `{"kind", "name", "slug", "client_id", "client_secret", "scopes", "allow_registration", "link_verified_emails", "link_verified_phones", "is_enabled", …}`; `kind` — `google`, `apple`, `yandex`, `vk`, `telegram` или `oidc`; Apple принимает `team_id`, `key_id`, `private_key`; любой OIDC — свои endpoints |
| `PATCH /api/v1/admin/social-providers/:id`      | `social.write` | Меняет его                                                                                                                                                                                                                                                                                                    |
| `DELETE /api/v1/admin/social-providers/:id`     | `social.write` | Удаляет его вместе со всеми подключениями; `409 social_provider_only_way_in`, пока через него единственный способ входа у кого-то                                                                                                                                                                             |

## Корпоративный SSO

| Endpoint                                                       | Право       | Что                                                                                                                                 |
| -------------------------------------------------------------- | ----------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/sso-connections`                            | `sso.read`  | Провайдеры удостоверений организаций                                                                                                |
| `GET /api/v1/admin/sso-connections/:id`                        | `sso.read`  | Один, с сопоставлениями ролей                                                                                                       |
| `GET /api/v1/admin/sso-connections/:id/domains`                | `sso.read`  | Его домены и подтверждён ли каждый через DNS                                                                                        |
| `POST /api/v1/admin/sso-connections`                           | `sso.write` | `{"protocol": "oidc" или "saml", "name", "slug", "domains", …}` с настройками протокола, сопоставлением ролей и правилами аккаунтов |
| `POST /api/v1/admin/sso-connections/test`                      | `sso.write` | Проверяет настройки у провайдера до сохранения                                                                                      |
| `PATCH /api/v1/admin/sso-connections/:id`                      | `sso.write` | Меняет его                                                                                                                          |
| `DELETE /api/v1/admin/sso-connections/:id`                     | `sso.write` | Удаляет его                                                                                                                         |
| `POST /api/v1/admin/sso-connections/:id/refresh-metadata`      | `sso.write` | Заново загружает метаданные провайдера SAML                                                                                         |
| `POST /api/v1/admin/sso-connections/:id/domains/:domain/check` | `sso.write` | Сейчас же ищет DNS-подтверждение домена                                                                                             |

Подключение впускает только свои домены и перенимает существующий аккаунт только на домене, подтверждённом через DNS.

## Сценарии входа

| Endpoint                               | Право               | Что                                                                                                                                                                                                                                                  |
| -------------------------------------- | ------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/v1/admin/login-flows`        | `login_flows.read`  | Все сценарии, сценарий по умолчанию отмечен                                                                                                                                                                                                          |
| `GET /api/v1/admin/login-flows/:id`    | `login_flows.read`  | Один сценарий и его шаги                                                                                                                                                                                                                             |
| `POST /api/v1/admin/login-flows`       | `login_flows.write` | `{"name", "slug", "steps", "allow_sign_in", "allow_registration", "allow_password_reset", "allow_remember_me", "require_second_factor", "verify_email_on_register", "require_verified_email", "session_lifetime_hours", "is_default", "is_enabled"}` |
| `PATCH /api/v1/admin/login-flows/:id`  | `login_flows.write` | Меняет его                                                                                                                                                                                                                                           |
| `DELETE /api/v1/admin/login-flows/:id` | `login_flows.write` | Удаляет его; его приложения возвращаются к сценарию по умолчанию                                                                                                                                                                                     |

## Языки

| Endpoint                                              | Право             | Что                                                                           |
| ----------------------------------------------------- | ----------------- | ----------------------------------------------------------------------------- |
| `GET /api/v1/admin/languages`                         | `languages.read`  | Языки, какие из них доступны и язык по умолчанию                              |
| `POST /api/v1/admin/languages`                        | `languages.write` | `{"code", "name", "native_name", "copy_from"}`: добавляет язык                |
| `PATCH /api/v1/admin/languages/:code`                 | `languages.write` | `{"is_enabled", "is_default", "position", …}`                                 |
| `DELETE /api/v1/admin/languages/:code`                | `languages.write` | Удаляет язык; английский, русский и кыргызский встроены и остаются            |
| `GET /api/v1/admin/languages/:code/translations/:app` | `languages.read`  | Тексты одного приложения на этом языке (`id` — страницы входа)                |
| `PUT /api/v1/admin/languages/:code/translations/:app` | `languages.write` | `{"messages": {…}}`: сохраняет; для встроенного языка хранятся только отличия |

## Только супер-админ

Cookie сессии супер-админа; токены отклоняются.

### Администраторы и их роли

| Endpoint                               | Что                                                                     |
| -------------------------------------- | ----------------------------------------------------------------------- |
| `GET /api/v1/admin/admins`             | Администраторы: `search`, `limit`, `offset`                             |
| `POST /api/v1/admin/admins`            | Добавляет администратора ([тело](/ru/registration#more-administrators)) |
| `GET /api/v1/admin/admins/:id`         | Один, с назначениями ролей                                              |
| `PATCH /api/v1/admin/admins/:id`       | Меняет его; `assignments` заменяет все его роли                         |
| `DELETE /api/v1/admin/admins/:id`      | Удаляет его                                                             |
| `DELETE /api/v1/admin/admins/:id/mfa`  | Удаляет его вторые факторы                                              |
| `GET /api/v1/admin/admin-permissions`  | Каталог прав ([список](/ru/roles#administrator-permissions))            |
| `GET /api/v1/admin/admin-roles`        | Роли администраторов                                                    |
| `POST /api/v1/admin/admin-roles`       | `{"name", "description", "permissions"}`                                |
| `PATCH /api/v1/admin/admin-roles/:id`  | То же; `permissions` заменяет то, что она даёт                          |
| `DELETE /api/v1/admin/admin-roles/:id` | Удаляет её                                                              |

### Настройки сервера

| Endpoint                                 | Что                                                                                                                |
| ---------------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| `GET /api/v1/admin/security`             | Настройки безопасности                                                                                             |
| `PATCH /api/v1/admin/security`           | `{"require_mfa", "idle_timeout_minutes"}`: нужен ли администраторам второй фактор и когда выводить бездействующего |
| `GET /api/v1/admin/mail`                 | Почтовый сервер и отправитель; пароль никогда не показывается                                                      |
| `PATCH /api/v1/admin/mail`               | Меняет их                                                                                                          |
| `POST /api/v1/admin/mail/test`           | Отправляет тестовое письмо                                                                                         |
| `GET /api/v1/admin/mail/content`         | Темы и тексты писем по языкам                                                                                      |
| `PUT /api/v1/admin/mail/content/:code`   | Сохраняет текст одного письма                                                                                      |
| `GET /api/v1/admin/phone`                | Настройки Telegram Gateway и WhatsApp и страны, номера из которых допустимы                                        |
| `PATCH /api/v1/admin/phone`              | Меняет их; токены хранятся зашифрованными и никогда не показываются                                                |
| `POST /api/v1/admin/phone/test`          | Отправляет тестовый код                                                                                            |
| `GET /api/v1/admin/otp`                  | Настройки одноразовых кодов                                                                                        |
| `PATCH /api/v1/admin/otp`                | `{"code_length", "lifetime_minutes", "max_attempts", "resend_seconds"}` кодов по почте и телефону                  |
| `GET /api/v1/admin/signing-keys`         | Ключи подписи токенов, текущий и выводимые                                                                         |
| `POST /api/v1/admin/signing-keys/rotate` | Создаёт новый текущий ключ; старый проверяет подписи, пока не истекут его токены                                   |
