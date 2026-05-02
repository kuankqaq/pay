BEGIN;

ALTER TABLE user_accounts
    ADD COLUMN IF NOT EXISTS email VARCHAR(320);

ALTER TABLE user_accounts
    ALTER COLUMN password_hash DROP NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_user_accounts_email
    ON user_accounts (email)
    WHERE email IS NOT NULL;

COMMIT;
