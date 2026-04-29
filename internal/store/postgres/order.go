package postgres

import (
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/kuank/pay/internal/model"
)

func InsertOrder(db *sqlx.DB, o *model.PointsOrder) error {
	return db.Get(o, `
		INSERT INTO points_orders (
			order_no, merchant_order_no, app_id, user_id, points_type,
			amount, subject, body, return_url, metadata, mode, status,
			notify_url, expired_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10, $11, 'pending',
			$12, $13
		) RETURNING id, status, created_at, updated_at
	`,
		o.OrderNo, o.MerchantOrderNo, o.AppID, o.UserID, o.PointsType,
		o.Amount, o.Subject, o.Body, o.ReturnURL, o.Metadata, o.Mode,
		o.NotifyURL, o.ExpiredAt,
	)
}

func GetOrderByNo(db *sqlx.DB, orderNo string) (*model.PointsOrder, error) {
	var o model.PointsOrder
	err := db.Get(&o, `SELECT * FROM points_orders WHERE order_no = $1`, orderNo)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func GetOrderByMerchantOrderNo(db *sqlx.DB, appID, merchantOrderNo string) (*model.PointsOrder, error) {
	var o model.PointsOrder
	err := db.Get(&o,
		`SELECT * FROM points_orders WHERE app_id = $1 AND merchant_order_no = $2`,
		appID, merchantOrderNo,
	)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func GetOrderByIDForUpdate(db *sqlx.Tx, orderID int64) (*model.PointsOrder, error) {
	var o model.PointsOrder
	err := db.Get(&o,
		`SELECT * FROM points_orders WHERE id = $1 FOR UPDATE`, orderID,
	)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func GetOrderByID(db *sqlx.DB, orderID int64) (*model.PointsOrder, error) {
	var o model.PointsOrder
	err := db.Get(&o,
		`SELECT * FROM points_orders WHERE id = $1`, orderID,
	)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func GetOrderByIDTx(db *sqlx.Tx, orderID int64) (*model.PointsOrder, error) {
	var o model.PointsOrder
	err := db.Get(&o,
		`SELECT * FROM points_orders WHERE id = $1`, orderID,
	)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func UpdateOrderStatus(db *sqlx.Tx, orderID int64, status string, extra map[string]interface{}) error {
	query := `UPDATE points_orders SET status = $1, updated_at = now()`
	args := []interface{}{status}

	if status == model.StatusPaid {
		query += `, paid_at = now()`
	}
	if status == model.StatusCancelled {
		query += `, cancelled_at = now()`
	}
	for k, v := range extra {
		query += ", " + k + " = ?"
		args = append(args, v)
	}

	query += ` WHERE id = $2`
	args = append(args, orderID)

	_, err := db.Exec(query, args...)
	return err
}

func UpdateOrderStatusTransition(db *sqlx.Tx, orderID int64, fromStatus, toStatus string) (bool, error) {
	result, err := db.Exec(
		`UPDATE points_orders SET status = $1, updated_at = now(), paid_at = CASE WHEN $1 = 'paid' THEN now() ELSE paid_at END, cancelled_at = CASE WHEN $1 = 'cancelled' THEN now() ELSE cancelled_at END WHERE id = $2 AND status = $3`,
		toStatus, orderID, fromStatus,
	)
	if err != nil {
		return false, err
	}
	n, _ := result.RowsAffected()
	return n > 0, nil
}

func ExpireOrders(db *sqlx.DB) ([]model.PointsOrder, error) {
	var orders []model.PointsOrder
	err := db.Select(&orders,
		`UPDATE points_orders SET status = 'expired', updated_at = now()
		 WHERE status = 'pending' AND expired_at <= $1
		 RETURNING *`,
		time.Now(),
	)
	return orders, err
}

func ListOrdersByStatus(db *sqlx.DB, status string, limit, offset int) ([]model.PointsOrder, error) {
	var orders []model.PointsOrder
	err := db.Select(&orders,
		`SELECT * FROM points_orders WHERE status = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		status, limit, offset,
	)
	return orders, err
}

func ListOrders(db *sqlx.DB, appID, userID, status string, limit, offset int) ([]model.PointsOrder, int, error) {
	var orders []model.PointsOrder
	var total int

	where := "WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if appID != "" {
		where += " AND app_id = $" + itoa(argIdx)
		args = append(args, appID)
		argIdx++
	}
	if userID != "" {
		where += " AND user_id = $" + itoa(argIdx)
		args = append(args, userID)
		argIdx++
	}
	if status != "" {
		where += " AND status = $" + itoa(argIdx)
		args = append(args, status)
		argIdx++
	}

	countQuery := "SELECT COUNT(*) FROM points_orders " + where
	if err := db.Get(&total, countQuery, args...); err != nil {
		return nil, 0, err
	}

	query := "SELECT * FROM points_orders " + where + " ORDER BY created_at DESC LIMIT $" + itoa(argIdx) + " OFFSET $" + itoa(argIdx+1)
	args = append(args, limit, offset)
	if err := db.Select(&orders, query, args...); err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

func itoa(n int) string {
	if n <= 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
