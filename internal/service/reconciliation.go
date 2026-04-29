package service

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/kuank/pay/internal/model"
)

type Reconciler struct {
	DB *sqlx.DB
}

func NewReconciler(db *sqlx.DB) *Reconciler {
	return &Reconciler{DB: db}
}

type MismatchDetail struct {
	AccountID     int64  `json:"account_id"`
	UserID        string `json:"user_id"`
	PointsType    string `json:"points_type"`
	CachedBalance int64  `json:"cached_balance"`
	LedgerBalance int64  `json:"ledger_balance"`
	Diff          int64  `json:"diff"`
}

type OrphanOrder struct {
	ID      int64  `json:"id"`
	OrderNo string `json:"order_no"`
	Amount  int64  `json:"amount"`
	Issue   string `json:"issue"`
}

type ReconciliationResult struct {
	AccountMismatches []MismatchDetail `json:"account_mismatches"`
	OrphanPaidOrders  []OrphanOrder    `json:"orphan_paid_orders"`
	OrphanRefunds     []OrphanOrder    `json:"orphan_refunds"`
	FrozenMismatches  []MismatchDetail `json:"frozen_mismatches"`
	TotalMismatches   int              `json:"total_mismatches"`
}

// RunDailyReconciliation runs the full reconciliation for a given date.
func (r *Reconciler) RunDailyReconciliation(targetDate time.Time) error {
	taskDate := targetDate.Format("2006-01-02")

	var task model.ReconciliationTask
	task.TaskDate = taskDate
	task.Status = "running"
	err := r.DB.Get(&task, `
		INSERT INTO reconciliation_tasks (task_date, status, accounts_checked, mismatches)
		VALUES ($1, 'running', 0, 0)
		RETURNING *
	`, taskDate)
	if err != nil {
		return fmt.Errorf("failed to create reconciliation task: %w", err)
	}

	result := &ReconciliationResult{}

	// Check 1: Per-account balance vs ledger
	if err := r.checkAccountBalances(result); err != nil {
		log.Printf("[Recon] account balance check error: %v", err)
	}

	// Check 2: Paid orders without debit entries
	if err := r.checkOrphanPaidOrders(result); err != nil {
		log.Printf("[Recon] orphan paid orders check error: %v", err)
	}

	// Check 3: Refund orders without credit entries
	if err := r.checkOrphanRefunds(result); err != nil {
		log.Printf("[Recon] orphan refunds check error: %v", err)
	}

	// Check 4: Frozen balance vs authorized orders
	if err := r.checkFrozenBalances(result); err != nil {
		log.Printf("[Recon] frozen balance check error: %v", err)
	}

	result.TotalMismatches = len(result.AccountMismatches) + len(result.OrphanPaidOrders) +
		len(result.OrphanRefunds) + len(result.FrozenMismatches)

	detailJSON, _ := json.Marshal(result)
	status := "success"
	if result.TotalMismatches > 0 {
		status = "mismatch"
	}

	_, err = r.DB.Exec(`
		UPDATE reconciliation_tasks
		SET status = $1, accounts_checked = $2, mismatches = $3, detail = $4, finished_at = now()
		WHERE id = $5
	`, status, 0, result.TotalMismatches, string(detailJSON), task.ID)

	if result.TotalMismatches > 0 {
		log.Printf("[Recon] ALERT: %d mismatches found for date %s", result.TotalMismatches, taskDate)
		for _, m := range result.AccountMismatches {
			log.Printf("[Recon] Balance mismatch: account=%d user=%s type=%s cached=%d ledger=%d diff=%d",
				m.AccountID, m.UserID, m.PointsType, m.CachedBalance, m.LedgerBalance, m.Diff)
		}
	} else {
		log.Printf("[Recon] All checks passed for date %s", taskDate)
	}

	return err
}

func (r *Reconciler) checkAccountBalances(result *ReconciliationResult) error {
	rows, err := r.DB.Query(`
		SELECT a.id, a.user_id, a.points_type, a.balance AS cached_balance,
		       COALESCE(SUM(l.amount), 0) AS ledger_balance,
		       a.balance - COALESCE(SUM(l.amount), 0) AS diff
		FROM points_accounts a
		LEFT JOIN points_ledger l ON l.account_id = a.id
		GROUP BY a.id, a.user_id, a.points_type, a.balance
		HAVING a.balance != COALESCE(SUM(l.amount), 0)
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var m MismatchDetail
		if err := rows.Scan(&m.AccountID, &m.UserID, &m.PointsType, &m.CachedBalance, &m.LedgerBalance, &m.Diff); err != nil {
			return err
		}
		result.AccountMismatches = append(result.AccountMismatches, m)
	}
	return rows.Err()
}

func (r *Reconciler) checkOrphanPaidOrders(result *ReconciliationResult) error {
	rows, err := r.DB.Query(`
		SELECT o.id, o.order_no, o.amount
		FROM points_orders o
		WHERE o.status = 'paid'
		  AND NOT EXISTS (
		      SELECT 1 FROM points_ledger l WHERE l.order_id = o.id AND l.type = 'debit'
		  )
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var o OrphanOrder
		if err := rows.Scan(&o.ID, &o.OrderNo, &o.Amount); err != nil {
			return err
		}
		o.Issue = "paid order without debit ledger entry"
		result.OrphanPaidOrders = append(result.OrphanPaidOrders, o)
	}
	return rows.Err()
}

func (r *Reconciler) checkOrphanRefunds(result *ReconciliationResult) error {
	rows, err := r.DB.Query(`
		SELECT r.id, r.refund_no, r.refund_amount
		FROM points_refunds r
		WHERE r.status = 'success'
		  AND NOT EXISTS (
		      SELECT 1 FROM points_ledger l WHERE l.refund_id = r.id AND l.type = 'credit'
		  )
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var o OrphanOrder
		if err := rows.Scan(&o.ID, &o.OrderNo, &o.Amount); err != nil {
			return err
		}
		o.Issue = "successful refund without credit ledger entry"
		result.OrphanRefunds = append(result.OrphanRefunds, o)
	}
	return rows.Err()
}

func (r *Reconciler) checkFrozenBalances(result *ReconciliationResult) error {
	rows, err := r.DB.Query(`
		SELECT a.id, a.user_id, a.points_type, a.frozen_balance AS cached_balance,
		       COALESCE(SUM(o.amount), 0) AS ledger_balance,
		       a.frozen_balance - COALESCE(SUM(o.amount), 0) AS diff
		FROM points_accounts a
		LEFT JOIN points_orders o ON o.user_id = a.user_id
		    AND o.points_type = a.points_type
		    AND o.status = 'authorized'
		WHERE a.frozen_balance > 0
		GROUP BY a.id, a.user_id, a.points_type, a.frozen_balance
		HAVING a.frozen_balance != COALESCE(SUM(o.amount), 0)
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var m MismatchDetail
		if err := rows.Scan(&m.AccountID, &m.UserID, &m.PointsType, &m.CachedBalance, &m.LedgerBalance, &m.Diff); err != nil {
			return err
		}
		result.FrozenMismatches = append(result.FrozenMismatches, m)
	}
	return rows.Err()
}

// GetReconciliationResults retrieves past reconciliation results.
func (r *Reconciler) GetReconciliationResults(limit int) ([]model.ReconciliationTask, error) {
	var tasks []model.ReconciliationTask
	err := r.DB.Select(&tasks, `
		SELECT * FROM reconciliation_tasks ORDER BY created_at DESC LIMIT $1
	`, limit)
	return tasks, err
}
