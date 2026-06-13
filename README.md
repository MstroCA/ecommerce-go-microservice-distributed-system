# ShopGo — Production-Grade E-Commerce Microservices Platform

A full-stack e-commerce platform built with **Go microservices**, **DDD + Hexagonal Architecture**, **CQRS**, **Kafka**, **PostgreSQL**, **Redis**, and a **Next.js 14** frontend.

## Architecture

```
                          ┌─────────────────────┐
                          │   Next.js Frontend   │  :3000
                          └──────────┬──────────┘
                                     │
                          ┌──────────▼──────────┐
                          │     API Gateway      │  :8080
                          │  (JWT auth, proxy,   │
                          │   rate limiting)     │
                          └──┬──┬──┬──┬──┬──────┘
                             │  │  │  │  │
          ┌──────────────────┘  │  │  │  └─────────────────────┐
          ▼                     ▼  ▼  ▼                         ▼
   ┌─────────────┐  ┌─────────────────────┐  ┌─────────────────────┐
   │ user-service│  │  product-service    │  │  inventory-service  │
   │   :8081     │  │    :8082            │  │     :8085           │
   └─────────────┘  └─────────────────────┘  └─────────────────────┘
          │                     │                         │
          ▼                     ▼                         ▼
   ┌──────────────────────────────────────────────────────────────┐
   │                         Kafka                                │
   │  user.created  product.created  order.created  payment.*    │
   └──────────────────────────────────────────────────────────────┘
          ▲                     ▲                         ▲
   ┌─────────────┐  ┌─────────────────────┐  ┌─────────────────────┐
   │ order-service│  │  payment-service   │  │notification-service │
   │   :8083     │  │    :8084            │  │     :8086           │
   └─────────────┘  └─────────────────────┘  └─────────────────────┘
```

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.22 |
| Architecture | DDD + Hexagonal + CQRS |
| HTTP Framework | gin-gonic/gin |
| Database | PostgreSQL 16 + pgx/v5 |
| Cache | Redis 7 |
| Message Broker | Apache Kafka |
| Migrations | golang-migrate |
| Auth | JWT (HS256) — access + refresh tokens |
| Observability | Prometheus + Grafana + Jaeger (OTel) |
| Logging | zerolog (structured JSON) |
| Hot Reload | air |
| Frontend | Next.js 14 + TypeScript + Tailwind CSS |
| State Mgmt | Zustand |
| Containers | Docker + Docker Compose |
| Orchestration | Kubernetes (Deployments, HPA, StatefulSets) |
| Testing | testify + testcontainers-go |

## Services

| Service | Port | Description |
|---------|------|-------------|
| api-gateway | 8080 | Reverse proxy, JWT validation, rate limiting |
| user-service | 8081 | Auth, user management (full DDD) |
| product-service | 8082 | Catalog, categories, full-text search |
| order-service | 8083 | Order lifecycle, CQRS |
| payment-service | 8084 | Payment processing |
| inventory-service | 8085 | Stock management, Kafka consumer |
| notification-service | 8086 | Event-driven notifications |
| frontend | 3000 | Next.js 14 SPA |

## Infrastructure

| Service | Port | Description |
|---------|------|-------------|
| PostgreSQL | 5432 | Primary database (5 DBs) |
| Redis | 6379 | Caching + sessions |
| Kafka | 29092 | Message broker |
| Kafka UI | 8090 | Visual Kafka management |
| Jaeger | 16686 | Distributed tracing |
| Prometheus | 9090 | Metrics scraping |
| Grafana | 3001 | Dashboards |

## Quick Start

### Prerequisites
- Docker & Docker Compose
- Go 1.22+
- Node.js 20+
- make

### Run Everything

```bash
# Clone and enter directory
cd POC-GO

# Copy environment files
cp .env.example .env.development

# Start all infrastructure + services
make docker-up

# Or start just infrastructure (run services locally)
make infra-up
```

### Development (Hot Reload)

```bash
# Run individual service with air
make dev-user-service
make dev-product-service
make dev-order-service

# Frontend
make frontend-dev
```

### Database Migrations

```bash
# Run migrations for all services
make migrate-up-user-service
make migrate-up-product-service
make migrate-up-order-service
make migrate-up-payment-service
make migrate-up-inventory-service
```

### Testing

```bash
# Unit tests
make test-user-service

# Integration tests (spins up real Postgres via testcontainers)
make test-integration-user-service

# Coverage
make coverage-user-service
```

### Kubernetes

```bash
# Apply all K8s manifests
make k8s-apply

# Check status
make k8s-status

# Delete
make k8s-delete
```

## Project Structure

```
POC-GO/
├── services/
│   ├── user-service/
│   │   ├── cmd/server/          # Entrypoint + wiring
│   │   ├── config/              # Viper config
│   │   ├── internal/
│   │   │   ├── domain/          # Entity, VO, Repository interface, Events
│   │   │   ├── application/     # Commands, Queries, Handlers (CQRS)
│   │   │   ├── infrastructure/  # Postgres, Redis, Kafka adapters
│   │   │   └── interfaces/      # HTTP handlers, router, middleware, DTOs
│   │   ├── migrations/          # SQL migration files
│   │   └── pkg/                 # JWT, logger, metrics, tracer, errors
│   ├── product-service/         # Same DDD structure
│   ├── order-service/           # Same DDD structure
│   ├── payment-service/
│   ├── inventory-service/
│   ├── notification-service/
│   └── api-gateway/
├── frontend/                    # Next.js 14 + TypeScript + Tailwind
│   └── src/
│       ├── app/                 # App Router pages
│       ├── components/          # Reusable UI components
│       ├── lib/                 # API client (axios)
│       └── store/               # Zustand state (auth, cart)
├── infra/
│   ├── k8s/                     # Kubernetes manifests
│   └── monitoring/
│       ├── prometheus/          # Prometheus config
│       └── grafana/             # Dashboards + provisioning
├── scripts/
│   └── init-db.sh               # Creates all databases
├── docker-compose.yml
├── Makefile
└── .env.example
```

## DDD / Hexagonal Architecture

Each service follows the same layered structure:

```
Domain Layer (core business logic)
  ├── entity/       — Aggregates with behavior (User, Product, Order…)
  ├── valueobject/  — Immutable types (Email, Money…)
  ├── repository/   — Port interfaces (Go interfaces)
  └── event/        — Domain events published to Kafka

Application Layer (use cases)
  ├── command/      — Write operations (CreateUserCommand…)
  ├── query/        — Read operations + DTOs
  └── handler/      — Command/Query handlers (CQRS)

Infrastructure Layer (adapters)
  ├── persistence/postgres/ — Repository implementations (pgx)
  ├── cache/redis/          — Cache adapter
  └── messaging/kafka/      — Producer + Consumer

Interface Layer (driving adapters)
  ├── http/handler/     — Gin HTTP handlers
  ├── http/middleware/  — Auth, Logger, Metrics
  ├── http/router/      — Route registration
  └── http/dto/         — Request/Response types
```

## Kafka Topics

| Topic | Producer | Consumers |
|-------|----------|-----------|
| `user.created` | user-service | notification-service |
| `user.updated` | user-service | — |
| `product.created` | product-service | inventory-service |
| `product.stock_updated` | inventory-service | product-service |
| `order.created` | order-service | payment-service, inventory-service, notification-service |
| `order.confirmed` | order-service | notification-service |
| `order.shipped` | order-service | notification-service |
| `order.delivered` | order-service | notification-service |
| `payment.completed` | payment-service | order-service, inventory-service |

## Observability

- **Metrics**: `GET /metrics` on every service (Prometheus scrapes all)
- **Tracing**: OTel → OTLP gRPC → Jaeger at `http://localhost:16686`
- **Logging**: zerolog JSON structured logs with `service`, `version`, `request_id`, `trace_id`
- **Grafana**: `http://localhost:3001` (admin/admin) — pre-provisioned dashboard

## Frontend Pages

| Route | Description |
|-------|-------------|
| `/` | Landing page with hero, categories, features |
| `/products` | Product listing with search + filters |
| `/products/[id]` | Product detail + add to cart |
| `/cart` | Shopping cart with quantity controls |
| `/checkout` | Checkout form + order placement |
| `/login` | JWT authentication |
| `/register` | User registration |
| `/dashboard` | User orders + account overview |

## Environment Variables

See `.env.example` for all available variables. Key ones:

```env
APP_ENV=development
SERVER_PORT=8081
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=user_db
REDIS_HOST=redis
REDIS_PORT=6379
KAFKA_BROKERS=kafka:9092
JWT_SECRET=your-256-bit-secret
OTEL_ENDPOINT=jaeger:4317
LOG_LEVEL=debug
LOG_FORMAT=pretty   # or json
```

## License

MIT
