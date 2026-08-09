# Expense Share

Go-based **Splitwise-style** expense sharing API: users, groups, flexible expense splits, balances, and pairwise debts.

> **Scaffold status (P0):** Modular monolith with domain model, services, Postgres repositories, REST handlers, migrations, Docker Compose, HLD, and unit tests for split math. Ready for feature completion and Keycloak / ADK later.

---

## Should this be microservices?

**No — not at the start.** Use a **modular monolith**.

| Why monolith first | Why not microservices yet |
|--------------------|---------------------------|
| Expenses + balances are one transactional domain | Splitting forces distributed transactions |
| One team / early product | Ops overhead (deploy, mesh, observability) |
| Faster iteration on split/balance rules | Premature service boundaries |
| Clear packages can extract later | No scale or team-split pressure yet |

**Extract later when justified:** Keycloak (auth), ADK agent worker, notifications, or a dedicated ledger if write scale demands it.

Full rationale: [`docs/HLD.md`](docs/HLD.md).

---

## Features (requirements map)

| Requirement | Status | Notes |
|-------------|--------|--------|
| 1. Create user | Scaffolded | `POST /api/v1/users` |
| 2. Create group + add members | Scaffolded | Owner auto-added; `POST .../members` |
| 3. Expense splits | Domain + API | `equal`, `exact` (custom), `percentage` |
| 4. Check balance | Scaffolded | Group + per-user |
| 5. Share between people | Scaffolded | `GET /api/v1/balances/between` |
| Postgres | Yes | Schema in `migrations/` |
| Docker / Compose | Yes | `api` + `postgres` |
| Keycloak OAuth | Stub | `internal/adapter/auth` + compose comments |
| AI agents (ADK) | Planned | External worker; tools call this API |

Amounts are **integer minor units** (e.g. `10000` = $100.00).

---

## Architecture (high level)

```
cmd/api                     composition root
internal/
  domain/                   pure entities + split rules
  ports/                    repository interfaces
  service/                  use cases
  adapter/
    http/                   REST
    postgres/               repositories
    auth/                   Keycloak stub
  config/  platform/        env, db, logger, ids
migrations/                 SQL schema
docs/HLD.md                 detailed design
```

**Dependency rule:** adapters → services → domain (domain has no I/O).

See **[docs/HLD.md](docs/HLD.md)** for context diagram, data model, split rules, balance model, and roadmap.

---

## Project layout

```
expense-share/
├── cmd/api/                 # HTTP server entrypoint
├── internal/
│   ├── adapter/
│   │   ├── auth/            # OIDC/Keycloak placeholder
│   │   ├── http/            # router, handlers, DTOs, middleware
│   │   └── postgres/        # User, Group, Expense, Balance, Settlement repos
│   ├── config/
│   ├── domain/              # user, group, expense, balance, settlement
│   ├── ports/               # interfaces
│   ├── platform/            # db, logger, id
│   └── service/             # application services
├── migrations/              # 000001_init up/down
├── deployments/             # future Keycloak / agent notes
├── scripts/smoke.sh         # end-to-end curl smoke test
├── docs/HLD.md
├── docker-compose.yml
├── Dockerfile
├── Makefile
└── README.md
```

---

## Quick start

### Prerequisites

- Go **1.22+**
- Docker + Docker Compose

### Run with Docker (recommended)

```bash
cd expense-share
docker compose up --build -d
curl -s http://localhost:8080/health
# {"status":"ok"}
```

Schema is applied on **first** Postgres start via `docker-entrypoint-initdb.d`.  
To reset DB volume: `docker compose down -v`.

### Run API on host + Postgres in Docker

```bash
docker compose up -d postgres
export DATABASE_URL='postgres://expense:expense@localhost:5432/expense_share?sslmode=disable'
go mod tidy
go run ./cmd/api
```

### Smoke test

```bash
chmod +x scripts/smoke.sh
./scripts/smoke.sh
```

### Tests

```bash
go test ./...
```

---

## API (v1)

Base: `http://localhost:8080/api/v1`

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Liveness |
| POST | `/users` | Create user |
| GET | `/users/{id}` | Get user |
| POST | `/groups` | Create group (`created_by`, `currency`) |
| GET | `/groups/{id}` | Get group |
| POST | `/groups/{id}/members` | Add members `{ "user_ids": [...] }` |
| GET | `/groups/{id}/members` | List members |
| POST | `/groups/{id}/expenses` | Add expense (see splits below) |
| GET | `/groups/{id}/expenses` | List expenses |
| GET | `/groups/{id}/balances` | All pairwise + per-user nets |
| GET | `/groups/{id}/balances/users/{userId}` | One user’s position |
| GET | `/balances/between?user_a=&user_b=&group_id=` | Pair debt (A owes B if amount > 0) |
| POST | `/groups/{id}/settlements` | Record a payment |

### Example: equal split

```bash
curl -s -X POST http://localhost:8080/api/v1/groups/$GID/expenses \
  -H 'Content-Type: application/json' \
  -d '{
    "paid_by": "'$ALICE'",
    "amount": 10000,
    "description": "Dinner",
    "split_type": "equal",
    "participant_ids": ["'"$ALICE"'","'"$BOB"'"]
  }'
```

### Example: exact (custom amounts)

```json
{
  "paid_by": "<alice>",
  "amount": 10000,
  "description": "Hotel",
  "split_type": "exact",
  "exact_shares": {
    "<alice>": 3000,
    "<bob>": 7000
  }
}
```

### Example: percentage

```json
{
  "paid_by": "<alice>",
  "amount": 10000,
  "description": "Cab",
  "split_type": "percentage",
  "percent_shares": {
    "<alice>": 40,
    "<bob>": 60
  }
}
```

Dev identity (until Keycloak): optional header `X-User-ID`.

---

## Configuration

| Env | Default | Description |
|-----|---------|-------------|
| `HTTP_ADDR` | `:8080` | Listen address |
| `DATABASE_URL` | local postgres URL | pgx connection string |
| `LOG_LEVEL` | `info` | `debug` / `info` / `warn` / `error` |
| `AUTH_ENABLED` | `false` | When true, JWT path (not implemented yet) |
| `KEYCLOAK_JWKS_URL` | empty | Future JWKS |
| `KEYCLOAK_ISSUER` | empty | Future issuer |

Copy `.env.example` for local use.

---

## Roadmap

| Phase | Work |
|-------|------|
| **P0** | Scaffold (this repo) |
| **P1** | Hardening: more tests, edge cases, OpenAPI |
| **P2** | Settlements UX, debt simplification, migrate tool |
| **P3** | Keycloak OIDC middleware + user linking via `external_subject` |
| **P4** | ADK agents as separate process; tools → REST |
| **P5** | Extract services only if needed |

---

## Design notes

1. **Money:** always minor units (`int64`); never float for storage.
2. **Equal remainder:** first N participants get +1 cent so sum equals total.
3. **Balances:** computed on read from expenses + settlements (simple & correct); can materialize later.
4. **Auth:** handlers stay free of Keycloak details; middleware injects principal later.
5. **Agents:** never write domain logic inside ADK; call this API.

---

## License

Internal / educational scaffold — add a license when you open-source.
