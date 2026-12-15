# Запуск и эксплуатация

[К оглавлению](../README.md)

Команды выполняются из корня репозитория. Сервисы заданы в [`docker-compose.yml`](../docker-compose.yml): `postgres` (`postgres:17-alpine`), `backend`, `nginx`. Наружу публикуются только порты **80** и **443**. PostgreSQL и Go-процесс в хостовую сеть не выставляются.

## Требования

- Git
- Docker и Docker Compose v2 (`docker compose`, не отдельный бинарник `docker-compose`)
- Для локальных тестов бэкенда — Go 1.24+ (см. [тестирование](TESTING.md))
- Для локальной сборки фронтенда вне Docker — Node.js 22 (в образе используется `node:22-alpine`)

## Развёртывание с нуля

### 1. Клонировать репозиторий

Windows (PowerShell), Linux и macOS:

```bash
git clone <адрес-репозитория>
cd <каталог-репозитория>
```

### 2. Создать `.env`

PowerShell:

```powershell
Copy-Item .env.example .env
```

Linux и macOS:

```bash
cp .env.example .env
```

Шаблон [`.env.example`](../.env.example) уже готов к локальному HTTP: `NGINX_CONF=nginx.conf`, `COOKIE_SECURE=false`, пароль базы в `DATABASE_URL` совпадает с `POSTGRES_PASSWORD`, пароли сида заданы. Для `docker compose up` файл можно не редактировать.

Хост в строке подключения — `postgres` (имя сервиса Compose), порт `5432`. Перед выкладкой замените пароли. Переход на HTTPS описан [ниже](#https).

### 3. Собрать и запустить

```bash
docker compose up -d --build
```

При старте бэкенд применяет миграции из [`backend/migrations/`](../backend/migrations/) и идемпотентно заполняет справочники и тестовых пользователей.

### 4. Проверить контейнеры

```bash
docker compose ps
```

У `postgres` и `backend` состояние **healthy**:

- PostgreSQL — `pg_isready` по `POSTGRES_USER` и `POSTGRES_DB`;
- бэкенд — `GET http://127.0.0.1:${APP_PORT}/api/health` внутри контейнера. Ответ снаружи через Nginx: `{"status":"ok"}`, и только если база отвечает на ping.

У `nginx` отдельного healthcheck в Compose нет: сервис ждёт healthy-бэкенд и затем слушает 80 и 443.

Проверка с хоста:

```bash
curl http://localhost/api/health
```

Откройте в браузере `http://localhost`. После включения HTTPS проверка другая: `curl -k https://localhost/api/health`, адрес — `https://localhost`.

## Переменные окружения

Источник — [`.env.example`](../.env.example). `POSTGRES_*` и `NGINX_CONF` читает Compose. Остальное передаётся в контейнер `backend` и проверяется при старте Go-процесса.

| Переменная | Назначение |
| :--- | :--- |
| `POSTGRES_DB` | Имя базы. В шаблоне `agrotechno` |
| `POSTGRES_USER` | Пользователь PostgreSQL. В шаблоне `agrotechno` |
| `POSTGRES_PASSWORD` | Пароль PostgreSQL |
| `DATABASE_URL` | Строка подключения бэкенда. Обязательна. Хост `postgres`, порт `5432`, `sslmode=disable` |
| `APP_PORT` | Порт Go внутри сети Compose. По умолчанию `8080`. Nginx проксирует `/api/` на `backend:${APP_PORT}` |
| `APP_TIMEZONE` | Часовой пояс просрочки и сводки. По умолчанию `Europe/Moscow`. Неверное имя останавливает процесс |
| `COOKIE_SECURE` | Флаг `Secure` у cookie `session_id`. В шаблоне `false` (HTTP). Для HTTPS — `true` |
| `SESSION_TTL_HOURS` | Срок сессии в часах. По умолчанию `12` |
| `NGINX_CONF` | Файл из [`nginx/`](../nginx/). В шаблоне `nginx.conf` (HTTP). Для TLS — `nginx.https.conf`. Если переменная не задана, Compose тоже монтирует `nginx.conf` |
| `SEED_MANAGER_PASSWORD` | Пароль логина `manager`. Пустое значение — пользователь не создаётся |
| `SEED_WORKER_PASSWORD` | Общий пароль `worker1`–`worker4`. Пустое значение — работники не создаются |

## Тестовые пользователи

Создаются при старте, если заданы оба пароля сидирования. Повторный запуск не перезаписывает уже существующие логины.

| Логин | Пароль в шаблоне | Роль | ФИО |
| :--- | :--- | :--- | :--- |
| `manager` | `manager` (`SEED_MANAGER_PASSWORD`) | Руководитель | Иванов Иван Иванович |
| `worker1` | `worker` (`SEED_WORKER_PASSWORD`) | Работник | Петров Пётр Петрович |
| `worker2` | `worker` | Работник | Сидоров Сергей Сергеевич |
| `worker3` | `worker` | Работник | Кузнецова Анна Сергеевна |
| `worker4` | `worker` | Работник | Смирнов Алексей Николаевич |

Справочники: участки «Поле №1», «Поле №2», «Теплица», «Склад»; типы работ «Вспашка», «Посев», «Полив», «Уборка урожая», «Обслуживание техники».

Если пароль сидирования пуст, бэкенд пишет в лог `сидирование пользователей пропущено: не заданы ...` и продолжает работу. Смотреть лог: `docker compose logs backend`.

## Перезапуск и сброс базы

Пересобрать и поднять снова (том `pgdata` сохраняется):

```bash
docker compose up -d --build
```

Остановить, не удаляя данные:

```bash
docker compose down
```

Сбросить базу к пустому тому. После следующего `up` миграции и сиды выполнятся заново:

```bash
docker compose down -v
docker compose up -d --build
```

Уже созданные сотрудники при обычном перезапуске не обновляются: сид делает `INSERT ... ON CONFLICT DO NOTHING`. Смена `SEED_*_PASSWORD` в `.env` не меняет пароль существующего логина. Чтобы применить новые пароли сида, нужен сброс тома (`down -v`) или правка `password_hash` в базе.

## Резервная копия PostgreSQL

Команды одинаковы в bash и PowerShell: дамп копируется через `docker compose cp`. Перенаправление вывода в PowerShell портит бинарный файл. Пароль вводить не нужно: внутри контейнера уже есть `POSTGRES_USER` и `POSTGRES_DB`.

Создание дампа (формат custom, `-Fc`):

```bash
mkdir -p backups
docker compose exec postgres sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc -f /tmp/agrotechno.dump'
docker compose cp postgres:/tmp/agrotechno.dump ./backups/agrotechno.dump
docker compose exec postgres rm /tmp/agrotechno.dump
```

В PowerShell каталог создаётся так: `New-Item -ItemType Directory -Force backups`.

Восстановление заменяет объекты в текущей базе (`--clean --if-exists`):

```bash
docker compose stop backend
docker compose cp ./backups/agrotechno.dump postgres:/tmp/agrotechno.dump
docker compose exec postgres sh -c 'pg_restore -U "$POSTGRES_USER" -d "$POSTGRES_DB" --clean --if-exists --no-owner /tmp/agrotechno.dump'
docker compose exec postgres rm /tmp/agrotechno.dump
docker compose start backend
```

Каталог `backups/` в git не коммитится.

## HTTPS

Локальный шаблон работает по HTTP. Чтобы включить TLS:

1. Положите сертификаты в `./certs` (каталог в git не попадает): `fullchain.pem` и `privkey.pem`. Для [`nginx.https.conf`](../nginx/nginx.https.conf) нужны оба файла.

   Linux, macOS и Git Bash:

   ```bash
   mkdir -p certs
   openssl req -x509 -nodes -newkey rsa:2048 -days 365 \
     -keyout certs/privkey.pem -out certs/fullchain.pem -subj "/CN=localhost"
   ```

   PowerShell (если `openssl` есть в `PATH`, например из Git for Windows):

   ```powershell
   New-Item -ItemType Directory -Force certs | Out-Null
   openssl req -x509 -nodes -newkey rsa:2048 -days 365 `
     -keyout certs/privkey.pem -out certs/fullchain.pem -subj "/CN=localhost"
   ```

   Браузер предупредит о самоподписанном сертификате — для учебного стенда это ожидаемо. Строка HSTS в конфиге Nginx закомментирована: её не включают на самоподписанном сертификате.

2. В `.env` раскомментируйте стендовые значения и закомментируйте локальные:

   ```env
   COOKIE_SECURE=true
   NGINX_CONF=nginx.https.conf
   ```

3. Пересоздайте контейнеры: `docker compose up -d --build`. Сайт откроется на `https://localhost`. Порт 80 ответит редиректом на HTTPS.

[`nginx.https.conf`](../nginx/nginx.https.conf) слушает 443 (TLS 1.2 и 1.3) и отвечает на 80 редиректом `301` на HTTPS. Сертификаты монтируются в `/etc/nginx/certs` только для чтения. [`nginx.conf`](../nginx/nginx.conf) слушает только 80 и сертификаты не использует.

Оба конфига монтируются как шаблон Nginx: entrypoint подставляет `APP_PORT` из окружения контейнера. Статика SPA отдаётся из образа, неизвестные пути — через `index.html`. Заголовок `X-Real-IP` выставляет Nginx; бэкенд берёт из него IP для ограничения попыток входа.

## Частые проблемы

**Порт 80 или 443 занят.** Compose публикует `80:80` и `443:443`. Если порт занят (другой контейнер, IIS, локальный веб-сервер), контейнер `nginx` не перейдёт в состояние running. Освободите порт или остановите конфликтующий процесс и выполните `docker compose up -d` снова. Сообщение Docker: `port is already allocated`.

**Сборка не скачивает базовые образы.** Если в окружении заданы `HTTP_PROXY`, `HTTPS_PROXY` (и те же имена в нижнем регистре), клиент Docker использует их при обращении к реестру. Прокси на `127.0.0.1` из виртуальной машины Docker Desktop обычно недоступен, и `docker compose build` обрывается на загрузке образов `golang`, `alpine`, `node`, `nginx` или `postgres`. В [`backend/Dockerfile`](../backend/Dockerfile) и [`frontend/Dockerfile`](../frontend/Dockerfile) эти переменные не объявлены: шаги `go mod download` и `npm ci` сами по себе их не читают.

PowerShell — снять переменные в текущем сеансе и пересобрать:

```powershell
Remove-Item Env:HTTP_PROXY, Env:HTTPS_PROXY, Env:http_proxy, Env:https_proxy, Env:ALL_PROXY, Env:all_proxy -ErrorAction SilentlyContinue
docker compose build --no-cache
docker compose up -d
```

bash:

```bash
env -u HTTP_PROXY -u HTTPS_PROXY -u http_proxy -u https_proxy -u ALL_PROXY -u all_proxy \
  docker compose build --no-cache
docker compose up -d
```

**Вход проходит, сессия сразу пропадает.** `COOKIE_SECURE=true` при открытии сайта по `http://`. Браузер не сохраняет такую cookie. Для HTTP поставьте `COOKIE_SECURE=false` и `NGINX_CONF=nginx.conf`, затем пересоздайте контейнеры: `docker compose up -d`.

**`backend` не становится healthy.** Смотрите `docker compose logs backend`. Типичные причины: `DATABASE_URL` не совпадает с `POSTGRES_*`, база ещё не готова (бэкенд ждёт healthy `postgres`), не задан `DATABASE_URL`, неверный `APP_TIMEZONE`.

**Нет пользователей на форме входа.** Не заданы `SEED_MANAGER_PASSWORD` и `SEED_WORKER_PASSWORD`, либо том уже содержал базу, созданную без этих паролей. После правки пустого тома поможет `docker compose down -v` и повторный запуск.
