-- Expense Share initial schema
-- Money stored as BIGINT minor units (e.g. cents).

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE users (
    id                UUID PRIMARY KEY,
    email             TEXT NOT NULL UNIQUE,
    display_name      TEXT NOT NULL,
    external_subject  TEXT UNIQUE, -- Keycloak OIDC sub (nullable until auth)
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE groups (
    id          UUID PRIMARY KEY,
    name        TEXT NOT NULL,
    currency    CHAR(3) NOT NULL DEFAULT 'USD',
    created_by  UUID NOT NULL REFERENCES users (id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE group_members (
    group_id   UUID NOT NULL REFERENCES groups (id) ON DELETE CASCADE,
    user_id    UUID NOT NULL REFERENCES users (id),
    role       TEXT NOT NULL CHECK (role IN ('owner', 'member')),
    joined_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (group_id, user_id)
);

CREATE INDEX idx_group_members_user ON group_members (user_id);

CREATE TABLE expenses (
    id           UUID PRIMARY KEY,
    group_id     UUID NOT NULL REFERENCES groups (id) ON DELETE CASCADE,
    paid_by      UUID NOT NULL REFERENCES users (id),
    amount       BIGINT NOT NULL CHECK (amount > 0),
    currency     CHAR(3) NOT NULL,
    description  TEXT NOT NULL DEFAULT '',
    split_type   TEXT NOT NULL CHECK (split_type IN ('equal', 'exact', 'percentage')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_expenses_group ON expenses (group_id);

CREATE TABLE expense_shares (
    expense_id     UUID NOT NULL REFERENCES expenses (id) ON DELETE CASCADE,
    user_id        UUID NOT NULL REFERENCES users (id),
    share_amount   BIGINT NOT NULL CHECK (share_amount >= 0),
    share_percent  NUMERIC(7, 4), -- nullable; used for percentage splits
    PRIMARY KEY (expense_id, user_id)
);

CREATE TABLE settlements (
    id          UUID PRIMARY KEY,
    group_id    UUID NOT NULL REFERENCES groups (id) ON DELETE CASCADE,
    from_user   UUID NOT NULL REFERENCES users (id),
    to_user     UUID NOT NULL REFERENCES users (id),
    amount      BIGINT NOT NULL CHECK (amount > 0),
    currency    CHAR(3) NOT NULL,
    note        TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (from_user <> to_user)
);

CREATE INDEX idx_settlements_group ON settlements (group_id);
