---
title: API аккаунта
description: Все endpoints API аккаунта — шаги страниц входа и собственный аккаунт вошедшего человека, по cookie или по токену.
section: reference
order: 2
icon: ri-account-circle-line
---

По адресу issuer, под `https://id.example.com/api/v1/account`. JSON на входе и выходе; ошибки — [problem details](/ru/conventions#problem-details). Изменение с заголовком `Origin` должно приходить с origin самого приложения входа.

## С токеном {#with-a-token}

Приложение может показывать и менять собственный аккаунт вошедшего человека с **токеном для Account API** вместо cookie:

1. Разрешите приложению **Account API** (`urn:id:account-api`) со scope `account.read` и `account.write`, если оно что-то меняет.
2. При входе запросите `resource=urn:id:account-api` и эти scopes.
3. Вызывайте endpoints, отмеченные ниже как _токен_, с `Authorization: Bearer <token>`.

```bash
curl -s https://id.example.com/api/v1/account/me -H "Authorization: Bearer $ACCOUNT_TOKEN"
```

`GET` требует `account.read` или `account.write`; всё остальное — `account.write`, иначе ответ `403 account_scope_missing`. Доступ проверяется заново при каждом вызове, поэтому отзыв scope действует сразу. Endpoints без отметки _токен_ токены отклоняют: перенос аккаунта на другой адрес, настройки двухэтапной проверки, согласия, соглашения и подтверждение устройств доступны только в собственном браузере человека.

## Организация и страница входа

Их читают страницы входа ещё до входа.

| Endpoint                                      | Что                                                                                       |
| --------------------------------------------- | ----------------------------------------------------------------------------------------- |
| `GET /api/v1/account/organization`            | Название организации, контакты поддержки, ссылки на условия и политику конфиденциальности |
| `GET /api/v1/account/organization/logo`       | Её логотип (PNG или JPEG) или `404 organization_logo_not_found`                           |
| `GET /api/v1/account/languages`               | Языки, на которых доступны страницы, и язык по умолчанию                                  |
| `GET /api/v1/account/languages/:code`         | Тексты страниц на одном языке                                                             |
| `GET /api/v1/account/login-options`           | Что спрашивает вход — по сценарию приложения (`?request=<handle>`) или по умолчанию       |
| `GET /api/v1/account/requests/:handle`        | Текущий вход: его приложение, `login_hint` и срок действия                                |
| `GET /api/v1/account/applications/:client_id` | Публичные сведения о приложении: имя, логотип, ссылки                                     |
| `GET /api/v1/account/social-providers`        | Доступные социальные провайдеры                                                           |
| `GET /api/v1/account/sso`                     | Доступные кнопки корпоративного входа                                                     |
| `POST /api/v1/account/sso/discover`           | `{"email"}`: провайдер удостоверений для домена адреса или `404 no_sso_connection`        |

## Вход

Каждый принимает handle входа как `request` (или `handle`), ставит cookie сессии по завершении и отвечает, [что делать дальше](/ru/sessions#what-a-sign-in-answers).

| Endpoint                                    | Тело                                                                      | Что                                                                         |
| ------------------------------------------- | ------------------------------------------------------------------------- | --------------------------------------------------------------------------- |
| `POST /api/v1/account/login/email`          | `email`, `request`                                                        | Отправляет код на адрес                                                     |
| `POST /api/v1/account/login/code`           | `handle`, `code`, `accept_terms`                                          | Подтверждает его: вход или создание аккаунта                                |
| `POST /api/v1/account/login/code/resend`    | `handle`                                                                  | Новый код после паузы                                                       |
| `POST /api/v1/account/login`                | `email`, `password`, `request`                                            | Вход по паролю                                                              |
| `POST /api/v1/account/login/phone`          | `phone`, `channel`, `request`                                             | Отправляет код через `telegram` или `whatsapp`                              |
| `POST /api/v1/account/login/phone/code`     | `handle`, `code`, `accept_terms`                                          | Подтверждает номер                                                          |
| `POST /api/v1/account/login/phone/resend`   | `handle`, `channel`                                                       | Новый код тем же или другим каналом                                         |
| `POST /api/v1/account/login/passkey`        | `request`                                                                 | Параметры WebAuthn для входа по passkey и handle                            |
| `POST /api/v1/account/login/passkey/finish` | `handle`, `response`                                                      | Ответ браузера                                                              |
| `POST /api/v1/account/register`             | `email`, `password`, `first_name`, `last_name`, `accept_terms`, `request` | Создаёт аккаунт с паролем ([Регистрация](/ru/registration#with-a-password)) |

### Второй фактор

Для входа с ответом `{"second_factor": true}`; короткоживущая cookie, поставленная вместе с ним, указывает на этот вход.

| Endpoint                                                         | Что                                                                   |
| ---------------------------------------------------------------- | --------------------------------------------------------------------- |
| `GET /api/v1/account/login/second-factor`                        | Что можно использовать (`methods`) и нужно ли его настроить (`enrol`) |
| `POST /api/v1/account/login/second-factor`                       | `{"code"}` (аутентификатор или код восстановления) или `{"passkey"}`  |
| `POST /api/v1/account/login/second-factor/authenticator`         | Начинает настройку приложения-аутентификатора: секрет и QR URI        |
| `POST /api/v1/account/login/second-factor/authenticator/confirm` | `{"code"}` из приложения: настроено, вход выполнен                    |
| `POST /api/v1/account/login/second-factor/passkeys`              | Начинает создание passkey                                             |
| `POST /api/v1/account/login/second-factor/passkeys/finish`       | `{"label", "response"}`: создан, вход выполнен                        |
| `POST /api/v1/account/login/second-factor/leave`                 | Продолжить без него, если сценарий делает его необязательным          |

### Пароли и адреса

| Endpoint                               | Тело                                                                              | Что                                                                |
| -------------------------------------- | --------------------------------------------------------------------------------- | ------------------------------------------------------------------ |
| `POST /api/v1/account/forgot-password` | `email`, `request`, `language`                                                    | Отправляет ссылку для сброса; отвечает одинаково для любого адреса |
| `GET /api/v1/account/reset-password`   | `?token=`                                                                         | Действует ли ещё ссылка для сброса                                 |
| `POST /api/v1/account/reset-password`  | `token`, `password`                                                               | Задаёт пароль; завершает все сессии и токены                       |
| `POST /api/v1/account/verify-email`    | `token`, `password`, если ссылка его требует                                      | Подтверждает адрес по ссылке из письма                             |
| `POST /api/v1/account/logout`          | `client_id`, `post_logout_redirect_uri`, `state`, `ui_locales`, все необязательны | Выход браузера; отвечает, куда идти                                |

## Вошедший человек

Нужна cookie сессии или, где отмечено, токен.

| Endpoint                                                   | Токен | Что                                                                                            |
| ---------------------------------------------------------- | ----- | ---------------------------------------------------------------------------------------------- |
| `GET /api/v1/account/me`                                   | read  | Профиль: `id`, `email`, `username`, `phone`, имена, подтверждения, даты                        |
| `PATCH /api/v1/account/me`                                 | write | `{"first_name", "last_name"}`                                                                  |
| `DELETE /api/v1/account/me`                                | write | Удаляет аккаунт при `{"current_password"}`                                                     |
| `POST /api/v1/account/password`                            | write | `{"current_password", "new_password"}`; завершает все сессии и токены, включая эту             |
| `POST /api/v1/account/email`                               |       | `{"email", "current_password"}`: начинает перенос аккаунта на другой адрес со ссылкой на новый |
| `GET /api/v1/account/sessions`                             | read  | Где человек вошёл                                                                              |
| `DELETE /api/v1/account/sessions/:id`                      | write | Завершает одну сессию                                                                          |
| `GET /api/v1/account/connected-applications`               | read  | Приложения, у которых есть refresh token человека                                              |
| `DELETE /api/v1/account/connected-applications/:client_id` | write | Отключает одно: его токены отзываются                                                          |

### Шаги входа

Страницы, на которые провайдер отправляет браузер, пока выполняет вход в приложение.

| Endpoint                          | Что                                                                    |
| --------------------------------- | ---------------------------------------------------------------------- |
| `GET /api/v1/account/consent`     | Что запрашивает приложение (`?request=`), для страницы согласия        |
| `POST /api/v1/account/consent`    | `{"request", "yes"}`: человек разрешает (`true`) или отказывает        |
| `POST /api/v1/account/agreements` | `{"accept_terms": true}`: человек принимает условия организации        |
| `GET /api/v1/account/device`      | Вход устройства по `user_code`, введённому человеком                   |
| `POST /api/v1/account/device`     | `{"user_code", "yes"}`: человек разрешает или запрещает устройство     |
| `POST /api/v1/account/step-up`    | `{"user_code"}`: устройство требует более сильного входа, чем у сессии |

### Двухэтапная проверка

| Endpoint                                              | Что                                                                   |
| ----------------------------------------------------- | --------------------------------------------------------------------- |
| `GET /api/v1/account/two-step`                        | Факторы человека и сколько осталось кодов восстановления              |
| `POST /api/v1/account/two-step/authenticator`         | Начинает добавление приложения-аутентификатора                        |
| `POST /api/v1/account/two-step/authenticator/confirm` | `{"code"}`: добавлено; с первым фактором приходят коды восстановления |
| `POST /api/v1/account/two-step/passkeys`              | Начинает добавление passkey                                           |
| `POST /api/v1/account/two-step/passkeys/finish`       | `{"label", "response"}`: добавлен                                     |
| `DELETE /api/v1/account/two-step/factors/:id`         | Удаляет фактор                                                        |
| `POST /api/v1/account/two-step/recovery-codes`        | Новые коды восстановления; старые перестают действовать               |

О каждом новом факторе на почту аккаунта приходит письмо.
