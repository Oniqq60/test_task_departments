# API Организационной Структуры

REST API для управления подразделениями и сотрудниками организации с поддержкой иерархической структуры.

## Описание проекта

Проект реализует API для работы с организационной структурой компании, включая:
- Управление подразделениями (создание, чтение, обновление, удаление)
- Поддержку иерархии подразделений (дерево вложенности)
- Управление сотрудниками внутри подразделений
- Каскадное удаление и переназначение сотрудников

## Технологии

- **Язык**: Go 1.21
- **Фреймворк**: net/http (стандартная библиотека)
- **ORM**: GORM
- **База данных**: PostgreSQL 15
- **Миграции**: goose
- **Контейнеризация**: Docker, Docker Compose

## Быстрый старт

### Запуск с помощью Docker Compose

```bash
docker-compose up --build
```

После запуска API будет доступно по адресу: `http://localhost:8080`

### Проверка работоспособности

```bash
curl http://localhost:8080/health
```

Ответ:
```json
{"status":"ok"}
```

## Переменные окружения

| Переменная | Описание | Значение по умолчанию |
|------------|----------|----------------------|
| `SERVER_HOST` | Хост сервера | `0.0.0.0` |
| `SERVER_PORT` | Порт сервера | `8080` |
| `DB_HOST` | Хост базы данных | `postgres` |
| `DB_PORT` | Порт базы данных | `5432` |
| `DB_USER` | Пользователь БД | `postgres` |
| `DB_PASSWORD` | Пароль БД | `postgres` |
| `DB_NAME` | Имя базы данных | `org_structure` |
| `DB_SSLMODE` | Режим SSL | `disable` |

## API Endpoints

### 1. Создать подразделение

**POST** `/departments/`

Тело запроса:
```json
{
  "name": "IT Department",
  "parent_id": null
}
```

Ответ (201 Created):
```json
{
  "id": 1,
  "name": "IT Department",
  "parent_id": null,
  "created_at": "2024-01-01T00:00:00Z"
}
```

### 2. Создать сотрудника в подразделении

**POST** `/departments/{id}/employees/`

Тело запроса:
```json
{
  "full_name": "Иван Иванов",
  "position": "Разработчик",
  "hired_at": "2024-01-01"
}
```

Ответ (201 Created):
```json
{
  "id": 1,
  "department_id": 1,
  "full_name": "Иван Иванов",
  "position": "Разработчик",
  "hired_at": "2024-01-01T00:00:00Z",
  "created_at": "2024-01-01T00:00:00Z"
}
```

### 3. Получить подразделение с деталями

**GET** `/departments/{id}`

Параметры запроса:
- `depth` (int, по умолчанию 1, максимум 5) — глубина вложенных подразделений
- `include_employees` (bool, по умолчанию true) — включать ли сотрудников

Ответ (200 OK):
```json
{
  "id": 1,
  "name": "IT Department",
  "parent_id": null,
  "created_at": "2024-01-01T00:00:00Z",
  "employees": [...],
  "children": [...]
}
```

### 4. Обновить подразделение

**PATCH** `/departments/{id}`

Тело запроса:
```json
{
  "name": "New Name",
  "parent_id": 2
}
```

### 5. Удалить подразделение

**DELETE** `/departments/{id}?mode=cascade`

Параметры:
- `mode` — `cascade` или `reassign`
- `reassign_to_department_id` — обязательно для режима `reassign`

Ответ (204 No Content)

## Валидация и ограничения

### Подразделения
- `name`: не пустой, длина 1-200 символов
- Уникальность имени в рамках одного родителя
- Нельзя сделать подразделение родителем самого себя
- Нельзя создать цикл в иерархии (409 Conflict)

### Сотрудники
- `full_name`: не пустой, длина 1-200 символов
- `position`: не пустой, длина 1-200 символов

## Локальная разработка

```bash
go mod download
goose -dir migrations postgres "user=postgres password=postgres dbname=org_structure host=localhost port=5432 sslmode=disable" up
go run cmd/main.go
```
