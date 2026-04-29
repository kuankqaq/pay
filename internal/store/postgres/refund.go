package postgres

import (
	"github.com/jmoiron/sqlx"
	"github.com/kuank/pay/internal/model"
)

func InsertRefund(db *sqlx.Tx, r *model.PointsRefund) error {
	return db.Get(r, `
		INSERT INTO points_refunds (refund_no, order_id, original_amount, refund_amount, reason, status)
		VALUES ($1, $2, $3, $4, $5, 'success')
		RETURNING id, status, created_at, updated_at
	`, r.RefundNo, r.OrderID, r.OriginalAmount, r.RefundAmount, r.Reason)
}

func GetRefundByNo(db *sqlx.DB, refundNo string) (*model.PointsRefund, error) {
	var r model.PointsRefund
	err := db.Get(&r, `SELECT * FROM points_refunds WHERE refund_no = $1`, refundNo)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func GetRefundsByOrderID(db *sqlx.DB, orderID int64) ([]model.PointsRefund, error) {
	var refunds []model.PointsRefund
	err := db.Select(&refunds,
		`SELECT * FROM points_refunds WHERE order_id = $1 ORDER BY created_at`, orderID,
	)
	return refunds, err
}

func SumSuccessfulRefunds(db *sqlx.Tx, orderID int64) (int64, error) {
	var sum int64
	err := db.Get(&sum,
		`SELECT COALESCE(SUM(refund_amount), 0) FROM points_refunds WHERE order_id = $1 AND status = 'success'`,
		orderID,
	)
	return sum, err
}
