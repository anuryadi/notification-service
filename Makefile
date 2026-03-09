include .env
export

.PHONY: run swagger migrate-up migrate-down migrate-create help test lint docker-build docker-up docker-down security-check mocks sonar

run:
	go run cmd/api/main.go

swagger:
	swag init -g cmd/api/main.go -o docs

migrate-up:
	@echo "Running migrations up..."
	@for file in migrations/*.up.sql; do \
		echo "Executing $$file"; \
		PGPASSWORD=${DB_PASSWORD} psql -h ${DB_HOST} -p ${DB_PORT} -U ${DB_USER} -d ${DB_NAME} -f $$file; \
	done
	@echo "Migrations completed"

migrate-down:
	@echo "Running migrations down..."
	@for file in $$(ls -r migrations/*.down.sql); do \
		echo "Executing $$file"; \
		PGPASSWORD=${DB_PASSWORD} psql -h ${DB_HOST} -p ${DB_PORT} -U ${DB_USER} -d ${DB_NAME} -f $$file; \
	done
	@echo "Rollback completed"

migrate-create:
	@read -p "Enter migration name: " name; \
	timestamp=$$(date +%Y%m%d%H%M%S); \
	touch migrations/$${timestamp}_$${name}.up.sql; \
	touch migrations/$${timestamp}_$${name}.down.sql; \
	echo "Created migrations/$${timestamp}_$${name}.up.sql"; \
	echo "Created migrations/$${timestamp}_$${name}.down.sql"

mocks:
	@chmod +x scripts/generate-mocks.sh
	@./scripts/generate-mocks.sh

test:
	@chmod +x scripts/test.sh
	@./scripts/test.sh

lint:
	@chmod +x scripts/lint.sh
	@./scripts/lint.sh

security-check:
	@chmod +x scripts/security-check.sh
	@./scripts/security-check.sh

sonar:
	@chmod +x scripts/sonar-scan.sh
	@./scripts/sonar-scan.sh

sonar-up:
	docker-compose -f docker-compose.sonar.yml up -d

sonar-down:
	docker-compose -f docker-compose.sonar.yml down

docker-build:
	docker-compose build

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f app

help:
	@echo "Available commands:"
	@echo "  make run            - Run the application"
	@echo "  make swagger        - Generate Swagger documentation"
	@echo "  make migrate-up     - Run all up migrations"
	@echo "  make migrate-down   - Run all down migrations"
	@echo "  make migrate-create - Create new migration files"
	@echo "  make mocks          - Generate mocks for testing"
	@echo "  make test           - Run tests with coverage"
	@echo "  make lint           - Run linters"
	@echo "  make security-check - Run security checks"
	@echo "  make sonar          - Run SonarQube analysis"
	@echo "  make sonar-up       - Start SonarQube server"
	@echo "  make sonar-down     - Stop SonarQube server"
	@echo "  make docker-build   - Build Docker image"
	@echo "  make docker-up      - Start Docker containers"
	@echo "  make docker-down    - Stop Docker containers"
	@echo "  make docker-logs    - View application logs"
	@echo "  make help           - Show this help message"
