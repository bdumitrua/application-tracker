# Accounts and sign-in (AUTH)
Email + password sign-in; every record belongs to one account and other
accounts never reach it. No sign-up: the installer creates the first account,
the command line further ones.

## Criteria
AUTH-1 not signed in → every /api route except `POST login` and `GET health` answers 401 «Войдите в аккаунт»; the frontend confirms with `GET /api/user`, then goes to `/login?next=<path+query+hash>`
AUTH-2 wrong password or unknown email → 422 «Неверный email или пароль» on `email`; email trimmed and lowercased; a write sent from another site → 403 «Запрос с другого сайта отклонён»
AUTH-3 6th failed sign-in within a minute for one email + IP → 429 «Слишком много попыток, попробуйте через минуту», right password included; other email or IP unaffected; unlocked after a minute; an IPv6 client counts as its /64 network
AUTH-4 `POST /api/logout` → session deleted, the next call with the same cookie is 401
AUTH-5 another account's record by id (every id route, files and comments included) → 404 «Запись не найдена», nothing changes
AUTH-6 lists, board, calendar, options, dictionaries and settings show only the signed-in account's data
AUTH-7 ids of another account's company, stage, source, resume, application or mailing file in a payload → 422 on that field; a reorder skips them
AUTH-8 names of stages, sources, resumes, custom fields and companies are unique per account, ignoring case
AUTH-9 `tracker user create|password|email|list` → a new account gets the default stages, sources and settings; passwords ≥ 8 characters, typed twice at a hidden prompt; taken email → «Такой email уже занят»; `create --generate` prints a random password once instead of asking
AUTH-11 a reminder goes to the action owner's Telegram chat id; no chat id → skipped
AUTH-12 each mailing is sent through its owner's Telegram session; `tracker telegram login|logout <email>`
AUTH-13 `next` after sign-in keeps the hh.ru import hash; only a path on this site, anything else and `/login` → `/board`
AUTH-14 [live] `/login` has no navigation; «Выйти» at the bottom of the sidebar and, on phones, next to the «Настройки» heading
AUTH-15 Settings, «Уведомления»: field «Chat ID» of the account; only digits with an optional leading minus, else 422 «Chat ID состоит из цифр»; empty clears it
AUTH-16 a session lives 30 days after its last use and survives a restart; a changed password ends the account's sessions
AUTH-17 31st sign-in within a minute from one address, whatever the emails and results → the 429 of AUTH-3, before the body is read
AUTH-18 body over the limit of its route (`internal/app/limits.go`), over 10000 values in JSON or nesting over 10 → 413 «Слишком большой запрос»; a list over 1000 items → 422 on its field; at most 100 errors in one answer; the longest texts of every form pass
AUTH-19 body not whole after 30 seconds (an upload: 10 minutes) or cut off → 408 «Запрос не дошёл целиком, попробуйте ещё раз», nothing saved, no file left
AUTH-20 one account: 1500 requests a minute and 8 at once, the next ones wait up to 10 seconds, then 429 «Слишком много запросов, попробуйте через минуту»; 2 passwords are checked at once, a sign-in waiting over 10 seconds → 503 «Сервер занят, попробуйте ещё раз»; other accounts are served meanwhile, writes to the database take turns in the order they came
AUTH-21 6th test message of an account within a minute → the 429 of AUTH-20, nothing sent
AUTH-22 answers of /api, files too, are never cached; the page runs only its own scripts, asks only its own server and opens in no frame

## Why
2026-12-23 accounts stay in the rewrite, the first one comes from the install script; creating them in the UI is later (owner, AUTH-9)
2026-12-23 no CSRF token: SameSite=Lax plus the origin check cover it with one binary on one origin (AUTH-2)
2026-12-03 sign-in limit 5 failures per email+IP per minute (owner agreed the plan, AUTH-3)
2026-12-23 the limits are far above what several tabs and quick moves on the board need: they stop a flood, not a person (AUTH-17..AUTH-21)
2026-12-03 one bot and one api_id per instance; chat id and mailing session are per account (owner, AUTH-11, AUTH-12)
