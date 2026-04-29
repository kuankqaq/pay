package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"

	"github.com/kuank/pay/internal/model"
	"github.com/kuank/pay/internal/security"
	"github.com/kuank/pay/internal/store/postgres"
)

type PaymentService struct {
	DB             *sqlx.DB
	Redis          *redis.Client
	CheckoutSecret string
}

func NewPaymentService(db *sqlx.DB, redisClient *redis.Client, checkoutSecret string) *PaymentService {
	return &PaymentService{
		DB:             db,
		Redis:          redisClient,
		CheckoutSecret: checkoutSecret,
	}
}

// GetCheckoutPageData returns order info for the checkout page.
func (s *PaymentService) GetCheckoutPageData(tokenStr string) (*model.CheckoutPageResponse, error) {
	// 1. Parse and validate JWT
	claims, err := security.ParseCheckoutToken(s.CheckoutSecret, tokenStr)
	if err != nil {
		return nil, fmt.Errorf("token_invalid: %w", err)
	}

	// 2. Check nonce not replayed
	ctx := context.Background()
	nonceKey := fmt.Sprintf("token_nonce:%s", claims.Nonce)
	ok, err := s.Redis.Get(ctx, nonceKey).Result()
	if err == nil && ok == "1" {
		return nil, fmt.Errorf("token_already_used")
	}

	// 3. Get order
	order, err := postgres.GetOrderByID(s.DB, claims.OrderID)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("order_not_found")
	}
	if err != nil {
		return nil, err
	}

	// 4. Check order state
	if order.Status != model.StatusPending && order.Status != model.StatusAuthorized {
		return nil, fmt.Errorf("order_not_payable: status=%s", order.Status)
	}

	// 5. Verify user matches
	if order.UserID != claims.UserID {
		return nil, fmt.Errorf("user_mismatch")
	}

	// 6. Get account balance
	account, err := postgres.GetAccountByUserAndType(s.DB, order.UserID, order.PointsType)
	if err == sql.ErrNoRows {
		account = &model.PointsAccount{Balance: 0}
	} else if err != nil {
		return nil, err
	}

	// 7. Generate CSRF token
	csrfToken := security.GenerateRandomHex(16)
	err = s.Redis.Set(ctx, fmt.Sprintf("csrf:%s", csrfToken), order.UserID, 15*time.Minute).Err()
	if err != nil {
		return nil, fmt.Errorf("failed to set csrf token: %w", err)
	}

	body := ""
	if order.Body != nil {
		body = *order.Body
	}

	return &model.CheckoutPageResponse{
		OrderNo:       order.OrderNo,
		Subject:       order.Subject,
		Body:          body,
		Amount:        order.Amount,
		PointsType:    order.PointsType,
		PointsBalance: account.Balance,
		CSRFToken:     csrfToken,
		ExpiredAt:     order.ExpiredAt.Format(time.RFC3339),
		ReturnURL: func() string {
			if order.ReturnURL == nil {
				return ""
			}
			return *order.ReturnURL
		}(),
	}, nil
}

// ConfirmDirectPayment processes a direct deduction payment.
func (s *PaymentService) ConfirmDirectPayment(tokenStr, csrfToken string) (*model.PaymentConfirmResponse, error) {
	// 1. Parse JWT
	claims, err := security.ParseCheckoutToken(s.CheckoutSecret, tokenStr)
	if err != nil {
		return nil, fmt.Errorf("token_invalid: %w", err)
	}

	ctx := context.Background()

	// 2. Check nonce
	nonceKey := fmt.Sprintf("token_nonce:%s", claims.Nonce)
	ok, err := s.Redis.SetNX(ctx, nonceKey, "1", 15*time.Minute).Result()
	if err != nil || !ok {
		return nil, fmt.Errorf("token_already_used")
	}

	// 3. Validate CSRF token
	csrfKey := fmt.Sprintf("csrf:%s", csrfToken)
	csrfUserID, err := s.Redis.GetDel(ctx, csrfKey).Result()
	if err != nil {
		return nil, fmt.Errorf("csrf_invalid")
	}
	if csrfUserID != claims.UserID {
		return nil, fmt.Errorf("csrf_mismatch")
	}

	// 4. Core payment transaction
	resp, err := s.executeDirectPayment(claims)
	if err != nil {
		// Clean up nonce on failure (allow retry)
		s.Redis.Del(ctx, nonceKey)
		return nil, err
	}

	return resp, nil
}

func (s *PaymentService) executeDirectPayment(claims *security.CheckoutClaims) (*model.PaymentConfirmResponse, error) {
	tx, err := s.DB.Beginx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Lock order
	order, err := postgres.GetOrderByIDForUpdate(tx, claims.OrderID)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("order_not_found")
	}
	if err != nil {
		return nil, err
	}

	if order.Status != model.StatusPending {
		return nil, fmt.Errorf("order_not_payable: status=%s", order.Status)
	}

	if order.Mode != model.ModeDirect {
		return nil, fmt.Errorf("order_not_direct_mode")
	}

	// Ensure account exists
	account, err := postgres.EnsureAccount(tx, order.UserID, order.PointsType)
	if err != nil {
		return nil, err
	}

	// Lock account row
	account, err = postgres.GetAccountByIDForUpdate(tx, account.ID)
	if err != nil {
		return nil, err
	}

	if account.Balance < order.Amount {
		return nil, fmt.Errorf("insufficient_balance")
	}

	oldBalance := account.Balance

	// Deduct balance
	ok, err := postgres.UpdateAccountDeduct(tx, account.ID, order.Amount, account.Version)
	if err != nil || !ok {
		return nil, fmt.Errorf("deduct_failed")
	}

	newBalance := oldBalance - order.Amount

	// Insert ledger entry (debit)
	desc := fmt.Sprintf("Payment for order %s", order.OrderNo)
	if err := postgres.InsertLedgerEntry(tx, account.ID, order.ID, 0,
		-order.Amount, model.LedgerTypeDebit, oldBalance, newBalance, &desc); err != nil {
		return nil, err
	}

	// Update order status
	paired, err := postgres.UpdateOrderStatusTransition(tx, order.ID, model.StatusPending, model.StatusPaid)
	if err != nil || !paired {
		return nil, fmt.Errorf("order_status_update_failed")
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	log.Printf("[Payment] Order %s paid by user %s, amount=%d, balance: %d→%d",
		order.OrderNo, order.UserID, order.Amount, oldBalance, newBalance)

	// Enqueue notification (async, after commit)
	s.enqueueNotify(order, nil)

	resp := &model.PaymentConfirmResponse{
		OrderNo:      order.OrderNo,
		Status:       model.StatusPaid,
		Amount:       order.Amount,
		BalanceAfter: newBalance,
		PaidAt:       time.Now().Format(time.RFC3339),
	}

	if sig, ts, err := s.buildReturnSignature(order); err == nil {
		resp.ReturnSign = sig
		resp.ReturnTS = ts
	}

	return resp, nil
}

// ConfirmAuthPayment freezes points for auth_capture mode.
func (s *PaymentService) ConfirmAuthPayment(tokenStr, csrfToken string) (*model.PaymentConfirmResponse, error) {
	claims, err := security.ParseCheckoutToken(s.CheckoutSecret, tokenStr)
	if err != nil {
		return nil, fmt.Errorf("token_invalid: %w", err)
	}

	ctx := context.Background()

	nonceKey := fmt.Sprintf("token_nonce:%s", claims.Nonce)
	ok, err := s.Redis.SetNX(ctx, nonceKey, "1", 15*time.Minute).Result()
	if err != nil || !ok {
		return nil, fmt.Errorf("token_already_used")
	}

	csrfKey := fmt.Sprintf("csrf:%s", csrfToken)
	csrfUserID, err := s.Redis.GetDel(ctx, csrfKey).Result()
	if err != nil || csrfUserID != claims.UserID {
		return nil, fmt.Errorf("csrf_invalid")
	}

	tx, err := s.DB.Beginx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	order, err := postgres.GetOrderByIDForUpdate(tx, claims.OrderID)
	if err != nil {
		return nil, err
	}

	if order.Status != model.StatusPending {
		return nil, fmt.Errorf("order_not_payable")
	}
	if order.Mode != model.ModeAuthCapture {
		return nil, fmt.Errorf("order_not_auth_capture_mode")
	}

	account, err := postgres.EnsureAccount(tx, order.UserID, order.PointsType)
	if err != nil {
		return nil, err
	}

	account, err = postgres.GetAccountByIDForUpdate(tx, account.ID)
	if err != nil {
		return nil, err
	}

	if account.Balance < order.Amount {
		return nil, fmt.Errorf("insufficient_balance")
	}

	oldBalance := account.Balance

	// Freeze
	ok, err = postgres.UpdateAccountFreeze(tx, account.ID, order.Amount, account.Version)
	if err != nil || !ok {
		return nil, fmt.Errorf("freeze_failed")
	}

	newBalance := oldBalance - order.Amount

	desc := fmt.Sprintf("Freeze for order %s", order.OrderNo)
	if err := postgres.InsertLedgerEntry(tx, account.ID, order.ID, 0,
		-order.Amount, model.LedgerTypeFreeze, oldBalance, newBalance, &desc); err != nil {
		return nil, err
	}

	paired, err := postgres.UpdateOrderStatusTransition(tx, order.ID, model.StatusPending, model.StatusAuthorized)
	if err != nil || !paired {
		return nil, fmt.Errorf("order_status_update_failed")
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &model.PaymentConfirmResponse{
		OrderNo:      order.OrderNo,
		Status:       model.StatusAuthorized,
		Amount:       order.Amount,
		BalanceAfter: newBalance,
		PaidAt:       time.Now().Format(time.RFC3339),
	}, nil
}

// CaptureAuthorizedOrder captures a previously authorized (frozen) order.
func (s *PaymentService) CaptureAuthorizedOrder(appID, orderNo, idempotencyKey string) (*model.PointsOrderResponse, error) {
	// Idempotency check
	if cached, err := postgres.GetIdempotencyRecord(s.DB, idempotencyKey); err == nil {
		var resp model.APIResponse
		json.Unmarshal([]byte(cached.Response), &resp)
		if data, ok := resp.Data.(model.PointsOrderResponse); ok {
			return &data, nil
		}
	}

	claimed, err := postgres.ClaimIdempotencyKey(s.DB, idempotencyKey, appID)
	if err != nil {
		return nil, err
	}
	if !claimed {
		if cached, err := postgres.GetIdempotencyRecord(s.DB, idempotencyKey); err == nil {
			var resp model.APIResponse
			json.Unmarshal([]byte(cached.Response), &resp)
		}
		return nil, fmt.Errorf("duplicate_capture")
	}

	tx, err := s.DB.Beginx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	order, err := postgres.GetOrderByNo(s.DB, orderNo)
	if err != nil {
		return nil, err
	}
	if order.AppID != appID {
		return nil, fmt.Errorf("unauthorized")
	}
	if order.Status != model.StatusAuthorized {
		return nil, fmt.Errorf("order_not_authorized")
	}

	order, err = postgres.GetOrderByIDForUpdate(tx, order.ID)
	if err != nil {
		return nil, err
	}

	account, err := postgres.GetAccountByUserAndTypeForUpdate(tx, order.UserID, order.PointsType)
	if err != nil {
		return nil, err
	}

	if account.FrozenBalance < order.Amount {
		return nil, fmt.Errorf("insufficient_frozen_balance")
	}

	if err := postgres.UpdateAccountCapture(tx, account.ID, order.Amount, account.Version); err != nil {
		return nil, err
	}

	desc := fmt.Sprintf("Capture for order %s", order.OrderNo)
	if err := postgres.InsertLedgerEntry(tx, account.ID, order.ID, 0,
		0, model.LedgerTypeCapture, account.Balance, account.Balance, &desc); err != nil {
		return nil, err
	}

	paired, err := postgres.UpdateOrderStatusTransition(tx, order.ID, model.StatusAuthorized, model.StatusPaid)
	if err != nil || !paired {
		return nil, fmt.Errorf("capture_failed")
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	order.Status = model.StatusPaid
	now := time.Now()
	order.PaidAt = &now

	resp := &model.PointsOrderResponse{
		OrderNo:         order.OrderNo,
		MerchantOrderNo: order.MerchantOrderNo,
		Status:          order.Status,
		Amount:          order.Amount,
		PointsType:      order.PointsType,
		Mode:            order.Mode,
		Subject:         order.Subject,
		PaidAt:          order.PaidAt,
		ExpiredAt:       order.ExpiredAt,
		CreatedAt:       order.CreatedAt,
	}

	apiResp := model.APIResponse{Code: 0, Message: "success", Data: resp}
	respBytes, _ := json.Marshal(apiResp)
	postgres.StoreIdempotencyResponse(s.DB, idempotencyKey, string(respBytes))

	// Enqueue notification
	s.enqueueNotify(order, order.PaidAt)

	return resp, nil
}

func (s *PaymentService) enqueueNotify(order *model.PointsOrder, paidAt *time.Time) {
	notifyURL := ""
	if order.NotifyURL != nil {
		notifyURL = *order.NotifyURL
	}
	if paidAt == nil {
		paidAt = order.PaidAt
	}

	job := &NotifyJob{
		OrderID:         order.ID,
		OrderNo:         order.OrderNo,
		AppID:           order.AppID,
		MerchantOrderNo: order.MerchantOrderNo,
		UserID:          order.UserID,
		PointsType:      order.PointsType,
		Amount:          order.Amount,
		Status:          order.Status,
		Mode:            order.Mode,
		Metadata:        order.Metadata,
		PaidAt:          paidAt,
		NotifyURL:       notifyURL,
	}

	if err := EnqueueNotify(s.Redis, job); err != nil {
		log.Printf("[Payment] failed to enqueue notify for order %s: %v", order.OrderNo, err)
	}
}

func (s *PaymentService) buildReturnSignature(order *model.PointsOrder) (string, int64, error) {
	app, err := postgres.GetMerchantApp(s.DB, order.AppID)
	if err != nil {
		return "", 0, err
	}
	ts := time.Now().Unix()
	payload := fmt.Sprintf("%s|%s|%d", order.OrderNo, order.Status, ts)
	mac := hmac.New(sha256.New, []byte(app.NotifySecret))
	mac.Write([]byte(payload))
	sign := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return sign, ts, nil
}
