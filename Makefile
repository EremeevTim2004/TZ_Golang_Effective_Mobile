.PHONY: build run swag test docker-up docker-down db-up db-down

# Основные команды
build:
	go build -o bin/server ./cmd/main.go

run:
	go run ./cmd/main.go

# Генерация Swagger-документации (требуется установленный swag: go install github.com/swaggo/swag/cmd/swag@latest)
swag:
	swag init -g cmd/main.go -o docs

# Запуск тестов
test:
	go test -v ./...

# Docker-compose команды
docker-up:
	docker-compose up --build

docker-down:
	docker-compose down

# Отдельный запуск базы данных (если нужно локально)
db-up:
	docker-compose up -d db

db-down:
	docker-compose down db