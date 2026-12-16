-- Wallet for one partition: the minimum of specs/esquema-de-datos.md needed to test
-- the balance under concurrency and idempotency.

CREATE TABLE accounts (
    id       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id  UUID,
    type     TEXT   NOT NULL CHECK (type IN ('USER', 'BETS_IN_PLAY', 'HOUSE_RESULT',
                                             'DEPOSITS_IN_TRANSIT', 'WITHDRAWALS_IN_PROGRESS')),
    currency TEXT   NOT NULL DEFAULT 'MXN',
    balance  BIGINT,           -- null for house accounts: their balance is computed by summing entries
    version  BIGINT,           -- null for house accounts
    CHECK ((type = 'USER') = (user_id IS NOT NULL AND balance IS NOT NULL AND version IS NOT NULL))
);
CREATE UNIQUE INDEX accounts_user_currency ON accounts (user_id, currency) WHERE type = 'USER';
CREATE UNIQUE INDEX accounts_house_type_currency ON accounts (type, currency) WHERE type <> 'USER';

INSERT INTO accounts (type) VALUES
    ('BETS_IN_PLAY'), ('HOUSE_RESULT'), ('DEPOSITS_IN_TRANSIT'), ('WITHDRAWALS_IN_PROGRESS');

CREATE TABLE entries (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID        NOT NULL,
    account_id     UUID        NOT NULL REFERENCES accounts (id),
    amount         BIGINT      NOT NULL CHECK (amount <> 0),
    type           TEXT        NOT NULL,
    reference      TEXT        NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX entries_account ON entries (account_id);
CREATE INDEX entries_transaction ON entries (transaction_id);

CREATE TABLE idempotency_keys (
    key        TEXT PRIMARY KEY,
    response   JSONB       NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE outbox (
    id           BIGSERIAL PRIMARY KEY,
    kafka_key    TEXT        NOT NULL,
    type         TEXT        NOT NULL,
    payload      JSONB       NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ
);

-- The application uses this role: entries are insert-only (rule 2 of the rules).
DO $$ BEGIN
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'wallet_app') THEN
        CREATE ROLE wallet_app;
    END IF;
END $$;
GRANT USAGE ON SCHEMA public TO wallet_app;
GRANT SELECT, INSERT, UPDATE ON accounts TO wallet_app;
GRANT SELECT, INSERT ON entries, idempotency_keys, outbox TO wallet_app;
GRANT USAGE ON SEQUENCE outbox_id_seq TO wallet_app;
