package service

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"

	"github.com/kuank/pay/internal/model"
	"github.com/kuank/pay/internal/store/postgres"
)

type RefundService struct {
	DB          *sqlx.DB
	Redis       *redis.Client
	PaymentSvc  *PaymentService
}

func NewRefundService(db *sqlx.DB, redisClient *redis.Client, paymentSvc *PaymentService) *RefundService {
	return &RefundService{
		DB:         db,
		Redis:      redisClient,
		PaymentSvc: paymentSvc,
	}
}

func (s *RefundService) CreateRefund(appID string, req *model.CreateRefundRequest) (*model.RefundResponse, error) {
	// 1. Idempotency check
	if cached, err := postgres.GetIdempotencyRecord(s.DB, req.IdempotencyKey); err == nil {
		var resp model.APIResponse
		if json.Unmarshal([]byte(cached.Response), &resp) == nil {
			if data, ok := resp.Data.(*model.RefundResponse); ok {
				return data, nil
			}
		}
	}

	claimed, err := postgres.ClaimIdempotencyKey(s.DB, req.IdempotencyKey, appID)
	if err != nil {
		return nil, err
	}
	if !claimed {
		if cached, err := postgres.GetIdempotencyRecord(s.DB, req.IdempotencyKey); err == nil {
			var resp model.APIResponse
			json.Unmarshal([]byte(cached.Response), &resp)
		}
		return nil, fmt.Errorf("duplicate_refund_request")
	}

	// 2. Look up order
	order, err := postgres.GetOrderByNo(s.DB, req.OrderNo)
	if err != nil {
		return nil, fmt.Errorf("order_not_found")
	}
	if order.AppID != appID {
		return nil, fmt.Errorf("unauthorized")
	}

	// 3. Execute refund in transaction
	tx, err := s.DB.Beginx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Lock order
	order, err = postgres.GetOrderByIDForUpdate(tx, order.ID)
	if err != nil {
		return nil, err
	}

	if order.Status != model.StatusPaid && order.Status != model.StatusPartialRefunded {
		return nil, fmt.Errorf("order_not_refundable: status=%s", order.Status)
	}

	// Calculate total already refunded
	totalRefunded, err := postgres.SumSuccessfulRefunds(tx, order.ID)
	if err != nil {
		return nil, err
	}

	if totalRefunded+req.RefundAmount > order.Amount {
		return nil, fmt.Errorf("refund_exceeds_amount: refunded=%d + new=%d > total=%d",
			totalRefunded, req.RefundAmount, order.Amount)
	}

	// Lock and credit account
	account, err := postgres.GetAccountByUserAndTypeForUpdate(tx, order.UserID, order.PointsType)
	if err != nil {
		return nil, fmt.Errorf("account_not_found")
	}

	oldBalance := account.Balance
	ok, err := postgres.UpdateAccountCredit(tx, account.ID, req.RefundAmount, account.Version)
	if err != nil || !ok {
		return nil, fmt.Errorf("credit_failed")
	}

	newBalance := oldBalance + req.RefundAmount

	// Generate refund number
	refundNo, err := postgres.GenerateRefundNo(s.DB)
	if err != nil {
		return nil, err
	}

	// Insert refund record
	reason := &req.Reason
	if req.Reason == "" {
		reason = nil
	}
	refund := &model.PointsRefund{
		RefundNo:       refundNo,
		OrderID:        order.ID,
		OriginalAmount: order.Amount,
		RefundAmount:   req.RefundAmount,
		Reason:         reason,
	}
	if err := postgres.InsertRefund(tx, refund); err != nil {
		return nil, err
	}

	// Insert ledger entry (credit)
	desc := fmt.Sprintf("Refund %s for order %s", refundNo, order.OrderNo)
	if err := postgres.InsertLedgerEntry(tx, account.ID, order.ID, refund.ID,
		+req.RefundAmount, model.LedgerTypeCredit, oldBalance, newBalance, &desc); err != nil {
		return nil, err
	}

	// Update order status
	newTotalRefunded := totalRefunded + req.RefundAmount
	newStatus := model.StatusPartialRefunded
	if newTotalRefunded >= order.Amount {
		newStatus = model.StatusRefunded
	}

	paired, err := postgres.UpdateOrderStatusTransition(tx, order.ID, order.Status, newStatus)
	if err != nil || !paired {
		return nil, fmt.Errorf("order_status_update_failed")
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	order.Status = newStatus

	// Enqueue notification
	s.PaymentSvc.enqueueNotify(order, order.PaidAt)

	resp := &model.RefundResponse{
		RefundNo:       refundNo,
		OrderNo:        order.OrderNo,
		OriginalAmount: order.Amount,
		RefundAmount:   req.RefundAmount,
		Reason:         reason,
		Status:         "success",
		CreatedAt:      time.Now(),
	}

	apiResp := model.APIResponse{Code: 0, Message: "success", Data: resp}
	respBytes, _ := json.Marshal(apiResp)
	postgres.StoreIdempotencyResponse(s.DB, req.IdempotencyKey, string(respBytes))

	log.Printf("[Refund] Order %s refunded %d points (refund_no=%s, total=%d/%d)",
		order.OrderNo, req.RefundAmount, refundNo, newTotalRefunded, order.Amount)

	return resp, nil
}

func (s *RefundService) GetRefund(refundNo string) (*model.RefundResponse, error) {
	refund, err := postgres.GetRefundByNo(s.DB, refundNo)
	if err != nil {
		return nil, fmt.Errorf("refund_not_found")
	}

	// Get associated order to return the order_no
	var orderNo string
	err = s.DB.Get(&orderNo, `SELECT order_no FROM points_orders WHERE id = $1`, refund.OrderID)
	if err != nil {
		orderNo = "" // non-critical, refund exists even if order lookup fails
	}

	return &model.RefundResponse{
		RefundNo:       refund.RefundNo,
		OrderNo:        orderNo,
		OriginalAmount: refund.OriginalAmount,
		RefundAmount:   refund.RefundAmount,
		Reason:         refund.Reason,
		Status:         refund.Status,
		CreatedAt:      refund.CreatedAt,
	}, nil
}
