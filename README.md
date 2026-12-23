<div align="center">

<img src="frontend/public/icon.svg" width="72" alt="">

# Application Tracker

**Трекер поиска работы на своём сервере: отклики, компании и собеседования в одном месте.**

[![CI](https://github.com/bdumitrua/application-tracker/actions/workflows/ci.yml/badge.svg)](https://github.com/bdumitrua/application-tracker/actions/workflows/ci.yml)
[![Go 1.26](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](go.mod)
[![SQLite](https://img.shields.io/badge/SQLite-one_file-003B57?logo=sqlite&logoColor=white)](#как-устроен)
[![License: MIT](https://img.shields.io/badge/license-MIT-7c6cf5)](LICENSE)

**Русский** · [English](README.en.md)

[Установка](#установка) · [Возможности](#возможности) · [Копии и обновления](docs/install.md) · [Telegram](docs/telegram.md)

<img src="docs/images/board.webp" alt="Доска: отклики карточками в колонках своих этапов">

</div>

Одна программа, все данные в одной папке: не нужны ни сервер базы данных, ни очередь, ни поисковый движок. Интерфейс на
русском, тема тёмная, работает и на телефоне.

## Возможности

- **Доска и таблица.** Свои этапы, источники и поля; фильтры, сортировка и поиск по всему.
- **Компании.** Контакты, заметки и все отклики в компанию на одной странице.
- **Задачи.** Собеседования, тестовые и напоминания связаться: на доске и в календаре, в том числе повторяющиеся.
- **Напоминания в Telegram** от своего бота.
- **Версии резюме.** История изменений текста и какая версия куда ушла.
- **Импорт с hh.ru** через закладку: проверьте вакансию и добавьте её кнопкой.
- **Рассылки.** Резюме в чаты Telegram по расписанию со своего аккаунта, с паузами и дневным лимитом.
- **Несколько человек** в одном трекере: каждый видит только своё.

<table>
  <tr>
    <td width="50%"><img src="docs/images/application.webp" alt="Отклик: компания, этап, заметки и задачи"></td>
    <td width="50%"><img src="docs/images/calendar.webp" alt="Календарь с собеседованиями, тестовыми и повторяющейся задачей"></td>
  </tr>
  <tr>
    <td align="center">Всё об отклике</td>
    <td align="center">Собеседования и задачи в календаре</td>
  </tr>
  <tr>
    <td><img src="docs/images/resume.webp" alt="Резюме с историей версий"></td>
    <td align="center"><img src="docs/images/phone.webp" width="190" alt="Доска на телефоне"></td>
  </tr>
  <tr>
    <td align="center">Версии резюме</td>
    <td align="center">Та же доска на телефоне</td>
  </tr>
</table>

Люди и компании на картинках выдуманы.

## Установка

Нужна 64-битная машина с Linux (amd64 или arm64) и Docker.

```sh
curl -fsSL https://github.com/bdumitrua/application-tracker/releases/latest/download/install.sh | sh
```

Скрипт спросит папку, адрес и email, запустит трекер и покажет пароль. Адрес: домен (HTTPS настроит Caddy) или адрес в
домашней сети, Tailscale или WireGuard.

| Что нужно | Как |
|---|---|
| Обновить | Запустить ту же команду: установщик сам предложит папку трекера |
| Сделать копию | Остановить трекер и скопировать папку: [команды](docs/install.md) |
| Добавить человека | `./tracker user create you@example.com` |
| Сменить пароль | `./tracker user password you@example.com` |
| Напоминания и рассылки | [docs/telegram.md](docs/telegram.md) |
| Запустить без Docker | [docs/install.md](docs/install.md#without-docker) |

## Как устроен

Сервер на Go с SQLite и его полнотекстовым поиском, интерфейс на React собран Vite и встроен в ту же программу. Образ
занимает около 40 МБ.

Для разработки нужны только Docker и make:

```sh
make image ui-install    # образы с инструментами и пакеты интерфейса
docker compose up -d     # API на :8080, интерфейс с автообновлением на :5173
docker compose exec app go run ./cmd/tracker user create you@example.com

make check ui-check      # линтеры и тесты
make install             # установить эту копию кода как релиз

make backup              # копия данных установленного трекера в его папку backups/
make update              # сделать копию и обновить установленный трекер до последнего релиза
```

Правила работы лежат в [AGENTS.md](AGENTS.md), архитектура, решения и ожидаемое поведение каждой части в
[`.agents/memory/`](.agents/memory), планы в [docs/todo.md](docs/todo.md). Эти файлы и остальная документация на английском.

<details>
<summary>Как выпустить релиз</summary>

Отправьте тег `vX.Y.Z`: GitHub Actions опубликует образ, программы и скрипт установки. В публичном репозитории образ сразу
доступен всем. Если скрипт установки не может его скачать, сделайте образ публичным в настройках его пакета.

</details>

## Лицензия

[MIT](LICENSE)
