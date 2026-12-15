# AgroTechno

Учебный MVP для сельскохозяйственного предприятия «Агро-Техно»: руководитель создаёт и назначает рабочие задачи, работник отмечает выполнение своей части, руководитель подтверждает или отменяет задачу. Доступ — через браузер (от телефона до десктопа).

Актуальное техническое задание — [`TZ-1.2.md`](TZ-1.2.md).

## Стек

| Слой | Технологии |
| :--- | :--- |
| Backend | Go 1.24, chi, pgx/v5, bcrypt, golang-migrate |
| База данных | PostgreSQL 17 (образ `postgres:17-alpine`) |
| Frontend | React 19, Vite, Tailwind CSS 4 |
| Инфраструктура | Docker Compose, Nginx 1.27 |

## Функционал

**Руководитель** (`manager`) — все задачи предприятия: создание и правка, назначение работников, подтверждение и отмена, фильтры списка, сводка за период.

**Работник** (`worker1`–`worker4`) — только задачи с действующим назначением: «Не начата» → «В работе» → «Завершена» (комментарий необязателен). Общий статус задачи пересчитывается на сервере.

Подробнее о правилах — в [архитектуре](docs/ARCHITECTURE.md).

## Быстрый старт

Нужны Git, Docker и Docker Compose v2. Шаблон [`.env.example`](.env.example) уже настроен на HTTP: сертификаты не нужны. Подробности, смена паролей, HTTPS и сброс данных — в [инструкции по запуску](docs/SETUP.md).

```bash
git clone <адрес-репозитория>
cd <каталог-репозитория>
cp .env.example .env
docker compose up -d --build
```

Откройте `http://localhost`. Вход: `manager` (пароль `manager`) и `worker1`–`worker4` (пароль `worker`).

## Структура

- [`backend/`](backend/) — HTTP API на Go
  - [`cmd/server/`](backend/cmd/server/) — запуск, маршруты, интеграционные тесты
  - [`internal/`](backend/internal/) — config, db, models, repository, service, handler, middleware
  - [`migrations/`](backend/migrations/) — SQL-миграции, встроенные в бинарник
- [`frontend/`](frontend/) — интерфейс React (сборка попадает в образ Nginx)
- [`nginx/`](nginx/) — [`nginx.conf`](nginx/nginx.conf) (HTTP) и [`nginx.https.conf`](nginx/nginx.https.conf) (HTTPS и редирект с 80)
- [`docker-compose.yml`](docker-compose.yml) — `postgres`, `backend`, `nginx`; наружу только порты 80 и 443
- [`.env.example`](.env.example) — шаблон окружения (файл `.env` не коммитится)
- [`docs/`](docs/) — запуск, архитектура, тесты
- [`TZ-1.2.md`](TZ-1.2.md) — техническое задание v3

## Документация

| Документ | Содержание |
| :--- | :--- |
| [Запуск и эксплуатация](docs/SETUP.md) | Развёртывание, `.env`, healthcheck, учётки, бэкап, HTTPS |
| [Архитектура](docs/ARCHITECTURE.md) | Слои, безопасность, данные, статусы, сотрудники |
| [Тестирование](docs/TESTING.md) | `go test`, сборка фронтенда, ручная проверка |
| [ТЗ v3](TZ-1.2.md) | Требования, API, правила доступа |
