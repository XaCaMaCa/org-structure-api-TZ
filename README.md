# API оргструктуры

[![CI](https://github.com/XaCaMaCa/org-structure-api-TZ/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/XaCaMaCa/org-structure-api-TZ/actions/workflows/ci.yml)

Сервис отдаёт HTTP API для дерева подразделений и сотрудников: создать департамент, добавить сотрудника, получить узел с дочерними отделами, переименовать или перенести ветку, удалить каскадом или с переносом сотрудников в другой отдел.

Стек: Go (см. `go.mod`), стандартный `net/http`, GORM, PostgreSQL, миграции goose, Docker Compose. Миграции лежат в репозитории и накатываются при старте приложения.

- Контракт API: **OpenAPI 3.0** — [`docs/openapi.yaml`](docs/openapi.yaml) (можно вставить в [Swagger Editor](https://editor.swagger.io/)).
- Зависимости: **Dependabot** в `.github/dependabot.yml` (еженедельные PR по `go.mod` и GitHub Actions).

---

## Что нужно установить

- **Docker Desktop** (или другой Docker с Compose) — если хотите поднять всё одной командой.
- Либо **Go** и отдельно **PostgreSQL 16+**, если запускаете сервис без Docker.

---

## Запуск через Docker (рекомендуется)

В корне репозитория:

```bash
docker compose up --build
```

Поднимутся Postgres и API. Когда в логах появится сообщение о прослушивании порта, сервис готов.

- Проверка, что жив: откройте в браузере или выполните  
  `http://localhost:8080/health` — в ответ должно быть текстом **`ok`**.
- Основное API: **`http://localhost:8080`** (например `POST /departments/`).

Остановить: в том же терминале `Ctrl+C` или в другом окне `docker compose down`.

---

## Запуск без Docker (только Go + своя Postgres)

1. Создайте базу и пользователя (можно как в compose: пользователь `app`, пароль `app`, база `org`).
2. Задайте строку подключения и при необходимости адрес HTTP:

```bash
export DATABASE_URL="postgres://app:app@127.0.0.1:5432/org?sslmode=disable"
export HTTP_ADDR=":8080"   # необязательно, по умолчанию так же
go run ./cmd/server
```

На Windows в PowerShell:

```powershell
$env:DATABASE_URL = "postgres://app:app@127.0.0.1:5432/org?sslmode=disable"
go run ./cmd/server
```

Переменная **`DATABASE_URL` обязательна** — без неё процесс сразу завершится с ошибкой конфигурации.

---

## Переменные окружения

| Переменная | Обязательность | Значение по умолчанию | Смысл |
|------------|----------------|------------------------|--------|
| `DATABASE_URL` | да | — | Подключение к PostgreSQL (как в `docker-compose` для сервиса `api`). |
| `HTTP_ADDR` | нет | `:8080` | Адрес, на котором слушает HTTP-сервер. |

В `docker-compose.yml` для контейнера `api` уже прописаны нужные значения.

---

## Примеры запросов

Идентификаторы в примерах (`1`, `2`) замените на те, что вернёт ваше API после создания сущностей.

**Linux / macOS** (`curl`):

```bash
curl -sS -X POST "http://localhost:8080/departments/" \
  -H "Content-Type: application/json" \
  -d '{"name":"Company"}'

curl -sS -X POST "http://localhost:8080/departments/1/employees/" \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Ivan Petrov","position":"Engineer","hired_at":"2024-01-02"}'

curl -sS "http://localhost:8080/departments/1?depth=2&include_employees=true"

curl -sS -X PATCH "http://localhost:8080/departments/2" \
  -H "Content-Type: application/json" \
  -d '{"parent_id":null}'

curl -sS -i -X DELETE "http://localhost:8080/departments/2?mode=cascade"

curl -sS -i -X DELETE "http://localhost:8080/departments/2?mode=reassign&reassign_to_department_id=1"
```

**Windows PowerShell** с телом JSON удобнее отправлять через `Invoke-RestMethod` (с `curl.exe` бывают проблемы с кавычками):

```powershell
Invoke-RestMethod -Uri "http://localhost:8080/departments/" -Method Post `
  -ContentType "application/json; charset=utf-8" `
  -Body (@{ name = "Company" } | ConvertTo-Json -Compress)
```

Типичные коды ответов: **200** успех, **201** создано, **204** удалено без тела; **400** неверный ввод, **404** не найдено, **409** конфликт (например дубликат имени у соседей или цикл при смене родителя), **422** нельзя выполнить `reassign`, если у отдела есть дочерние подразделения.

---

## Тесты

В репозитории настроен **GitHub Actions** (`.github/workflows/ci.yml`): на push и pull request в `main`/`master` гоняются юнит-тесты и интеграционные тесты с поднятым **Postgres 16** в job.

Обычные тесты (база не нужна):

```bash
go test ./...
```

Интеграционные тесты с реальной Postgres (нужна доступная БД; строка по умолчанию совпадает с `docker-compose`):

```bash
docker compose up -d postgres
go test -tags=integration -timeout 2m ./internal/httpserver
```

Своя строка подключения:

```bash
export INTEGRATION_DATABASE_URL="postgres://..."
go test -tags=integration -timeout 2m ./internal/httpserver
```

Если Postgres недоступен, интеграционные тесты будут **пропущены** (SKIP), а не падать — это нормально для машины без БД.

---

## Структура каталогов (кратко)

- `cmd/server` — точка входа, миграции goose при старте, HTTP-сервер.
- `internal/httpserver` — маршруты, обработчики, JSON.
- `internal/service` — бизнес-логика (дерево, циклы, удаление).
- `internal/store` — GORM и запросы к Postgres.
- `internal/validate`, `internal/domain`, `internal/models`, `internal/config` — валидация, ошибки, сущности, конфиг.
- `dbmigrations` — SQL-миграции для goose.
- `docs` — описание контракта API (OpenAPI).

---

## Нюансы по сравнению с формулировкой ТЗ

Реализованы все пять методов API и ограничения из задания (длины полей, уникальность имён среди «соседей», запрет цикла и самоссылки, каскадное удаление на уровне БД и т.д.).

Отдельно стоит иметь в виду при разборе с проверяющим:

- Для **PATCH** тело не должно быть пустым: нужно хотя бы одно из полей `name` или `parent_id` (так убрана неоднозначность «пустого» PATCH).
- Режим **`reassign`** при наличии **дочерних** департаментов возвращает **422** — в ТЗ не описано, куда девать дочерние узлы; реализован безопасный отказ.
- Идентификаторы в JSON — **числа** (`int64` в коде), в ТЗ слово «int» — по смыслу то же.
- В **GET** `/departments/{id}` при `include_employees=true` массив **employees** сортируется по **`full_name` ASC**, при равных именах — по **`id` ASC** (SQL: `department_id ASC, full_name ASC, id ASC`); в ТЗ допустимо «по `created_at` или `full_name`» — выбран стабильный вариант по ФИО.

---
