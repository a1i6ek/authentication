---
title: Регистрация
description: Как появляются аккаунты, администраторы и приложения — самим человеком при регистрации, администратором или программой.
section: auth
order: 3
icon: ri-user-add-line
---

Регистрируются три вещи, каждая по-своему:

| Что              | Кто регистрирует                                  | Как                                                                                      |
| ---------------- | ------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| Аккаунт человека | Сам человек во время входа                        | [Кодом по почте, номером телефона или паролем](#people-signing-up)                       |
|                  | Администратор или программа                       | [`POST /api/v1/admin/users`](#creating-a-user)                                           |
| Администратор    | Тот, кто устанавливает сервер, затем супер-админы | [Первичная настройка, командная строка или `POST /api/v1/admin/admins`](#administrators) |
| Приложение       | Администратор или программа                       | [`POST /api/v1/admin/applications` или `/oauth2/register`](#applications)                |

## Регистрация людей {#people-signing-up}

Человек регистрируется **во время входа**: на странице входа приложения — по сценарию входа этого приложения, или на странице аккаунта — по сценарию по умолчанию. Это возможно, только если

- сценарий входа разрешает регистрацию (`allow_registration`), и
- приложение тоже её разрешает (`allow_registration`) и включено.

Иначе те же шаги впускают только тех, у кого аккаунт уже есть.

### Кодом по почте

Сценарий по умолчанию. Отправка кода на новый адрес и его подтверждение создают аккаунт — отдельного шага регистрации нет:

```bash
curl -s https://id.example.com/api/v1/account/login/email \
  -H 'Content-Type: application/json' -c cookies.txt \
  -d '{"email": "grace@example.com", "request": "'"$HANDLE"'"}'

curl -s https://id.example.com/api/v1/account/login/code \
  -H 'Content-Type: application/json' -b cookies.txt -c cookies.txt \
  -d '{"handle": "…", "code": "482913", "accept_terms": true}'
```

Код подтверждает адрес, поэтому аккаунт сразу подтверждён. `accept_terms` — флажок согласия, нужен, если у организации есть условия использования. Отправка почты должна быть включена: без неё код не придёт.

### Номером телефона

То же самое с `POST /api/v1/account/login/phone` и `POST /api/v1/account/login/phone/code`. Новый номер создаёт аккаунт с номером и без адреса; номер хранится в формате E.164 (`+996555123456`) и сразу подтверждён.

### Паролем {#with-a-password}

Если сценарий предлагает шаг с паролем:

```bash
curl -s https://id.example.com/api/v1/account/register \
  -H 'Content-Type: application/json' -c cookies.txt \
  -d '{
    "request": "'"$HANDLE"'",
    "email": "grace@example.com",
    "password": "a long passphrase of her own",
    "first_name": "Grace",
    "last_name": "Hopper",
    "accept_terms": true
  }'
```

| Поле                      | Правила                                                                                               |
| ------------------------- | ----------------------------------------------------------------------------------------------------- |
| `email`                   | Обязателен, корректный адрес, не длиннее 255 символов                                                 |
| `password`                | Обязателен; не короче длины, заданной сервером, не длиннее 128; отклоняется, если известен по утечкам |
| `first_name`, `last_name` | Необязательны, не длиннее 100 символов каждое                                                         |
| `accept_terms`            | `true`, если у организации есть условия использования                                                 |
| `request`                 | Handle входа; пустой на странице аккаунта                                                             |

Ответ — как у входа ([Сессии](/ru/sessions#what-a-sign-in-answers)). Занятый адрес отвечает точно так же, как новый, поэтому форма не раскрывает, у кого есть аккаунт. Если сценарий требует, человеку отправляется ссылка для подтверждения адреса, которую страница возвращает через `POST /api/v1/account/verify-email` (`{"token"}`).

### Что есть у каждого аккаунта

- **Адрес, номер или оба** — или ни одного, если аккаунт создал социальный провайдер, не подтвердивший ни того, ни другого: тогда в него входят только через этого провайдера ([Регистрация через социального провайдера](#signing-up-with-a-social-provider)).
- **Имя пользователя**, созданное из адреса (`grace` или `grace4821`, если занято; `user` и цифры, если есть только номер или нет ни того, ни другого). Оно показывается и передаётся как `preferred_username`, но им никогда не входят.
- **Роли по умолчанию** (отмеченные `is_default`), выдаваемые каждому, кто создан без собственных ролей.

### Регистрация через социального провайдера {#signing-up-with-a-social-provider}

Первый вход через социального провайдера (`GET /oauth2/social/:slug/start`) попадает в аккаунт, уже подключённый к аккаунту у этого провайдера, иначе — в существующий аккаунт, к которому его можно привязать, иначе — в новый, если это разрешают `allow_registration` провайдера и сценарий. Учитывается только то, что провайдер подтвердил:

| Что передаёт провайдер                             | Google, Apple, OIDC                              | Telegram               | VK, Yandex            |
| -------------------------------------------------- | ------------------------------------------------ | ---------------------- | --------------------- |
| Адрес с `email_verified: true`                     | Сохраняется в аккаунте как подтверждённый        | —                      | —                     |
| Номер с `phone_number_verified: true`              | Сохраняется в аккаунте как подтверждённый (OIDC) | Всегда: номер Telegram | —                     |
| Адрес или номер, подтверждение которого не указано | Не сохраняется: остаётся только в подключении    | —                      | Адрес: не сохраняется |

Аккаунт без адреса и номера входит только через своего провайдера; в его ID-токенах нет claim `email` и `phone_number`, а сценарий, требующий подтверждённый адрес, его пропускает. Адрес или номер ему может задать администратор ([Создание пользователя](#creating-a-user)).

Существующий аккаунт с тем же адресом или номером привязывается, только если провайдер его подтвердил, аккаунт тоже его подтвердил и провайдер это разрешает: `link_verified_emails` для адресов (включено по умолчанию), `link_verified_phones` для номеров (выключено по умолчанию: номера переходят к другим людям). Иначе, как и когда адрес и номер указывают на два разных аккаунта, вход отклоняется с `social_link_refused`: человек входит как обычно и подключает провайдера в своём аккаунте. Второй аккаунт рядом с совпавшим не создаётся.

### Забытый пароль

`POST /api/v1/account/forgot-password` с `{"email"}` отправляет ссылку и отвечает одинаково, есть у адреса аккаунт или нет. Затем страница проверяет ссылку через `GET /api/v1/account/reset-password` (`?token=…`) и задаёт пароль через `POST /api/v1/account/reset-password` (`{"token", "password"}`). Новый пароль завершает все сессии и токены аккаунта.

## Создание пользователя {#creating-a-user}

Администратор с `users.write` — или программа с токеном, несущим это право, — создаёт аккаунты напрямую:

```bash
curl -s https://admin.example.com/api/v1/admin/users \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{
    "email": "grace@example.com",
    "is_email_verified": true,
    "first_name": "Grace",
    "last_name": "Hopper",
    "password": "Temporary-Passw0rd-2026",
    "confirm_password": "Temporary-Passw0rd-2026",
    "is_password_temporary": true,
    "data": { "department": "Engineering" }
  }'
```

| Поле                                     | Что                                                                                                                               |
| ---------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| `email`, `phone`                         | Хотя бы одно, кроме изменения аккаунта, который входит через социального провайдера. Телефон — как его пишут люди, с кодом страны |
| `is_email_verified`, `is_phone_verified` | Если не указаны — не подтверждены                                                                                                 |
| `username`                               | Необязательно; если не указано, создаётся из адреса                                                                               |
| `password`, `confirm_password`           | Требует адреса. Без пароля человек входит по коду                                                                                 |
| `is_password_temporary`                  | `true` — при следующем входе человек задаст новый пароль                                                                          |
| `is_active`                              | Если не указано — активен                                                                                                         |
| `data`                                   | Значения собственных полей пользователя организации (`GET /api/v1/admin/user-fields`)                                             |

Ответ — `201` с `{"user": {…}}`. Выдайте роли через `POST /api/v1/admin/users/:id/role-mappings` ([Роли](/ru/roles#giving-a-user-roles)).

## Администраторы {#administrators}

Администраторы — это не аккаунты людей: они входят только в панель администратора, со своим именем пользователя (адресом) и паролем.

### Первый администратор

Создаётся один раз тем, кто устанавливает сервер, одним из двух способов:

- **В браузере:** пока администраторов нет, панель открывается на странице первичной настройки. Она вызывает `GET /api/v1/admin/setup` (`{"required": true}`) и `POST /api/v1/admin/setup` с `{"email", "password", "first_name", "last_name"}`. Как только появился хоть один администратор, настройка отклоняется.
- **В командной строке,** с паролем на стандартном вводе:

  ```bash
  printf '%s' "$PASSWORD" | id admin create -email admin@example.com -first-name Ada -last-name Lovelace
  ```

В обоих случаях первый администратор — **супер-админ**.

### Другие администраторы {#more-administrators}

Супер-админ добавляет других через `POST /api/v1/admin/admins`:

```json
{
	"email": "ops@example.com",
	"first_name": "Lin",
	"last_name": "Ops",
	"status": "active",
	"password": "…",
	"confirm_password": "…",
	"assignments": [
		{ "role_id": "6f1c…", "application_id": null },
		{ "role_id": "a2d9…", "application_id": "0b7e…" }
	]
}
```

Каждое назначение даёт одну [роль администратора](/ru/roles#administrator-roles): на всю панель (`application_id: null`) или на одно приложение. `status` — `active`, `suspended` или `disabled`; входит только активный администратор.

## Приложения {#applications}

### Через API администрирования

С правом `applications.write` приложение создаётся по **профилю**, **имени** и — для приложения, выполняющего вход людей, — **redirect URI**. Всё остальное сервер берёт из начальных настроек профиля:

```bash
curl -s https://admin.example.com/api/v1/admin/applications \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{"profile": "web", "name": "Shop", "redirect_uris": ["https://shop.example.com/callback"]}'
```

```json
{
	"application": { "id": "0b7e…", "client_id": "shop-3f9a1c", "profile": "web", "name": "Shop", … },
	"client_secret": "only shown now"
}
```

| Профиль   | Для                                 | Подтверждает подлинность                                               | Grants                                             |
| --------- | ----------------------------------- | ---------------------------------------------------------------------- | -------------------------------------------------- |
| `web`     | Сайт с серверным рендерингом (BFF)  | Client secret или `private_key_jwt`                                    | `authorization_code`, `refresh_token`              |
| `spa`     | Браузерное приложение без backend   | Ничем (PKCE)                                                           | `authorization_code`, `refresh_token`              |
| `native`  | Приложение iOS или Android          | Ничем (PKCE)                                                           | `authorization_code`, `refresh_token`              |
| `desktop` | Desktop-приложение, CLI, телевизор  | Ничем (PKCE)                                                           | `authorization_code`, `refresh_token`, device code |
| `machine` | Сервис, действующий от своего имени | Своим ключом (`private_key_jwt`; панель создаёт его) или client secret | Только `client_credentials`                        |

Созданное через API приложение `web` или `machine` получает client secret, если запрос не передаёт `"token_auth_method": "private_key_jwt"` с открытыми ключами (`jwks` или `jwks_uri`). Секрет показывается **один раз**: если он потерян, замените его через `POST /api/v1/admin/applications/:id/secret`. Изменение (`PATCH /api/v1/admin/applications/:id`) меняет только указанные поля; настройка, недопустимая для профиля, отклоняется. Разрешите приложению вызывать API через `PUT /api/v1/admin/applications/:id/apis/:api` ([Справочник Admin API](/ru/admin-applications)).

### Динамическая регистрация (RFC 7591) {#dynamic-registration-rfc-7591}

То же самое в форме стандарта, у провайдера — с токеном Admin API, несущим `applications.write`:

```bash
curl -s https://id.example.com/oauth2/register \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{
    "client_name": "Shop",
    "application_type": "web",
    "redirect_uris": ["https://shop.example.com/callback"],
    "token_endpoint_auth_method": "client_secret_basic",
    "grant_types": ["authorization_code", "refresh_token"],
    "scope": "openid profile email offline_access"
  }'
```

```json
{
	"client_id": "shop-3f9a1c",
	"client_secret": "…",
	"client_id_issued_at": 1765396400,
	"client_secret_expires_at": 0,
	"client_name": "Shop",
	"redirect_uris": ["https://shop.example.com/callback"]
}
```

Регистрация без токена отклоняется, как и `dpop_bound_access_tokens` (здесь токены только bearer).
