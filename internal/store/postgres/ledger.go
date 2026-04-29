package postgres

import (
	"github.com/jmoiron/sqlx"
	"github.com/kuank/pay/internal/model"
)

func InsertLedgerEntry(db *sqlx.Tx, accountID, orderID, refundID, amount int64,
	ledgerType string, balanceBefore, balanceAfter int64, description *string) error {
	_, err := db.Exec(`
		INSERT INTO points_ledger (account_id, order_id, refund_id, amount, type, balance_before, balance_after, description)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, accountID, orderID, refundID, amount, ledgerType, balanceBefore, balanceAfter, description)
	return err
}

func GetLedgerByAccount(db *sqlx.DB, accountID int64, page, size int) ([]model.LedgerEntryResponse, int, error) {
	var total int
	err := db.Get(&total,
		`SELECT COUNT(*) FROM points_ledger WHERE account_id = $1`, accountID,
	)
	if err != nil {
		return nil, 0, err
	}

	var entries []model.LedgerEntryResponse
	err = db.Select(&entries, `
		SELECT id, order_id, refund_id, amount, type, balance_before, balance_after, description, created_at
		FROM points_ledger
		WHERE account_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, accountID, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}

	return entries, total, nil
}

func GetLedgerByOrderID(db *sqlx.DB, orderID int64) ([]model.PointsLedgerEntry, error) {
	var entries []model.PointsLedgerEntry
	err := db.Select(&entries,
		`SELECT * FROM points_ledger WHERE order_id = $1 ORDER BY created_at`,
		orderID,
	)
	return entries, err
}

func SumLedgerByAccount(db *sqlx.DB, accountID int64) (int64, error) {
	var sum int64
	err := db.Get(&sum,
		`SELECT COALESCE(SUM(amount), 0) FROM points_ledger WHERE account_id = $1`,
		accountID,
	)
	return sum, err
}
