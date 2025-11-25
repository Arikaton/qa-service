# QA Service

Сервис вопросов и ответов на Go.

## Стек
- Go (net/http)
- GORM
- PostgreSQL
- Миграции через goose
- Docker, docker-compose
- Логгирование
- Тесты (httptest, testify)

## Архитектура
- `cmd/api/main.go` — точка входа
- `internal/http` — HTTP-слой
- `internal/db` — работа с БД
- `internal/models` — модели
- `internal/config` — конфиг
- `migrations/` — миграции goose

## Запуск

1. Соберите и запустите сервис:
   ```sh
   docker-compose up --build
   ```
2. API будет доступен на `localhost:8080`

## Миграции
Миграции применяются автоматически через сервис `migrate` в docker-compose.

## Тесты
Запуск тестов:
```sh
docker run --rm -v $(pwd):/app -w /app golang:1.24 go test ./...
```

## Примеры эндпоинтов
- `GET /questions` — список вопросов
- `POST /questions` — создать вопрос
- `GET /questions/{id}` — получить вопрос
- `DELETE /questions/{id}` — удалить вопрос (каскадно удаляет ответы)
- `POST /questions/{id}/answers` — добавить ответ
- `GET /answers/{id}` — получить ответ
- `DELETE /answers/{id}` — удалить ответ