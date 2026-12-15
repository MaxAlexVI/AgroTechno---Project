# AgroTechno

Веб-приложение для создания, ручного назначения и контроля рабочих задач сельскохозяйственного предприятия «Агро-Техно» (учебный MVP).
Полное техническое задание — [`TZ-1.2.md`](TZ-1.2.md), правила разработки для ИИ-ассистента — [`.cursorrules`](.cursorrules).

> Статус: каркас проекта. Готовы миграции БД, `docker-compose.yml`, Dockerfile и конфиги Nginx. Бэкенд и фронтенд пока заглушки: бэкенд отвечает только на `GET /api/health` (без проверки БД), фронтенд — статическая страница.

## Стек

| Компонент | Технологии |
| :--- | :--- |
| Backend | Go 1.24+, `chi`, `pgx/v5`, `bcrypt`, `golang-migrate` |
| База данных | PostgreSQL 15+ |
| Frontend | React 19, Vite, Tailwind CSS |
| Инфраструктура | Docker, Docker Compose, Nginx |

## Структура

```
backend/
  cmd/server/          # точка входа
  internal/
    config/            # переменные окружения
    db/                # пул соединений, миграции, сидирование
    models/            # доменные типы и DTO
    repository/        # SQL-запросы
    service/           # бизнес-правила и транзакции
    handler/           # HTTP-обработчики
    middleware/        # сессии, CSRF, роли, rate limit
  migrations/          # SQL-миграции (up/down), встроены в бинарник
frontend/              # React + Vite + Tailwind
nginx/                 # reverse proxy, раздача статики, HTTPS
```

## Запуск

Требования: Docker и Docker Compose v2.

1. Создайте файл окружения и задайте реальные значения вместо `CHANGE_ME`:

   ```bash
   cp .env.example .env
   ```

   Пароль в `DATABASE_URL` должен совпадать с `POSTGRES_PASSWORD`. Для локальной разработки по HTTP установите `COOKIE_SECURE=false` и `NGINX_CONF=nginx.conf` (тогда шаг 2 можно пропустить, приложение будет доступно по `http://localhost`).

2. Подготовьте сертификат для HTTPS в каталоге `./certs` (на стенде допускается самоподписанный):

   ```bash
   mkdir -p certs
   openssl req -x509 -nodes -newkey rsa:2048 -days 365 \
     -keyout certs/privkey.pem -out certs/fullchain.pem -subj "/CN=localhost"
   ```

3. Соберите и запустите все контейнеры:

   ```bash
   docker compose up -d --build
   ```

   Миграции и сидирование тестовых данных применяются автоматически при старте бэкенда.

4. Проверьте, что все сервисы в состоянии `healthy`:

   ```bash
   docker compose ps
   ```

Приложение доступно по адресу `https://localhost`. Тестовые учётные записи: `manager` (пароль из `SEED_MANAGER_PASSWORD`) и `worker1`–`worker4` (пароль из `SEED_WORKER_PASSWORD`).

Остановка: `docker compose down` (данные сохраняются в Docker volume). Полное удаление вместе с данными: `docker compose down -v`.

## Переменные окружения

| Переменная | Назначение |
| :--- | :--- |
| `POSTGRES_DB` | Имя базы данных |
| `POSTGRES_USER` | Пользователь PostgreSQL |
| `POSTGRES_PASSWORD` | Пароль PostgreSQL |
| `DATABASE_URL` | Строка подключения бэкенда к БД |
| `APP_PORT` | Порт Go-бэкенда внутри Docker-сети; Nginx проксирует `/api` на этот порт (по умолчанию `8080`) |
| `APP_TIMEZONE` | Часовой пояс для просрочки и сводки (по умолчанию `Europe/Moscow`) |
| `COOKIE_SECURE` | Флаг `Secure` для cookie сессии (`true` на стенде, `false` локально) |
| `SESSION_TTL_HOURS` | Время жизни сессии в часах (по умолчанию `12`) |
| `NGINX_CONF` | Конфиг Nginx из `nginx/`: `nginx.https.conf` (стенд, HTTPS + редирект с HTTP) или `nginx.conf` (локально, только HTTP; по умолчанию) |
| `SEED_MANAGER_PASSWORD` | Пароль тестового руководителя |
| `SEED_WORKER_PASSWORD` | Пароль тестовых работников |

## Тесты

```bash
cd backend
go test ./...
```

Интеграционные тесты поднимают PostgreSQL в контейнере, поэтому требуют запущенного Docker.

## Резервное копирование и восстановление

Команды используют переменные `POSTGRES_USER` и `POSTGRES_DB` внутри контейнера `postgres`, поэтому пароль вводить не нужно.

### Создание дампа

```bash
mkdir -p backups
docker compose exec postgres sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc -f /tmp/agrotechno.dump'
docker compose cp postgres:/tmp/agrotechno.dump ./backups/agrotechno.dump
docker compose exec postgres rm /tmp/agrotechno.dump
```

### Восстановление из дампа

Перед восстановлением остановите бэкенд, чтобы он не держал соединения с БД:

```bash
docker compose stop backend
docker compose cp ./backups/agrotechno.dump postgres:/tmp/agrotechno.dump
docker compose exec postgres sh -c 'pg_restore -U "$POSTGRES_USER" -d "$POSTGRES_DB" --clean --if-exists --no-owner /tmp/agrotechno.dump'
docker compose exec postgres rm /tmp/agrotechno.dump
docker compose start backend
```

`--clean --if-exists` удаляет существующие объекты перед восстановлением: текущие данные в БД будут заменены содержимым дампа.

Команды одинаково работают в bash и PowerShell: дамп копируется через `docker compose cp`, а не через перенаправление вывода, которое в PowerShell портит бинарные файлы.
