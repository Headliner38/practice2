.PHONY: build run test clean docker-build docker-up docker-down

# Переменные
APP_NAME=notes-service
MAIN_PATH=cmd/server/main.go
DOCKER_COMPOSE_FILE=docker-compose.yml

# Сборка приложения
build:
	go build -o bin/$(APP_NAME) $(MAIN_PATH)

# Запуск приложения локально
run:
	go run $(MAIN_PATH)

# Запуск тестов
test:
	go test -v ./...

# Загрузка зависимостей
deps:
	go mod download
	go mod tidy

# Очистка
clean:
	rm -rf bin/
	go clean

# Docker команды
docker-build:
	docker-compose -f $(DOCKER_COMPOSE_FILE) build

docker-up:
	docker-compose -f $(DOCKER_COMPOSE_FILE) up -d

docker-down:
	docker-compose -f $(DOCKER_COMPOSE_FILE) down

docker-logs:
	docker-compose -f $(DOCKER_COMPOSE_FILE) logs -f

# Полный перезапуск с Docker
restart: docker-down docker-build docker-up

# Форматирование кода
fmt:
	go fmt ./...

# Линтинг
lint:
	golangci-lint run

# Показать справку
help:
	@echo "Доступные команды:"
	@echo "  build        - Собрать приложение"
	@echo "  run          - Запустить приложение локально"
	@echo "  test         - Запустить тесты"
	@echo "  deps         - Загрузить зависимости"
	@echo "  clean        - Очистить артефакты сборки"
	@echo "  docker-build - Собрать Docker образ"
	@echo "  docker-up    - Запустить с Docker Compose"
	@echo "  docker-down  - Остановить Docker контейнеры"
	@echo "  docker-logs  - Посмотреть логи Docker"
	@echo "  restart      - Полный перезапуск с Docker"
	@echo "  fmt          - Форматировать код"
	@echo "  lint         - Запустить линтер"
	@echo "  help         - Показать эту справку"
