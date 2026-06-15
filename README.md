### Сборка контейнеров
```shell
docker build -t app -f scripts/Dockerfile .
```

### Запуск контейнеров
```shell
docker compose -f scripts/docker-compose.yml --env-file .env up -d
```

### Запуск миграций
```shell
docker exec -it em-test-app-app-1 migrate -path migrations -database 'postgres://postgres:postgres_password@db:5432/postgres?sslmode=disable' up
```

### Сгенерировать coverage файл
```shell
docker exec -it em-test-app-app-1 go test ./... -coverprofile=coverage.out && docker exec -it em-test-app-app-1 go tool cover -html=coverage.out -o coverage.html
```

### Сгенерировать swagger документацию
```shell
docker exec -it em-test-app-app-1 swag init -g cmd/app/main.go -o docs --parseInternal
```

## Примеры запросов
### Create
```shell
curl --location 'http://localhost:8080/api/subscriptions' \
--header 'Content-Type: application/json' \
--data '{
    "service_name": "YD",
    "price": 1000,
    "start_date": "2025-06",
    "user_uuid": "5eaaafaa-3103-4a84-b354-3525add9e227"
}'
```

### Update
```shell
curl --location --request PUT 'http://localhost:8080/api/subscriptions/db81e221-37e0-40fc-bf97-9ca175c3fac6dd' \
--header 'Content-Type: application/json' \
--data '{
    "service_name": "YD2",
    "price": 30,
    "start_date": "2024-08"
}'
```

### GetList
```shell
curl --location 'http://localhost:8080/api/subscriptions'
```

### GetByUuid
```shell
curl --location 'http://localhost:8080/api/subscriptions/db81e221-37e0-40fc-bf97-9ca175c3fac6'
```

### Сумма подписок
```shell
curl --location 'http://localhost:8080/api/subscriptions/cost' \
--header 'Content-Type: application/json' \
--data '{
    "service_name": "YD",
    "user_uuid": "5eaaafaa-3103-4a84-b354-3525add9e227",
    "start_date": "2024-08",
    "end_date": "2027-11"
}'
```