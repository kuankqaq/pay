package postgres

import (
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/kuank/pay/internal/model"
	"github.com/lib/pq"
)

func GetMerchantApp(db *sqlx.DB, appID string) (*model.MerchantApp, error) {
	var app model.MerchantApp
	err := db.Get(&app, `SELECT * FROM merchant_apps WHERE app_id = $1`, appID)
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func ListMerchantApps(db *sqlx.DB) ([]model.MerchantApp, error) {
	var apps []model.MerchantApp
	err := db.Select(&apps, `SELECT * FROM merchant_apps ORDER BY created_at DESC`)
	return apps, err
}

func CreateMerchantApp(db *sqlx.DB, app *model.MerchantApp) error {
	_, err := db.Exec(`
		INSERT INTO merchant_apps (app_id, app_name, app_secret, notify_url, notify_secret, return_urls, ip_whitelist, rate_limit_qps)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, app.AppID, app.AppName, app.AppSecret, app.NotifyURL, app.NotifySecret, pq.Array([]string(app.ReturnURLs)), pq.Array([]string(app.IPWhitelist)), app.RateLimitQPS)
	return err
}

func UpdateMerchantApp(db *sqlx.DB, app *model.MerchantApp) error {
	result, err := db.Exec(`
		UPDATE merchant_apps SET app_name=$2, notify_url=$3, return_urls=$4, ip_whitelist=$5, rate_limit_qps=$6, updated_at=now()
		WHERE app_id=$1
	`, app.AppID, app.AppName, app.NotifyURL, pq.Array([]string(app.ReturnURLs)), pq.Array([]string(app.IPWhitelist)), app.RateLimitQPS)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func UpdateMerchantAppStatus(db *sqlx.DB, appID string, status int) error {
	_, err := db.Exec(`UPDATE merchant_apps SET status=$2, updated_at=now() WHERE app_id=$1`, appID, status)
	return err
}

func DeleteMerchantApp(db *sqlx.DB, appID string) error {
	result, err := db.Exec(`DELETE FROM merchant_apps WHERE app_id=$1`, appID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
