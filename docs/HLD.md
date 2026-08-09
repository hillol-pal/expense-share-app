# Expense Share — High Level Design (HLD)

## 1. Overview

**Expense Share** is a Splitwise-style application that lets users create groups, record shared expenses with flexible split strategies, and query balances / pairwise debts.

| Attribute | Decision |
|-----------|----------|
| Language | Go 1.22+ |
| Architecture | **Modular monolith** (not microservices initially) |
| Database | PostgreSQL 16 |
| API style | REST (JSON) over HTTP |
| Auth (later) | Keycloak (OAuth2 / OIDC) |
| AI (later) | Agents via ADK (agent development kit) |
| Packaging | Docker + Docker Compose |

---

## 2. Microservices vs Modular Monolith

### Recommendation: **Modular monolith first**

| Criterion | Modular monolith | Microservices |
|-----------|------------------|---------------|
| Domain coupling | Expenses, balances, groups are **strongly transactional** | Split forces distributed transactions / sagas |
| Team size | Single team / early product | Multiple autonomous teams |
| Ops cost | One deployable, one DB | N services, mesh, observability |
| Iteration speed | Fast | Slower until domain stabilizes |
| Extract later | Yes — clear package boundaries | — |

**When to extract services later**

1. **Identity / Auth** — already planned as Keycloak (external).
2. **Notification / settlements** — if async volume grows.
3. **AI agent service** — natural boundary via ADK; talk to core API over HTTP/gRPC.
4. **Ledger/balance engine** — only if write scale or multi-region isolation requires it.

**Anti-pattern to avoid:** splitting `user`, `group`, `expense` into separate deployables on day one — they share ACID balance invariants.

---

## 3. System Context

```
┌─────────────┐     HTTPS/JSON      ┌──────────────────────────┐
│  Web / CLI  │ ──────────────────► │  Expense Share API       │
│  Mobile     │                     │  (Go modular monolith)   │
└─────────────┘                     └────────────┬─────────────┘
                                                 │
                    ┌────────────────────────────┼────────────────────────────┐
                    │                            │                            │
                    ▼                            ▼                            ▼
           ┌────────────────┐          ┌─────────────────┐          ┌────────────────┐
           │   PostgreSQL   │          │ Keycloak (TBD)  │          │  AI Agents TBD │
           │   primary DB   │          │ OIDC / OAuth2   │          │  ADK sidecar   │
           └────────────────┘          └─────────────────┘          └────────────────┘
```

---

## 4. Logical Architecture (Hexagonal / Ports & Adapters)

```
cmd/api                    → composition root, wiring
internal/
  domain/                  → pure business entities & rules (no I/O)
  ports/                   → repository & external interfaces
  service/                 → application use-cases / orchestration
  adapter/
    http/                  → REST handlers, DTOs, middleware
    postgres/              → repository implementations
    auth/                  → Keycloak adapter (stub)
  config/                  → env-based configuration
  platform/                → DB pool, logger, ID generation
```

**Dependency rule:** `domain` ← `service` ← `adapter`. Domain never imports adapters.

### Bounded contexts (packages today → services tomorrow)

| Context | Responsibility |
|---------|----------------|
| **User** | User identity profile (local mirror; auth source of truth later = Keycloak) |
| **Group** | Groups, membership |
| **Expense** | Expenses, split strategies, ledger entries |
| **Balance** | Aggregated balances, pairwise “who owes whom” |
| **Settlement** | Record payments that reduce debt (scaffold) |
| **Auth** (future) | JWT validation via Keycloak JWKS |
| **Agent** (future) | Natural-language expense ops via ADK |

---

## 5. Core Domain Model

### 5.1 Entities

```
User
  id, email, display_name, created_at

Group
  id, name, created_by, created_at

GroupMember
  group_id, user_id, role (owner|member), joined_at

Expense
  id, group_id, paid_by, amount (minor units), currency
  description, split_type (equal|exact|percentage)
  created_at

ExpenseShare
  expense_id, user_id
  share_amount (resolved minor units)
  share_percent (optional, for percentage splits)

LedgerEntry  (optional normalized form; can derive from ExpenseShare)
  id, group_id, from_user, to_user, amount, expense_id, type (expense|settlement)

Settlement
  id, group_id, from_user, to_user, amount, note, created_at
```

**Money:** store amounts as **integer minor units** (e.g. cents) to avoid floating-point errors. Currency is ISO 4217 (`USD`, `INR`, …).

### 5.2 Split strategies

| Type | Rule |
|------|------|
| `equal` | Amount ÷ N participants; remainder cents distributed fairly (largest remainder or sequential +1) |
| `exact` | Caller provides absolute share per user; sum **must** equal total |
| `percentage` | Caller provides % per user; sum **must** be 100; convert to minor units with remainder handling |

Participants may be a **subset** of group members (not always the full group).

### 5.3 Balance model

For each expense where `P` paid `T` and share of user `U` is `S_u`:

- If `U ≠ P`: **U owes P** amount `S_u` (within the group).
- Net pairwise balance in a group:

  \[
  net(A,B) = \sum owed(A \to B) - \sum owed(B \to A) + settlements
  \]

**API views:**

1. **User balance in group** — net for one user vs others.
2. **Group balances** — all pairwise nets (or simplified debts).
3. **Pair share** — balance between two specific users (optionally scoped to a group).

**Simplification (phase 2):** greedy debt simplification (minimize number of transfers) — not required for v1 scaffolding.

---

## 6. Use Cases (Application Services)

| Use case | Description |
|----------|-------------|
| CreateUser | Register local user profile |
| CreateGroup | Create group + add creator as owner |
| AddGroupMembers | Add users to group |
| AddExpense | Validate split, persist expense + shares, update balance projections |
| GetGroupBalances | List nets for all members in a group |
| GetUserBalance | Single user’s position in a group |
| GetPairBalance | How much A owes B (group-scoped or global) |
| RecordSettlement | Payment that reduces debt |

---

## 7. API Surface (REST — scaffold)

Base path: `/api/v1`

| Method | Path | Purpose |
|--------|------|---------|
| POST | `/users` | Create user |
| GET | `/users/{id}` | Get user |
| POST | `/groups` | Create group |
| GET | `/groups/{id}` | Get group |
| POST | `/groups/{id}/members` | Add members |
| GET | `/groups/{id}/members` | List members |
| POST | `/groups/{id}/expenses` | Add expense |
| GET | `/groups/{id}/expenses` | List expenses |
| GET | `/groups/{id}/balances` | Group balances |
| GET | `/groups/{id}/balances/users/{userId}` | User balance in group |
| GET | `/balances/between` | Pair balance (`user_a`, `user_b`, optional `group_id`) |
| POST | `/groups/{id}/settlements` | Record settlement |
| GET | `/health` | Liveness |

OpenAPI file can be added under `api/openapi.yaml` in a later PR.

---

## 8. Data Architecture

### 8.1 PostgreSQL

- Single database `expense_share` for the monolith.
- Schema owned via versioned SQL migrations (`migrations/`).
- Use transactions for: create expense + shares + balance updates.
- Indexes: `(group_id)` on expenses/members; unique `(group_id, user_id)` on members; `(user_a, user_b, group_id)` on balance projection if materialized.

### 8.2 Balance storage options

| Approach | Pros | Cons |
|----------|------|------|
| **A. Compute on read** from expenses + settlements | Simple, always correct | Heavier reads |
| **B. Materialized `balances` table** updated in same TX | Fast reads | Write path complexity |

**Scaffold default:** Approach A (compute on read) for correctness and simplicity. Switch to B when read latency matters.

---

## 9. Cross-Cutting Concerns

### Auth (future — Keycloak)

```
Client → Keycloak (password/code flow) → JWT
API middleware validates JWT (issuer, audience, signature via JWKS)
Map `sub` → local user (JIT provision on first login)
```

Placeholder: `internal/adapter/auth` with no-op / header-based dev identity until Keycloak lands.

### AI agents (future — ADK)

- Separate process or in-process worker using ADK.
- Tools call the same REST/gRPC API (never bypass domain services).
- Example tools: `create_expense`, `get_balances`, `suggest_settlement`.
- Do **not** embed agent logic inside domain packages.

### Observability (later)

- Structured logging (`slog`) from day one.
- Metrics + tracing hooks when services extract.

---

## 10. Deployment Topology (current)

```
docker-compose
  ├── api          (Go binary / multi-stage Dockerfile)
  └── postgres     (volume + healthcheck)
```

Future:

```
  ├── keycloak (+ keycloak db or shared)
  ├── agent-worker (ADK)
  └── (optional) migrate job
```

---

## 11. Non-Functional Requirements

| NFR | Target (initial) |
|-----|------------------|
| Consistency | Strong for expense writes (Postgres TX) |
| Idempotency | Optional `Idempotency-Key` on expense create (phase 2) |
| Currency | Single currency per group (v1 simplification) |
| Concurrency | Optimistic locking / TX isolation for balance writes if materialized |
| Config | 12-factor env vars |

---

## 12. Phased Roadmap

| Phase | Deliverable |
|-------|-------------|
| **P0 — this scaffold** | Project layout, domain types, ports, HTTP stubs, migrations, Docker, HLD, README |
| **P1** | Full repository impl, split math, balance queries, integration tests |
| **P2** | Settlements, debt simplification, OpenAPI |
| **P3** | Keycloak OIDC middleware + user linking |
| **P4** | ADK agents for conversational expense ops |
| **P5** | Extract services only if scale/team demands |

---

## 13. Risk & Design Notes

1. **Rounding:** equal/percentage splits must document remainder distribution; never drop cents.
2. **Subset participants:** validate all share users are group members.
3. **Immutability:** prefer expense void + correction over silent edit (auditability).
4. **Auth timing:** keep handlers free of auth details; inject `Principal` via middleware later.
5. **Microservices temptation:** wait for real scaling or team boundaries.

---

## 14. Glossary

| Term | Meaning |
|------|---------|
| Split | How an expense total is allocated to participants |
| Share | One participant’s portion of an expense |
| Balance | Net position after expenses and settlements |
| Settlement | Explicit payment reducing debt between two users |
| Modular monolith | Single deployable with clear internal modules |
