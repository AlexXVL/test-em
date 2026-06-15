build:
	docker build -t app -f scripts/Dockerfile .
run:
	docker compose -f scripts/docker-compose.yml --env-file .env up -d
migrate-up:
	docker exec -it em-test-app-app-1 migrate -path migrations -database 'postgres://postgres:postgres_password@db:5432/postgres?sslmode=disable' up
migrate-down:
	docker exec -it em-test-app-app-1 migrate -path migrations -database 'postgres://postgres:postgres_password@db:5432/postgres?sslmode=disable' down
coverage_html:
	docker exec -it em-test-app-app-1 go test ./... -coverprofile=coverage.out && docker exec -it em-test-app-app-1 go tool cover -html=coverage.out -o coverage.html
swagger:
	docker exec -it em-test-app-app-1 swag init -g cmd/app/main.go -o docs --parseInternal