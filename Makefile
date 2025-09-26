# Real Estate API - Development Makefile

.PHONY: help
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Development Commands:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@echo ''
	@echo 'Production: Push to main branch for automated CI/CD deployment'

# Development Environment
up: ## Start development environment
	docker-compose up --build

down: ## Stop development environment
	docker-compose down

restart: ## Restart API service after code changes
	docker-compose restart api

logs: ## View all service logs
	docker-compose logs -f

clean: ## Clean up containers and volumes
	docker-compose down -v
	docker system prune -f

# Development Tools
dev: ## Run API locally (requires local PostgreSQL)
	go run main.go

test: ## Run Go tests
	go test -v ./...

build: ## Build Go binary
	go build -o bin/real-estate main.go

# Database (Development)
migrate-up: ## Run migrations (development)
	docker run --rm -v $(PWD)/migrations:/migrations --network host \
		migrate/migrate:v4.17.0 -path=/migrations \
		-database "postgres://postgres:password@localhost:5432/real_estate_db?sslmode=disable" up

migrate-down: ## Rollback last migration (development)
	docker run --rm -v $(PWD)/migrations:/migrations --network host \
		migrate/migrate:v4.17.0 -path=/migrations \
		-database "postgres://postgres:password@localhost:5432/real_estate_db?sslmode=disable" down 1

# CI/CD Setup
setup-cicd: ## Show CI/CD setup guide
	@echo "📖 See CICD_SETUP.md for complete setup instructions"
	@echo "🚀 Production deployment: push to main branch"