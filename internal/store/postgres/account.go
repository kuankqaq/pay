package postgres

import (
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/kuank/pay/internal/model"
)

func GetAccountByUserAndType(db sqlx.Queryer, userID, pointsType string) (*model.PointsAccount, error) {
	var a model.PointsAccount
	err := sqlx.Get(db, &a,
		`SELECT * FROM points_accounts WHERE user_id = $1 AND points_type = $2`,
		userID, pointsType,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func GetAccountByUserAndTypeForUpdate(db *sqlx.Tx, userID, pointsType string) (*model.PointsAccount, error) {
	var a model.PointsAccount
	err := db.Get(&a,
		`SELECT * FROM points_accounts WHERE user_id = $1 AND points_type = $2 FOR UPDATE`,
		userID, pointsType,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func GetAccountByIDForUpdate(db *sqlx.Tx, id int64) (*model.PointsAccount, error) {
	var a model.PointsAccount
	err := db.Get(&a,
		`SELECT * FROM points_accounts WHERE id = $1 FOR UPDATE`, id,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func CreateAccount(db *sqlx.Tx, userID, pointsType string) (*model.PointsAccount, error) {
	var a model.PointsAccount
	err := db.Get(&a, `
		INSERT INTO points_accounts (user_id, points_type, balance, frozen_balance, version)
		VALUES ($1, $2, 0, 0, 0)
		ON CONFLICT (user_id, points_type) DO NOTHING
		RETURNING *
	`, userID, pointsType)
	if err == sql.ErrNoRows {
		return &model.PointsAccount{UserID: userID, PointsType: pointsType}, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func EnsureAccount(db *sqlx.Tx, userID, pointsType string) (*model.PointsAccount, error) {
	a, err := CreateAccount(db, userID, pointsType)
	if err != nil {
		return nil, err
	}
	if a.ID == 0 {
		return GetAccountByUserAndTypeForUpdate(db, userID, pointsType)
	}
	return a, nil
}

func EnsureDefaultAccounts(db *sqlx.Tx, userID string) error {
	for _, pointsType := range []string{model.PointsTypePoints, model.PointsTypeCredits} {
		if _, err := EnsureAccount(db, userID, pointsType); err != nil {
			return err
		}
	}
	return nil
}

func UpdateAccountDeduct(db *sqlx.Tx, accountID, amount, version int64) (bool, error) {
	result, err := db.Exec(`
		UPDATE points_accounts
		SET balance = balance - $1, version = version + 1, updated_at = now()
		WHERE id = $2 AND balance >= $1 AND version = $3
	`, amount, accountID, version)
	if err != nil {
		return false, err
	}
	n, _ := result.RowsAffected()
	return n > 0, nil
}

func UpdateAccountCredit(db *sqlx.Tx, accountID, amount, version int64) (bool, error) {
	result, err := db.Exec(`
		UPDATE points_accounts
		SET balance = balance + $1, version = version + 1, updated_at = now()
		WHERE id = $2 AND version = $3
	`, amount, accountID, version)
	if err != nil {
		return false, err
	}
	n, _ := result.RowsAffected()
	return n > 0, nil
}

func UpdateAccountFreeze(db *sqlx.Tx, accountID, amount, version int64) (bool, error) {
	result, err := db.Exec(`
		UPDATE points_accounts
		SET balance = balance - $1, frozen_balance = frozen_balance + $1,
		    version = version + 1, updated_at = now()
		WHERE id = $2 AND balance >= $1 AND version = $3
	`, amount, accountID, version)
	if err != nil {
		return false, err
	}
	n, _ := result.RowsAffected()
	return n > 0, nil
}

func UpdateAccountUnfreeze(db *sqlx.Tx, accountID, amount, version int64) error {
	result, err := db.Exec(`
		UPDATE points_accounts
		SET balance = balance + $1, frozen_balance = frozen_balance - $1,
		    version = version + 1, updated_at = now()
		WHERE id = $2 AND frozen_balance >= $1 AND version = $3
	`, amount, accountID, version)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return fmt.Errorf("unfreeze failed: insufficient frozen balance or version mismatch")
	}
	return nil
}

func UpdateAccountCapture(db *sqlx.Tx, accountID, amount, version int64) error {
	result, err := db.Exec(`
		UPDATE points_accounts
		SET frozen_balance = frozen_balance - $1, version = version + 1, updated_at = now()
		WHERE id = $2 AND frozen_balance >= $1 AND version = $3
	`, amount, accountID, version)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return fmt.Errorf("capture failed: insufficient frozen balance or version mismatch")
	}
	return nil
}

func UpdateAccountStatus(db *sqlx.DB, accountID int64, status int) error {
	_, err := db.Exec(
		`UPDATE points_accounts SET status = $1, updated_at = now() WHERE id = $2`,
		status, accountID,
	)
	return err
}
