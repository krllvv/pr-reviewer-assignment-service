# PR Reviewer Assignment Service

Микросервис, который автоматически назначает ревьюеров на Pull Request’ы (PR), а также позволяет управлять командами и участниками.

### Стек технологий

- Язык Go 1.25.1
- HTTP-роутер gorilla/mux 
- База данных PostgreSQL 15
- Миграции с помощью golang-migrate
- Контейнеризация с помощью Dockerfile и Docker Compose

### Запуск проекта

1. Склонируйте репозиторий
```bash
  git clone https://github.com/krllvv/pr-reviewer-assignment-service
  cd pr-reviewer-assignment-service
```

2. Создайте файл `.env` и вставьте в него значения из `env.example`.

3. Запустите с помощью docker-compose
```bash
  docker-compose up --build
```

### Примеры запросов

#### POST /team/add
```bash
curl -L 'http://localhost:8080/team/add' \
-H 'Content-Type: application/json' \
-d '{
    "team_name": "backend",
    "members": [
      {
        "user_id": "550e8400-e29b-41d4-a716-446655440000",
        "username": "Alice",
        "is_active": true
      },
      {
        "user_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
        "username": "Bob",
        "is_active": true
      }
    ]
  }'
```

#### GET /team/get

```bash
curl -L 'http://localhost:8080/team/get?team_name=backend' \
-H 'Content-Type: application/json'
```


### Вопросы и некоторые моменты
Возникли некоторые вопросы в ходе решения:
- Не было сказано, какие коды ответа должны выдавать другие ошибки, не описанные в API. Сделал исходя из доступных в enum
- Почему-то для существующей команды используется код ошибки 400, а для существующего PR используется код ошибки 409, что логичнее. Не совсем понял этот момент, но сделал в соответствии с тем, как было описано
- Не описана авторизация в задании, хотя в /users/setIsActive есть упоминание админского токена
- В своем решении я решил использовать uuid вместо string для id