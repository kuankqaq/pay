-- Internal Points Payment System - Complete Schema
-- Migration: 000001_init

BEGIN;

-- 1. Merchant Applications
CREATE TABLE IF NOT EXISTS merchant_apps (
    app_id          VARCHAR(32)  PRIMARY KEY,
    app_name        VARCHAR(128) NOT NULL,
    app_secret      VARCHAR(64)  NOT NULL,
    status          SMALLINT     NOT NULL DEFAULT 1,
    notify_url      VARCHAR(512) NOT NULL,
    notify_secret   VARCHAR(128) NOT NULL,
    return_urls     TEXT[]       DEFAULT '{}',
    ip_whitelist    TEXT[]       DEFAULT '{}',
    rate_limit_qps  INT          NOT NULL DEFAULT 100,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- 2. Points Accounts
CREATE TABLE IF NOT EXISTS points_accounts (
    id              BIGSERIAL    PRIMARY KEY,
    user_id         VARCHAR(64)  NOT NULL,
    points_type     VARCHAR(32)  NOT NULL,
    balance         BIGINT       NOT NULL DEFAULT 0,
    frozen_balance  BIGINT       NOT NULL DEFAULT 0,
    version         BIGINT       NOT NULL DEFAULT 0,
    status          SMALLINT     NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),

    CONSTRAINT uq_account_user_type UNIQUE (user_id, points_type),
    CONSTRAINT ck_balance_nonnegative CHECK (balance >= 0),
    CONSTRAINT ck_frozen_nonnegative CHECK (frozen_balance >= 0)
);
CREATE INDEX IF NOT EXISTS idx_account_user_id ON points_accounts (user_id);
CREATE INDEX IF NOT EXISTS idx_account_type ON points_accounts (points_type);

-- 3. Points Payment Orders
CREATE TABLE IF NOT EXISTS points_orders (
    id                  BIGSERIAL    PRIMARY KEY,
    order_no            VARCHAR(32)  NOT NULL,
    merchant_order_no   VARCHAR(64)  NOT NULL,
    app_id              VARCHAR(32)  NOT NULL REFERENCES merchant_apps(app_id),
    user_id             VARCHAR(64)  NOT NULL,
    points_type         VARCHAR(32)  NOT NULL,
    amount              BIGINT       NOT NULL,
    subject             VARCHAR(256) NOT NULL,
    body                TEXT,
    return_url          VARCHAR(512),
    metadata            JSONB        DEFAULT '{}',
    mode                VARCHAR(16)  NOT NULL DEFAULT 'direct',
    status              VARCHAR(16)  NOT NULL DEFAULT 'pending',
    notify_url          VARCHAR(512),
    notify_status       VARCHAR(16)  NOT NULL DEFAULT 'pending',
    notify_count        INT          NOT NULL DEFAULT 0,
    notify_next_at      TIMESTAMPTZ,
    paid_at             TIMESTAMPTZ,
    cancelled_at        TIMESTAMPTZ,
    expired_at          TIMESTAMPTZ  NOT NULL,
    created_at          TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ  NOT NULL DEFAULT now(),

    CONSTRAINT uq_order_no UNIQUE (order_no),
    CONSTRAINT ck_mode CHECK (mode IN ('direct','auth_capture')),
    CONSTRAINT ck_status CHECK (status IN (
        'pending','paid','cancelled','expired','partial_refunded','refunded','authorized'
    )),
    CONSTRAINT ck_notify_status CHECK (notify_status IN ('pending','success','failed','skipped')),
    CONSTRAINT ck_amount_positive CHECK (amount > 0)
);
CREATE INDEX IF NOT EXISTS idx_orders_merchant ON points_orders (app_id, merchant_order_no);
CREATE INDEX IF NOT EXISTS idx_orders_user ON points_orders (user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_orders_status ON points_orders (status, created_at);
CREATE INDEX IF NOT EXISTS idx_orders_notify ON points_orders (notify_status, notify_next_at)
    WHERE notify_status = 'pending';
CREATE INDEX IF NOT EXISTS idx_orders_expired ON points_orders (expired_at)
    WHERE status = 'pending';

-- 4. Points Ledger (Append-Only)
CREATE TABLE IF NOT EXISTS points_ledger (
    id              BIGSERIAL    PRIMARY KEY,
    account_id      BIGINT       NOT NULL REFERENCES points_accounts(id),
    order_id        BIGINT       DEFAULT 0,
    refund_id       BIGINT       DEFAULT 0,
    amount          BIGINT       NOT NULL,
    type            VARCHAR(32)  NOT NULL,
    balance_before  BIGINT       NOT NULL,
    balance_after   BIGINT       NOT NULL,
    description     VARCHAR(256),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),

    CONSTRAINT ck_ledger_type CHECK (type IN (
        'debit','credit','freeze','unfreeze','capture','admin_adjust'
    ))
);
CREATE INDEX IF NOT EXISTS idx_ledger_account_time ON points_ledger (account_id, created_at);
CREATE INDEX IF NOT EXISTS idx_ledger_order_id ON points_ledger (order_id);
CREATE INDEX IF NOT EXISTS idx_ledger_refund_id ON points_ledger (refund_id);
CREATE INDEX IF NOT EXISTS idx_ledger_created_at ON points_ledger (created_at);

-- 5. Refund Orders
CREATE TABLE IF NOT EXISTS points_refunds (
    id              BIGSERIAL    PRIMARY KEY,
    refund_no       VARCHAR(32)  NOT NULL,
    order_id        BIGINT       NOT NULL REFERENCES points_orders(id),
    original_amount BIGINT       NOT NULL,
    refund_amount   BIGINT       NOT NULL,
    reason          VARCHAR(512),
    status          VARCHAR(16)  NOT NULL DEFAULT 'processing',
    approved_by     VARCHAR(64),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),

    CONSTRAINT uq_refund_no UNIQUE (refund_no),
    CONSTRAINT ck_refund_amount CHECK (refund_amount > 0),
    CONSTRAINT ck_refund_status CHECK (status IN ('processing','success','failed'))
);
CREATE INDEX IF NOT EXISTS idx_refunds_order ON points_refunds (order_id);

-- 6. Idempotency Keys
CREATE TABLE IF NOT EXISTS idempotency_keys (
    idempotency_key VARCHAR(64)  PRIMARY KEY,
    app_id          VARCHAR(32)  NOT NULL,
    response        JSONB        NOT NULL,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    expires_at      TIMESTAMPTZ  NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_idempotency_expires ON idempotency_keys (expires_at);

-- 7. Notification Records
CREATE TABLE IF NOT EXISTS notify_records (
    id              BIGSERIAL    PRIMARY KEY,
    order_id        BIGINT       NOT NULL REFERENCES points_orders(id),
    notify_type     VARCHAR(32)  NOT NULL,
    notify_url      VARCHAR(512) NOT NULL,
    request_body    TEXT         NOT NULL,
    response_body   TEXT,
    response_code   INT,
    success         BOOLEAN      NOT NULL DEFAULT false,
    duration_ms     INT,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notify_records_order ON notify_records (order_id);

-- 8. Audit Logs
CREATE TABLE IF NOT EXISTS audit_logs (
    id              BIGSERIAL    PRIMARY KEY,
    admin_id        INT          NOT NULL,
    action          VARCHAR(64)  NOT NULL,
    target_type     VARCHAR(32)  NOT NULL,
    target_id       BIGINT       DEFAULT 0,
    old_value       JSONB,
    new_value       JSONB,
    ip_address      VARCHAR(45),
    user_agent      VARCHAR(512),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_target ON audit_logs (target_type, target_id);
CREATE INDEX IF NOT EXISTS idx_audit_admin_time ON audit_logs (admin_id, created_at);
CREATE INDEX IF NOT EXISTS idx_audit_created_at ON audit_logs (created_at);

-- 9. Admin Users
CREATE TABLE IF NOT EXISTS admin_users (
    id              SERIAL       PRIMARY KEY,
    username        VARCHAR(64)  NOT NULL UNIQUE,
    password_hash   VARCHAR(256) NOT NULL,
    role            VARCHAR(16)  NOT NULL DEFAULT 'viewer',
    status          SMALLINT     NOT NULL DEFAULT 1,
    totp_secret     VARCHAR(64),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),

    CONSTRAINT ck_admin_role CHECK (role IN ('super_admin','operator','viewer'))
);

-- 10. Risk Control
CREATE TABLE IF NOT EXISTS risk_rules (
    id          SERIAL       PRIMARY KEY,
    rule_name   VARCHAR(64)  NOT NULL,
    rule_type   VARCHAR(32)  NOT NULL,
    config      JSONB        NOT NULL,
    enabled     BOOLEAN      NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),

    CONSTRAINT ck_risk_type CHECK (rule_type IN ('rate_limit','amount_limit','ip_check','user_check'))
);

CREATE TABLE IF NOT EXISTS risk_logs (
    id          BIGSERIAL    PRIMARY KEY,
    user_id     VARCHAR(64),
    order_id    BIGINT,
    rule_id     INT          NOT NULL REFERENCES risk_rules(id),
    rule_name   VARCHAR(64)  NOT NULL,
    passed      BOOLEAN      NOT NULL,
    detail      JSONB,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_risk_logs_user ON risk_logs (user_id, created_at);

-- 11. Reconciliation
CREATE TABLE IF NOT EXISTS reconciliation_tasks (
    id               BIGSERIAL    PRIMARY KEY,
    task_date        DATE         NOT NULL,
    status           VARCHAR(16)  NOT NULL DEFAULT 'running',
    accounts_checked INT          NOT NULL DEFAULT 0,
    mismatches       INT          NOT NULL DEFAULT 0,
    detail           JSONB,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    finished_at      TIMESTAMPTZ,

    CONSTRAINT ck_recon_status CHECK (status IN ('running','success','mismatch'))
);

-- 12. Outbox Events
CREATE TABLE IF NOT EXISTS outbox_events (
    id           BIGSERIAL    PRIMARY KEY,
    event_type   VARCHAR(64)  NOT NULL,
    payload      JSONB        NOT NULL,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    published    BOOLEAN      NOT NULL DEFAULT false,
    published_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_outbox_pending ON outbox_events (published, created_at)
    WHERE published = false;

-- 13. Sequences for order/refund numbers
CREATE SEQUENCE IF NOT EXISTS order_no_seq START 1;
CREATE SEQUENCE IF NOT EXISTS refund_no_seq START 1;

COMMIT;
