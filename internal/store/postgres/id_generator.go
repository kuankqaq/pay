package postgres

import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
)

// GenerateOrderNo generates a unique order number: PP + YYYYMMDD + 8-digit sequence.
func GenerateOrderNo(db *sqlx.DB) (string, error) {
	var seq int64
	err := db.Get(&seq, "SELECT nextval('order_no_seq')")
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("PP%s%08d", time.Now().Format("20060102"), seq), nil
}

// GenerateRefundNo generates a unique refund number: RF + YYYYMMDD + 8-digit sequence.
func GenerateRefundNo(db *sqlx.DB) (string, error) {
	var seq int64
	err := db.Get(&seq, "SELECT nextval('refund_no_seq')")
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("RF%s%08d", time.Now().Format("20060102"), seq), nil
}

// GenerateNotifyID generates a unique notification ID.
func GenerateNotifyID() string {
	return fmt.Sprintf("notif_%s%06d", time.Now().Format("20060102150405"), time.Now().Nanosecond()%1000000)
}
