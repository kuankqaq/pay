package postgres

import (
	"database/sql"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/kuank/pay/internal/model"
)

// GetIdempotencyRecord retrieves a cached response for an idempotency key.
func GetIdempotencyRecord(db *sqlx.DB, key string) (*model.IdempotencyRecord, error) {
	var r model.IdempotencyRecord
	err := db.Get(&r,
		`SELECT * FROM idempotency_keys WHERE idempotency_key = $1 AND expires_at > now()`,
		key,
	)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// ClaimIdempotencyKey atomically inserts an idempotency key with a short processing TTL.
// Returns true if the key was successfully claimed (we should process).
// Returns false if the key already exists (another request won).
func ClaimIdempotencyKey(db *sqlx.DB, key, appID string) (bool, error) {
	var resultKey string
	err := db.Get(&resultKey, `
		INSERT INTO idempotency_keys (idempotency_key, app_id, response, created_at, expires_at)
		VALUES ($1, $2, '{"__processing__": true}', now(), now() + interval '30 seconds')
		ON CONFLICT (idempotency_key) DO NOTHING
		RETURNING idempotency_key
	`, key, appID)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

// StoreIdempotencyResponse updates the idempotency key with the actual response.
func StoreIdempotencyResponse(db *sqlx.DB, key, response string) error {
	_, err := db.Exec(`
		UPDATE idempotency_keys
		SET response = $1, expires_at = now() + interval '24 hours'
		WHERE idempotency_key = $2
	`, response, key)
	return err
}

// CleanupExpiredIdempotencyKeys removes expired keys.
func CleanupExpiredIdempotencyKeys(db *sqlx.DB) (int64, error) {
	result, err := db.Exec(
		`DELETE FROM idempotency_keys WHERE expires_at < now()`,
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// GenerateOrderExpireTime returns the expiry time for an order.
func GenerateOrderExpireTime(ttlMinutes int) time.Time {
	return time.Now().Add(time.Duration(ttlMinutes) * time.Minute)
}
