include .env
export

.PHONY: run swagger migrate-up migrate-down migrate-create help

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

help:
	@echo "Available commands:"
	@echo "  make run            - Run the application"
	@echo "  make swagger        - Generate Swagger documentation"
	@echo "  make migrate-up     - Run all up migrations"
	@echo "  make migrate-down   - Run all down migrations"
	@echo "  make migrate-create - Create new migration files"
	@echo "  make help           - Show this help message"
