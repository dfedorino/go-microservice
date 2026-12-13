# go-microservice

Микросервис на Go для управления пользователями. Пользователи хранятся в памяти. Изменения логируются асинхронно, уведомления сохраняются в бакете `user-events` в MinIO.

## Запуск

```sh
docker compose up --build
```

## API

| Путь | Методы |
| --- | --- |
| `/api/users` | `GET`, `POST` |
| `/api/users/{id}` | `GET`, `PUT`, `DELETE` |
| `/metrics` | `GET` |

Тело для `POST` и `PUT` — `{"name":"Иван","email":"ivan@example.test"}`.

## Нагрузочный тест

```sh
wrk -t12 -c500 -d60s http://localhost:8080/api/users
```

Prometheus собирает число запросов, задержки и ошибки. Лимит — 1000 запросов/с с burst 5000. При превышении лимита API возвращает HTTP 429.
