-- Disposable proof schema, not a production migration.
CREATE TABLE wallets (
    owner_id text NOT NULL,
    currency text NOT NULL,
    status text NOT NULL DEFAULT 'ACTIVE',
    available_minor bigint NOT NULL CHECK (available_minor >= 0),
    wallet_seq bigint NOT NULL,
    PRIMARY KEY (owner_id, currency)
);

CREATE TABLE market_gate (
    market_id text PRIMARY KEY,
    state text NOT NULL,
    opening_version bigint NOT NULL
);

-- ID also identifies the resulting bet or withdrawal hold. Only the owning
-- transaction sees a new claim before its terminal response is saved.
CREATE TABLE requests (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id text NOT NULL,
    operation text NOT NULL CHECK (operation IN ('stake', 'hold')),
    request_key text NOT NULL,
    terms jsonb NOT NULL,
    accepted boolean,
    UNIQUE (owner_id, operation, request_key)
);

CREATE TABLE bets (
    id bigint PRIMARY KEY REFERENCES requests(id),
    market_id text NOT NULL REFERENCES market_gate,
    intent_id text NOT NULL UNIQUE,
    reservation_id text NOT NULL UNIQUE,
    admitted_at timestamptz NOT NULL
);

-- One row encodes both sides of a transfer in the same currency.
-- The opening entry is the only transfer not caused by a spend request.
CREATE TABLE transfers (
    owner_id text NOT NULL,
    currency text NOT NULL,
    wallet_seq bigint NOT NULL,
    request_id bigint UNIQUE REFERENCES requests(id),
    debit text NOT NULL,
    credit text NOT NULL,
    amount_minor bigint NOT NULL CHECK (amount_minor > 0),
    posted_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (owner_id, currency, wallet_seq),
    FOREIGN KEY (owner_id, currency) REFERENCES wallets,
    CHECK ((request_id IS NULL AND debit = 'clearing' AND credit = 'available')
        OR (request_id IS NOT NULL AND debit = 'available' AND credit IN ('stakes', 'held')))
);

-- Only intent and identity are needed: no broker or serialized payload here.
CREATE TABLE outbox (
    request_id bigint REFERENCES requests(id),
    fact text,
    PRIMARY KEY (request_id, fact)
);

GRANT SELECT ON wallets, market_gate, requests TO poster;
GRANT UPDATE (available_minor, wallet_seq) ON wallets TO poster;
GRANT UPDATE (state) ON market_gate TO poster; -- required for FOR SHARE
GRANT INSERT ON requests, bets, transfers, outbox TO poster;
GRANT UPDATE (accepted) ON requests TO poster;
