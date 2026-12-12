---
title: Сессии
description: Как люди и администраторы получают сессию, что за cookies, как вход проходит шаг за шагом и как выйти.
section: auth
order: 2
icon: ri-user-follow-line
---

**Сессия** — это браузер, в котором выполнен вход. Их два вида, намеренно разделённых: вход в приложение никогда не даёт входа в панель администратора.

| Сессия         | Создаётся                      | Cookie (по https)        | Cookie (http, разработка) | Используется                 |
| -------------- | ------------------------------ | ------------------------ | ------------------------- | ---------------------------- |
| Человека       | Страницами входа               | `__Host-id_user_session` | `id_user_session`         | API аккаунта, single sign-on |
| Администратора | Входом в панель администратора | `__Host-id_session`      | `id_session`              | API администрирования        |

Обе cookie — `HttpOnly`, `SameSite=Lax`, а по https — `Secure` с префиксом `__Host-`, поэтому ни скрипт, ни соседний поддомен не могут их прочитать или подменить. Сессии хранятся как хеши и читаются из базы данных при каждом запросе: завершение сессии действует сразу.

> [!NOTE]
> **Ваше приложение эти cookies не использует.** Оно получает _токены_ через провайдер ([Получение токена](/ru/tokens)) и ведёт собственную сессию. Ниже описано, чем пользуются страницы входа и панель администратора, — для скриптов, тестов и тех, кто делает собственные страницы.

## Сессия человека

### Как вход попадает на страницы {#how-a-sign-in-reaches-the-pages}

1. Ваше приложение отправляет браузер на `/oauth2/authorize`.
2. Если сессии нет, провайдер проверяет запрос, сохраняет его под **handle** и отправляет браузер на страницу входа. Запрос, переданный в URL, показывается там в проверенном виде: сначала стандартные параметры, handle последним; `state`, `nonce` и PKCE challenge не показываются:

   ```text
   https://id.example.com/login?response_type=code&client_id=<id>&redirect_uri=<uri>&scope=<scopes>&resource=<api>&request=<handle>
   ```

   Отправленный заранее запрос ([PAR](/ru/provider-endpoints#postoauth2par)) показывает только handle: `https://id.example.com/login?request=<handle>`. Страницы читают только `request`: остальное показано для читающего, и его правка ничего не меняет.

3. Страница узнаёт, что спрашивать (`GET /api/v1/account/login-options`), и имя приложения (`GET /api/v1/account/requests/:handle`).
4. Человек входит через API аккаунта (ниже). Каждый шаг отвечает, куда идти дальше.
5. После входа `redirect_to` из ответа ведёт обратно на `/oauth2/authorize`, который теперь находит сессию и перенаправляет в приложение с кодом.

Каждый endpoint входа принимает handle как `request`. Без него человек входит только на страницу своего аккаунта.

### Кодом по почте (по умолчанию)

```bash
# 1. Отправить код. Ответ одинаков, есть у адреса аккаунт или нет.
curl -s https://id.example.com/api/v1/account/login/email \
  -H 'Content-Type: application/json' -c cookies.txt \
  -d '{"email": "ada@example.com", "request": "'"$HANDLE"'"}'
```

```json
{
	"code": {
		"handle": "c0de…",
		"email": "ada@example.com",
		"expires_at": "2026-12-10T10:15:00Z",
		"resend_after": 60
	}
}
```

```bash
# 2. Подтвердить. Новый адрес здесь же создаёт аккаунт (accept_terms, если сценарий требует).
curl -s https://id.example.com/api/v1/account/login/code \
  -H 'Content-Type: application/json' -b cookies.txt -c cookies.txt \
  -d '{"handle": "c0de…", "code": "482913", "accept_terms": true}'
```

`POST /api/v1/account/login/code/resend` с `{"handle"}` отправляет новый код, не раньше чем через `resend_after` секунд.

> [!TIP]
> На машине разработчика (`make dev`, с `MODE=dev` в `.env`) каждый код по почте и телефону — `000000`, ничего не отправляется, а `resend_after` равен `0`. Неверный код по-прежнему отклоняется, и каждый код действует один раз. Сервер не запускается в этом режиме по адресу, который не принадлежит самой машине, поэтому в production коды всегда настоящие.

### Паролем

```bash
curl -s https://id.example.com/api/v1/account/login \
  -H 'Content-Type: application/json' -c cookies.txt \
  -d '{"email": "ada@example.com", "password": "correct horse battery staple", "request": "'"$HANDLE"'"}'
```

Неверный адрес и неверный пароль отвечают одинаково (`invalid_credentials`), а проверка неизвестного адреса занимает столько же времени, сколько известного.

### Номером телефона

```bash
curl -s https://id.example.com/api/v1/account/login/phone \
  -H 'Content-Type: application/json' -c cookies.txt \
  -d '{"phone": "+996 555 123 456", "channel": "telegram", "request": "'"$HANDLE"'"}'
```

`channel` — `telegram` или `whatsapp`, из тех, что настроены. Затем `POST /api/v1/account/login/phone/code` с `{"handle", "code"}`, как для кода по почте; `POST /api/v1/account/login/phone/resend` принимает `{"handle", "channel"}`. Код отправляется только на номера из стран, разрешённых в панели.

### Passkey

`POST /api/v1/account/login/passkey` возвращает параметры WebAuthn и handle; передайте параметры в `navigator.credentials.get()` и отправьте его ответ на `POST /api/v1/account/login/passkey/finish` как `{"handle", "response"}`.

### Что отвечает вход {#what-a-sign-in-answers}

Каждый способ входа отвечает в одной форме и ставит cookie сессии, когда вход завершён:

| Ответ                                                    | Значит                                                                                          |
| -------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| `{"redirect_to": "…"}`                                   | Вход выполнен. Отправьте браузер туда (обратно на `/oauth2/authorize` или на страницу аккаунта) |
| `{}`                                                     | Вход выполнен, идти некуда (нет `request`)                                                      |
| `{"second_factor": true}`                                | Сценарий требует второй фактор; короткоживущая cookie указывает на этот вход                    |
| `{"password_change_required": true, "reset_token": "…"}` | Временный пароль: задайте новый через `POST /api/v1/account/reset-password`                     |
| `{"recovery_codes": […]}`                                | Приходят один раз, если второй фактор настроен во время входа. Покажите их человеку             |

### Второй фактор

Если ответ — `{"second_factor": true}`:

```bash
curl -s https://id.example.com/api/v1/account/login/second-factor -b cookies.txt
# {"second_factor": {"methods": ["totp", "passkey"], "expires_at": "…", "enrol": false, …}}

curl -s https://id.example.com/api/v1/account/login/second-factor \
  -H 'Content-Type: application/json' -b cookies.txt -c cookies.txt \
  -d '{"code": "123456"}'
```

`code` — код из приложения-аутентификатора или код восстановления; passkey отправляется как `{"passkey": <ответ браузера>}`. Если сценарий требует второй фактор, а у человека его нет, он настраивается здесь же: `POST /api/v1/account/login/second-factor/authenticator`, затем `…/authenticator/confirm` с `{"code"}`, или `…/passkeys`, затем `…/passkeys/finish`. Если сценарий делает его необязательным, `POST /api/v1/account/login/second-factor/leave` продолжает без него.

### Использование сессии

Cookie и есть сессия. Её читает каждый endpoint под `/api/v1/account`, относящийся к человеку:

```bash
curl -s https://id.example.com/api/v1/account/me -b cookies.txt
```

```json
{
	"id": "4b2f8f0e-6d5c-4a8e-9a57-1d2f5f0b9c11",
	"email": "ada@example.com",
	"username": "ada",
	"email_verified": true,
	"phone": "",
	"phone_verified": false,
	"first_name": "Ada",
	"last_name": "Lovelace",
	"created_at": "2026-01-14T09:30:00Z",
	"last_login_at": "2026-12-10T10:12:44Z"
}
```

`GET /api/v1/account/sessions` показывает, где выполнен вход; `DELETE /api/v1/account/sessions/:id` завершает одну сессию. Без сессии ответ `401 not_signed_in`; для заблокированного человека — один раз `account_blocked`, и cookie удаляется.

> [!TIP]
> Приложение, показывающее человеку его аккаунт, вызывает те же endpoints с **токеном для Account API** вместо cookie: см. [API аккаунта](/ru/account-api#with-a-token).

### Выход {#signing-out}

Из приложения отправьте браузер на endpoint выхода:

```http
GET https://id.example.com/oauth2/logout
  ?id_token_hint=eyJ…
  &post_logout_redirect_uri=https%3A%2F%2Fshop.example.com%2F
  &state=…
```

- С `id_token_hint` человек выходит сразу и попадает на `post_logout_redirect_uri` (он должен быть зарегистрирован).
- Без него страницы входа сначала спрашивают. `logout_hint`, указывающий на другого человека, никого не выводит.
- Каждое приложение, в которое был выполнен вход этой сессией и у которого есть `backchannel_logout_uri`, получает уведомление от сервера к серверу ([Проверка токенов](/ru/validating-tokens#being-told-of-a-logout)).

Сами страницы входа выполняют выход через `POST /api/v1/account/logout`.

## Сессия администратора {#an-administrators-session}

Панель администратора выполняет вход через API администрирования по своему адресу.

### 1. Вход

```bash
curl -s https://admin.example.com/api/v1/admin/auth/login \
  -H 'Content-Type: application/json' -c admin.txt \
  -d '{"username": "admin@example.com", "password": "…"}'
```

| Ответ                | Далее                                                                                                                           |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| `{"admin": {…}}`     | Вход выполнен                                                                                                                   |
| `{"next": "mfa"}`    | Отправьте второй фактор (шаг 2)                                                                                                 |
| `{"next": "enroll"}` | Второй фактор обязателен, а у администратора его нет: сначала настройте (`POST /api/v1/admin/mfa/totp`, затем `…/totp/confirm`) |

Неверное имя пользователя или пароль отвечают одинаково: `401 admin_wrong_credentials`.

### 2. Второй фактор

```bash
curl -s https://admin.example.com/api/v1/admin/auth/mfa \
  -H 'Content-Type: application/json' -b admin.txt -c admin.txt \
  -d '{"code": "123456"}'
```

После второго фактора токен сессии заменяется: сохраните новую cookie. `POST /api/v1/admin/auth/mfa/passkey` начинает вход по passkey.

### 3. Использование и проверка

```bash
curl -s https://admin.example.com/api/v1/admin/auth/session -b admin.txt
# {"state": "signed_in", "mfa_required": true}

curl -s https://admin.example.com/api/v1/admin/me -b admin.txt
```

`state` — `none`, `mfa`, `enroll` или `signed_in`. `GET /api/v1/admin/me` возвращает администратора с его ролями и правами ([Роли](/ru/roles#administrator-roles)). Администратор, долго бездействующий, выходит из системы.

### 4. Выход

`POST /api/v1/admin/auth/logout` завершает эту сессию. `GET /api/v1/admin/sessions` показывает сессии администратора, `DELETE /api/v1/admin/sessions/:id` завершает одну, `DELETE /api/v1/admin/sessions` — все остальные.

> [!WARNING]
> Программа, управляющая сервером, не должна входить как человек. Дайте ей приложение `machine` и токен для Admin API: [Admin API из программы](/ru/admin-api).
