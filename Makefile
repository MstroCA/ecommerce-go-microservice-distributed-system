.PHONY: all help setup infra-up infra-down docker-up docker-down docker-build docker-logs docker-ps docker-clean \
        dev-% build-% build-all test-% test-integration-% test-all coverage-% \
        migrate-up-% migrate-down-% migrate-all lint-% lint-all fmt vet-all tidy-% tidy-all \
        swagger-% prometheus-reload grafana-open jaeger-open kafka-ui-open \
        k8s-apply k8s-delete k8s-status

# ─── Variables ───────────────────────────────────────────────────────────────
SERVICES  := user-service product-service order-service payment-service inventory-service notification-service api-gateway
GO        := go
DC        := docker compose
VERSION   ?= 1.0.0

# ─── Colors ──────────────────────────────────────────────────────────────────
RED    := \033[0;31m
GREEN  := \033[0;32m
YELLOW := \033[0;33m
BLUE   := \033[0;34m
CYAN   := \033[0;36m
RESET  := \033[0m

# ─── Help ────────────────────────────────────────────────────────────────────
help: ## Show available commands
	@printf "\n$(BLUE)╔══════════════════════════════════════════════════╗$(RESET)\n"
	@printf "$(BLUE)║      E-Commerce Microservices Platform           ║$(RESET)\n"
	@printf "$(BLUE)╚══════════════════════════════════════════════════╝$(RESET)\n\n"
	@grep -E '^[a-zA-Z_%/-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  $(GREEN)%-30s$(RESET) %s\n", $$1, $$2}'
	@printf "\n"

# ─── Setup ───────────────────────────────────────────────────────────────────
setup: ## Initial project setup (copy .env, tidy modules)
	@printf "$(CYAN)Setting up project...$(RESET)\n"
	@cp -n .env.example .env.development 2>/dev/null || true
	@make tidy-all
	@printf "$(GREEN)Setup complete! Run 'make infra-up' to start infrastructure.$(RESET)\n"

# ─── Infrastructure ──────────────────────────────────────────────────────────
infra-up: ## Start infrastructure only (DB, Redis, Kafka, monitoring)
	@printf "$(GREEN)Starting infrastructure...$(RESET)\n"
	$(DC) up -d postgres redis zookeeper kafka kafka-ui jaeger prometheus grafana

infra-down: ## Stop infrastructure services
	$(DC) stop postgres redis zookeeper kafka kafka-ui jaeger prometheus grafana

docker-up: ## Start ALL services (infra + microservices + frontend)
	@printf "$(GREEN)Starting all services...$(RESET)\n"
	$(DC) up -d

docker-down: ## Stop all services
	$(DC) down

docker-build: ## Build all Docker images
	@printf "$(CYAN)Building all images...$(RESET)\n"
	$(DC) build --parallel

docker-logs: ## Follow logs from all services
	$(DC) logs -f

docker-logs-%: ## Follow logs from a specific service (e.g. make docker-logs-user-service)
	$(DC) logs -f $*

docker-ps: ## Show running containers
	$(DC) ps

docker-clean: ## Remove all containers, volumes, and local images
	@printf "$(RED)WARNING: This will delete all volumes and data!$(RESET)\n"
	$(DC) down -v --rmi local

docker-restart-%: ## Restart a specific service
	$(DC) restart $*

# ─── Development (hot reload with Air) ───────────────────────────────────────
dev-%: ## Run service with hot reload (e.g. make dev-user-service)
	@printf "$(GREEN)Starting $* with hot reload...$(RESET)\n"
	cd services/$* && air

# ─── Build ───────────────────────────────────────────────────────────────────
build-%: ## Build binary for a service (e.g. make build-user-service)
	@printf "$(CYAN)Building $*...$(RESET)\n"
	cd services/$* && CGO_ENABLED=0 $(GO) build \
		-ldflags="-w -s -X main.Version=$(VERSION)" \
		-o bin/$* ./cmd/server

build-all: ## Build all service binaries
	@for svc in $(SERVICES); do \
		printf "$(CYAN)Building $$svc...$(RESET)\n"; \
		cd services/$$svc && CGO_ENABLED=0 $(GO) build -ldflags="-w -s" -o bin/$$svc ./cmd/server; \
		cd ../..; \
	done
	@printf "$(GREEN)All services built.$(RESET)\n"

# ─── Testing ─────────────────────────────────────────────────────────────────
test-%: ## Run unit tests for a service (e.g. make test-user-service)
	@printf "$(YELLOW)Unit tests: $*$(RESET)\n"
	cd services/$* && $(GO) test -v -race -count=1 -timeout=30s ./internal/...

test-integration-%: ## Run integration tests with testcontainers (e.g. make test-integration-user-service)
	@printf "$(YELLOW)Integration tests: $*$(RESET)\n"
	cd services/$* && $(GO) test -v -race -count=1 -timeout=120s -tags=integration ./...

test-all: ## Run unit tests for all services
	@for svc in $(SERVICES); do \
		printf "$(YELLOW)Testing $$svc...$(RESET)\n"; \
		cd services/$$svc && $(GO) test -race -count=1 -timeout=60s ./... 2>&1 || true; \
		cd ../..; \
	done

coverage-%: ## Generate HTML coverage report for a service
	@printf "$(CYAN)Coverage: $*$(RESET)\n"
	cd services/$* && \
		$(GO) test -coverprofile=coverage.out ./... && \
		$(GO) tool cover -html=coverage.out -o coverage.html
	@printf "$(GREEN)Report: services/$*/coverage.html$(RESET)\n"

# ─── Migrations ──────────────────────────────────────────────────────────────
migrate-up-%: ## Run DB migrations up for a service (e.g. make migrate-up-user-service)
	@printf "$(GREEN)Migrating up: $*$(RESET)\n"
	cd services/$* && $(GO) run ./cmd/migrate up

migrate-down-%: ## Roll back DB migrations for a service
	@printf "$(YELLOW)Migrating down: $*$(RESET)\n"
	cd services/$* && $(GO) run ./cmd/migrate down

migrate-all: ## Run migrations for all services with a DB
	@for svc in user-service product-service order-service payment-service inventory-service; do \
		printf "$(GREEN)Migrating $$svc...$(RESET)\n"; \
		make migrate-up-$$svc; \
	done

# ─── Code Quality ────────────────────────────────────────────────────────────
lint-%: ## Run golangci-lint for a service
	cd services/$* && golangci-lint run ./...

lint-all: ## Run golangci-lint for all services
	@for svc in $(SERVICES); do \
		printf "$(BLUE)Linting $$svc...$(RESET)\n"; \
		cd services/$$svc && golangci-lint run ./... && cd ../..; \
	done

fmt: ## Format all Go source files
	@for svc in $(SERVICES); do \
		cd services/$$svc && gofmt -w . && cd ../..; \
	done
	@printf "$(GREEN)Formatting done.$(RESET)\n"

vet-all: ## Run go vet for all services
	@for svc in $(SERVICES); do \
		printf "$(BLUE)Vet: $$svc$(RESET)\n"; \
		cd services/$$svc && $(GO) vet ./... && cd ../..; \
	done

# ─── Dependency Management ───────────────────────────────────────────────────
tidy-%: ## Run go mod tidy for a service
	cd services/$* && $(GO) mod tidy

tidy-all: ## Run go mod tidy for all services
	@for svc in $(SERVICES); do \
		printf "$(CYAN)Tidying $$svc...$(RESET)\n"; \
		cd services/$$svc && $(GO) mod tidy && cd ../..; \
	done

# ─── Swagger / API Docs ──────────────────────────────────────────────────────
swagger-%: ## Generate Swagger docs for a service
	cd services/$* && swag init -g cmd/server/main.go -o docs

# ─── Monitoring ──────────────────────────────────────────────────────────────
prometheus-reload: ## Hot-reload Prometheus config
	curl -s -X POST http://localhost:9090/-/reload && printf "$(GREEN)Prometheus reloaded.$(RESET)\n"

grafana-open: ## Open Grafana in browser
	open http://localhost:3001

jaeger-open: ## Open Jaeger UI in browser
	open http://localhost:16686

kafka-ui-open: ## Open Kafka UI in browser
	open http://localhost:8090

# ─── Kubernetes ──────────────────────────────────────────────────────────────
k8s-apply: ## Apply all K8s manifests
	kubectl apply -f infra/k8s/namespace.yaml
	kubectl apply -f infra/k8s/configmap.yaml
	kubectl apply -f infra/k8s/

k8s-delete: ## Delete all K8s resources
	kubectl delete -f infra/k8s/ --ignore-not-found

k8s-status: ## Show K8s resource status in ecommerce namespace
	kubectl get all -n ecommerce

# ─── Frontend ────────────────────────────────────────────────────────────────
frontend-dev: ## Run Next.js dev server
	cd frontend && npm run dev

frontend-build: ## Build Next.js for production
	cd frontend && npm run build

frontend-install: ## Install frontend dependencies
	cd frontend && npm install

.DEFAULT_GOAL := help
