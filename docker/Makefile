.PHONY: help up down build rebuild logs ps health clean env shell-backend shell-frontend

COMPOSE := docker compose -f ../docker-compose.yml
ENV_FILE := ../.env

help: ## Show available targets
	@echo Available targets:
	@echo   env              Copy .env.example to .env if missing
	@echo   up               Start all services in detached mode
	@echo   down             Stop and remove containers
	@echo   build            Build application images
	@echo   rebuild          Rebuild application images without cache
	@echo   logs             Tail logs from all services
	@echo   ps               Show service status
	@echo   health           Wait for all services to become healthy
	@echo   clean            Stop containers and remove volumes
	@echo   shell-backend    Open a shell in the backend container
	@echo   shell-frontend   Open a shell in the frontend container

ifeq ($(OS),Windows_NT)
env: ## Copy .env.example to .env if missing
	@powershell -NoProfile -Command "if (-not (Test-Path '$(ENV_FILE)')) { Copy-Item '../.env.example' '$(ENV_FILE)'; Write-Host 'Created .env from .env.example' } else { Write-Host '.env already exists' }"

health: ## Wait for all services to become healthy
	@powershell -NoProfile -File health.ps1
else
env: ## Copy .env.example to .env if missing
	@test -f $(ENV_FILE) || cp ../.env.example $(ENV_FILE)

health: ## Wait for all services to become healthy
	@bash health.sh
endif

up: env ## Start all services in detached mode
	$(COMPOSE) up -d

down: ## Stop and remove containers
	$(COMPOSE) down

build: env ## Build application images
	$(COMPOSE) build

rebuild: env ## Rebuild application images without cache
	$(COMPOSE) build --no-cache

logs: ## Tail logs from all services
	$(COMPOSE) logs -f

ps: ## Show service status
	$(COMPOSE) ps

clean: down ## Stop containers and remove volumes
	$(COMPOSE) down -v

shell-backend: ## Open a shell in the backend container
	$(COMPOSE) exec backend sh

shell-frontend: ## Open a shell in the frontend container
	$(COMPOSE) exec frontend sh
