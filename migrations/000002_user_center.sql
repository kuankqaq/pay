BEGIN;

ALTER TABLE points_ledger DROP CONSTRAINT IF EXISTS ck_ledger_type;
ALTER TABLE points_ledger
    ADD CONSTRAINT ck_ledger_type CHECK (type IN (
        'debit','credit','freeze','unfreeze','capture','admin_adjust','transfer_out','transfer_in'
    ));

CREATE TABLE IF NOT EXISTS user_accounts (
    id              BIGSERIAL    PRIMARY KEY,
    username        VARCHAR(64)  NOT NULL UNIQUE,
    password_hash   VARCHAR(256) NOT NULL,
    status          SMALLINT     NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS user_transfers (
    id                  BIGSERIAL    PRIMARY KEY,
    transfer_no         VARCHAR(32)  NOT NULL UNIQUE,
    from_user_id        VARCHAR(64)  NOT NULL,
    to_user_id          VARCHAR(64)  NOT NULL,
    points_type         VARCHAR(32)  NOT NULL,
    amount              BIGINT       NOT NULL,
    note                VARCHAR(256),
    created_at          TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT ck_transfer_amount_positive CHECK (amount > 0),
    CONSTRAINT ck_transfer_users_different CHECK (from_user_id <> to_user_id)
);

CREATE INDEX IF NOT EXISTS idx_user_transfers_from_created ON user_transfers (from_user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_user_transfers_to_created ON user_transfers (to_user_id, created_at DESC);

COMMIT;
