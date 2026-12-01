# MarketSphere — Scalable C2C Marketplace

MarketSphere is an engineering-focused peer-to-peer (C2C) marketplace MVP built to demonstrate practical **Backend Engineering**, **QA Automation**, and **Platform Engineering**. It pairs a modular monolith **Go (Gin + GORM + PostgreSQL)** backend with a **Next.js (App Router + TypeScript + Tailwind CSS)** frontend, transaction-safe purchasing with PostgreSQL row locking, automated unit/integration/E2E tests, Docker Compose, and GitHub Actions CI/CD.

---

## Problem Statement

Peer-to-peer marketplaces must solve real engineering challenges beyond CRUD screens:
- **Concurrency & Double-Selling**: Two buyers attempting to purchase the same listing simultaneously must never create duplicate orders.
- **Authorization Boundaries**: Sellers can only modify their own listings, buyers/sellers can only view their own order histories, and admins have strictly gated moderation powers.
- **Monetary Accuracy**: Prices must never use floating-point types.

---

## Features

- **Authentication & RBAC**: Registration, login, bcrypt password hashing, HS256 JWT tokens, protected routes, and `USER` / `ADMIN` role-based access control.
- **Product Management**: Create, edit, and delete own listings with title, description, decimal price, category, image URL, condition (`NEW`, `LIKE_NEW`, `GOOD`, `FAIR`), and status (`ACTIVE`, `SOLD`, `ARCHIVED`).
- **Product Discovery**: Full-text title search, category filtering, min/max price filtering, sorting (`newest`, `price_asc`, `price_desc`), and pagination.
- **Wishlist**: Add/remove active products with duplicate prevention (both application-level and PostgreSQL `UNIQUE (user_id, product_id)` constraint).
- **Simulated Orders**: Transaction-safe checkout using PostgreSQL `SELECT ... FOR UPDATE`, self-purchase prevention, buyer purchase history, and seller sales history. *(No real payment processing is implemented.)*
- **Admin Dashboard**: Marketplace statistics (`total_users`, `total_active_products`, `total_sold_products`, `total_orders`), full product moderation list, and validated status transitions.
- **OpenAPI 3.0.3 Spec**: Documented in `backend/docs/openapi.yaml` and served at `GET /docs/openapi.yaml`.

---

## Technology Stack

| Layer | Technologies |
|---|---|
| **Backend** | Go, Gin, GORM, PostgreSQL, `shopspring/decimal`, UUID, JWT (`golang-jwt/jwt/v5`), bcrypt, `log/slog` |
| **Frontend** | Next.js (App Router), React, TypeScript, Tailwind CSS, Lucide Icons |
| **Testing** | Go `testing`, Testify, PostgreSQL integration tests, Playwright E2E |
| **Infrastructure** | Docker (multi-stage builds), Docker Compose, GitHub Actions |

---

## Architecture

MarketSphere is intentionally built as a **modular monolith** rather than microservices. A modular monolith enforces clean separation of concerns (`handlers → services → repositories`) with ACID PostgreSQL transactions while avoiding distributed-systems overhead at MVP scale.

```mermaid
flowchart TD
    A["Next.js Frontend (App Router + TypeScript)"] -->|REST JSON + Bearer JWT| B["Go REST API (Gin + Middleware)"]
    B --> C["Service Layer (Business Logic & Validation)"]
    C --> D["Repository Layer (GORM + Context-Aware Queries)"]
    D --> E[("PostgreSQL 16 (ACID + Row Locking)")]
```

### Authentication Flow

```mermaid
sequenceDiagram
    participant U as User / Browser
    participant FE as Next.js Frontend
    participant API as Go API (Gin)
    participant DB as PostgreSQL

    U->>FE: Submit Login / Register
    FE->>API: POST /api/v1/auth/login
    API->>DB: Lookup user by email
    API->>API: Verify bcrypt hash & sign HS256 JWT
    API-->>FE: 200 OK { access_token, user }
    FE->>API: Subsequent requests (Authorization: Bearer <token>)
    API->>API: AuthRequired + RequireRoles middleware
```

### Transactional Purchase Workflow

```mermaid
sequenceDiagram
    participant B1 as Buyer 1
    participant B2 as Buyer 2
    participant API as OrderRepository
    participant DB as PostgreSQL

    B1->>API: POST /api/v1/orders { product_id }
    B2->>API: POST /api/v1/orders { product_id }
    API->>DB: BEGIN TX (Buyer 1)
    API->>DB: SELECT * FROM products WHERE id = ? FOR UPDATE
    Note over DB: Row locked by Buyer 1; Buyer 2 waits
    API->>DB: UPDATE products SET status = 'SOLD'
    API->>DB: INSERT INTO orders (...)
    API->>DB: COMMIT TX (Buyer 1) -> 201 Created
    DB-->>API: Row lock released to Buyer 2 (status = SOLD)
    API-->>B2: ROLLBACK -> 409 Conflict (product no longer available)
```

### CI/CD Pipeline

```mermaid
flowchart LR
    A["Push / PR"] --> B["Backend: gofmt, vet, unit tests, build"]
    A --> C["Frontend: typecheck, lint, next build"]
    B --> D["DB Integration: Postgres 16 + Row-Locking Concurrency Test"]
    D --> E["Playwright E2E: Live Postgres + Go API + Next.js"]
    C --> E
```

---

## Repository Structure

```text
marketsphere/
├── backend/
│   ├── cmd/server/main.go
│   ├── docs/openapi.yaml
│   ├── internal/
│   │   ├── config/
│   │   ├── database/
│   │   ├── handlers/
│   │   ├── middleware/
│   │   ├── models/
│   │   ├── repositories/
│   │   ├── routes/
│   │   ├── services/
│   │   └── utils/
│   ├── migrations/001_init.sql
│   ├── tests/
│   ├── Dockerfile
│   └── go.mod
├── frontend/
│   ├── src/
│   │   ├── app/
│   │   ├── components/
│   │   ├── context/
│   │   ├── lib/
│   │   └── types/
│   ├── tests/marketplace.spec.ts
│   ├── playwright.config.ts
│   ├── Dockerfile
│   └── package.json
├── .github/workflows/ci.yml
├── docker-compose.yml
├── .env.example
├── PROJECT_STATUS.md
└── README.md
```

---

## Database Schema Overview

Defined in [backend/migrations/001_init.sql](backend/migrations/001_init.sql):
- **`users`**: `id (UUID PK)`, `name`, `email (UNIQUE)`, `password_hash`, `role (USER|ADMIN)`, `created_at`, `updated_at`
- **`categories`**: `id (UUID PK)`, `name (UNIQUE)`, `created_at`
- **`products`**: `id (UUID PK)`, `seller_id (FK users)`, `category_id (FK categories)`, `title`, `description`, `price (NUMERIC(12,2))`, `image_url`, `condition`, `status`, `created_at`, `updated_at`
- **`wishlists`**: `id (UUID PK)`, `user_id (FK users)`, `product_id (FK products)`, `created_at`, `UNIQUE (user_id, product_id)`
- **`orders`**: `id (UUID PK)`, `buyer_id (FK users)`, `seller_id (FK users)`, `product_id (FK products)`, `amount (NUMERIC(12,2))`, `status`, `created_at`

---

## API Endpoint Overview

Full OpenAPI 3.0.3 documentation is in [backend/docs/openapi.yaml](backend/docs/openapi.yaml) and served at `GET /docs/openapi.yaml`.

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| `GET` | `/health` | Public | Service & database health check |
| `POST` | `/api/v1/auth/register` | Public | Register a new account |
| `POST` | `/api/v1/auth/login` | Public | Login and receive JWT |
| `GET` | `/api/v1/auth/me` | Bearer | Current authenticated user |
| `GET` | `/api/v1/categories` | Public | List product categories |
| `GET` | `/api/v1/products` | Public | Search, filter, sort, paginate active products |
| `GET` | `/api/v1/products/:id` | Public | Product details |
| `POST` | `/api/v1/products` | Bearer | Create listing |
| `PUT` | `/api/v1/products/:id` | Bearer (Owner) | Edit own listing |
| `DELETE` | `/api/v1/products/:id` | Bearer (Owner) | Delete own listing |
| `GET` | `/api/v1/wishlist` | Bearer | View saved products |
| `POST` | `/api/v1/wishlist/:productId` | Bearer | Add active product to wishlist |
| `DELETE` | `/api/v1/wishlist/:productId` | Bearer | Remove product from wishlist |
| `POST` | `/api/v1/orders` | Bearer | Transaction-safe simulated purchase |
| `GET` | `/api/v1/orders/purchases` | Bearer | Buyer purchase history |
| `GET` | `/api/v1/orders/sales` | Bearer | Seller received orders |
| `GET` | `/api/v1/admin/stats` | Admin | Marketplace statistics |
| `GET` | `/api/v1/admin/products` | Admin | List all products across statuses |
| `PATCH` | `/api/v1/admin/products/:id/status` | Admin | Moderate product status |

---

## Docker Setup

1. Copy the example environment file:
   ```bash
   cp .env.example .env
   ```
2. Start PostgreSQL, the Go backend, and the Next.js frontend:
   ```bash
   docker compose up --build
   ```
3. Access the application:
   - Frontend: `http://localhost:3000`
   - Backend API: `http://localhost:8080/health`
   - OpenAPI Spec: `http://localhost:8080/docs/openapi.yaml`

---

## Local Development Setup

### Backend
```bash
cp .env.example .env
cd backend
go run ./cmd/server
```

### Frontend
```bash
cd frontend
cp .env.example .env.local
npm install
npm run dev
```

---

## Testing Strategy

```bash
# Backend unit tests
cd backend && go test -v ./...

# Backend PostgreSQL integration & concurrent purchase test
cd backend && TEST_DATABASE_URL="postgres://marketsphere:marketsphere_dev_password@localhost:5432/marketsphere_test?sslmode=disable" go test -v -race -run TestIntegration ./tests/...

# Frontend typecheck, lint & build
cd frontend && npm run typecheck && npm run lint && npm run build

# Playwright E2E tests (requires PostgreSQL, backend on :8080, frontend on :3000)
cd frontend && npx playwright install chromium && npm run test:e2e
```

---

## Environment Variables

See [.env.example](.env.example) for all variables (`APP_ENV`, `PORT`, `LOG_LEVEL`, `CORS_ALLOWED_ORIGINS`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE`, `TEST_DATABASE_URL`, `JWT_SECRET`, `JWT_EXPIRATION_HOURS`, `SEED_ADMIN_NAME`, `SEED_ADMIN_EMAIL`, `SEED_ADMIN_PASSWORD`, `NEXT_PUBLIC_API_URL`).

---

## Known Limitations & Future Improvements

- **Token Storage**: Bearer JWT is stored in `localStorage` for this MVP; migrating to HttpOnly, Secure, SameSite cookies with refresh tokens is recommended for production.
- **Image Uploads**: Currently uses external image URLs; future iterations should add signed S3/GCS uploads.
- **Search**: Uses PostgreSQL `ILIKE`; future iterations can add PostgreSQL `tsvector` full-text search or trigram indexes (`pg_trgm`).
- **Payments**: Simulated checkout only; real payment integration (e.g., Stripe Connect) would require idempotency keys and webhook handling.
