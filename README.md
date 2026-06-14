# 🐹 Go + Gin REST API — Demo

![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-Web_Framework-008ECF)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-7-DC382D?logo=redis&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)
![Architecture](https://img.shields.io/badge/Architecture-Clean-orange)
![License](https://img.shields.io/badge/License-MIT-green)

> **Demo / reference implementation** of a production-style Go REST API. **This is not company
> code** — it ships with seeded mock data and runs entirely locally.

A clean, batteries-included Go API boilerplate using **Gin**, **PostgreSQL (sqlx)** and **Redis**,
organised with **Clean Architecture** (handler → usecase → repository) and the cross-cutting
concerns you actually need: **JWT auth middleware**, **Redis caching**, **request validation**,
**structured logging (zerolog)**, **SQL migrations**, and a **health check**.

---

## ✨ Features

- **Clean Architecture** — `domain` (entities + ports) at the center; `usecase`, `repository` and Gin `handler` depend inward.
- **JWT auth middleware** — public reads; writes require a Bearer token.
- **Redis caching** — read-through cache on `GET /products/:id`, invalidated on update/delete; cache fails open.
- **Request validation** — Gin binding tags (`binding:"required,gt=0"`).
- **Structured logging** — zerolog, one JSON line per request.
- **SQL migrations** — embedded `*.up.sql` run on startup; schema + seed data.
- **Health check** — `/health` pings the database.
- **Multi-stage Docker build** producing a small static binary; `docker compose` for Postgres + Redis + API.

## 🏛️ Architecture

```mermaid
flowchart LR
    subgraph Delivery
        H[Gin handlers + middleware]
    end
    subgraph Application
        U[usecases]
    end
    subgraph Domain
        D[entities + repository/cache ports]
    end
    subgraph Infrastructure
        R[(sqlx → PostgreSQL)]
        C[(Redis)]
    end
    H --> U --> D
    U --> R
    U --> C
    H -. JWT verify .-> JWT[jwt.Manager]
```

**Request flow for `GET /products/:id`:**

```mermaid
sequenceDiagram
    participant Client
    participant Gin as Gin handler
    participant UC as ProductUsecase
    participant Redis
    participant PG as PostgreSQL
    Client->>Gin: GET /api/v1/products/1
    Gin->>UC: GetByID(1)
    UC->>Redis: GET product:1
    alt cache hit
        Redis-->>UC: JSON
    else miss
        UC->>PG: SELECT * FROM products WHERE id=1
        PG-->>UC: row
        UC->>Redis: SET product:1 (60s)
    end
    UC-->>Gin: product
    Gin-->>Client: 200 JSON
```

## 🧱 Project structure

```
go-gin-rest-api-demo/
├── cmd/api/main.go            # composition root + startup
├── internal/
│   ├── config/                # env-driven config
│   ├── domain/                # entities, repository & cache PORTS, sentinel errors
│   ├── usecase/               # business logic (+ unit tests)
│   ├── repository/            # sqlx implementations of the ports
│   ├── handler/               # Gin handlers + router
│   ├── middleware/            # JWT auth, request logging, panic recovery
│   └── pkg/                   # logger, jwt, redis cache, database, response helpers
├── migrations/                # embedded SQL migrations
├── Dockerfile · docker-compose.yml · Makefile
```

## 🚀 Run it locally

**Prerequisites:** Docker Desktop.

```bash
docker compose up --build      # or: make up
```

| Service     | URL                                    |
|-------------|----------------------------------------|
| API         | http://localhost:8080/api/v1           |
| Health      | http://localhost:8080/health           |
| PostgreSQL  | localhost:5434 (`postgres`/`postgres`) |
| Redis       | localhost:6381                         |

On startup the API connects with retry, runs migrations (creating tables + seeding 3 products),
and seeds an admin login.

### Endpoints

| Method | Path                     | Auth   | Description                  |
|--------|--------------------------|--------|------------------------------|
| POST   | `/api/v1/auth/login`     | public | Get a JWT                    |
| GET    | `/api/v1/products`       | public | List (pagination via query)  |
| GET    | `/api/v1/products/:id`   | public | Get one (Redis cached)       |
| POST   | `/api/v1/products`       | JWT    | Create                       |
| PUT    | `/api/v1/products/:id`   | JWT    | Update                       |
| DELETE | `/api/v1/products/:id`   | JWT    | Delete                       |
| GET    | `/health`                | public | Liveness + DB ping           |

### Quick demo

```bash
# 1) Login (seeded admin)
curl -s localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@demo.local","password":"Admin@123"}'

# 2) Create a product (use the token from step 1)
curl -s localhost:8080/api/v1/products \
  -H "Authorization: Bearer <TOKEN>" -H 'Content-Type: application/json' \
  -d '{"name":"Gold Plan","price":2990,"stock":25}'

# 3) Read it back (second call is served from Redis)
curl -s localhost:8080/api/v1/products/1
```

## 🧪 Local dev & tests

```bash
make run     # go run ./cmd/api  (needs local Postgres + Redis — see .env.example)
make test    # go test ./...  (usecase unit tests with in-memory fakes)
make build   # static binary in ./bin
```

## 📝 Notes

- The Redis cache and DB are real services in Docker, but all data is seeded/mock — nothing
  external is contacted.
- Migrations run on startup for the demo; a production setup might gate them behind a CLI step.

## 📄 License

[MIT](./LICENSE) © 2026 Sira Sirapavarad
