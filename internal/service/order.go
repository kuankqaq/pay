package service

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"

	"github.com/kuank/pay/internal/model"
	"github.com/kuank/pay/internal/security"
	"github.com/kuank/pay/internal/store/postgres"
)

type OrderService struct {
	DB              *sqlx.DB
	Redis           *redis.Client
	CheckoutSecret  string
	CheckoutBaseURL string
	OrderExpireMins int
}

func NewOrderService(db *sqlx.DB, redisClient *redis.Client, checkoutSecret, checkoutBaseURL string, expireMins int) *OrderService {
	return &OrderService{
		DB:              db,
		Redis:           redisClient,
		CheckoutSecret:  checkoutSecret,
		CheckoutBaseURL: checkoutBaseURL,
		OrderExpireMins: expireMins,
	}
}

func (s *OrderService) CreateOrder(req *model.CreateOrderRequest, appID string) (*model.PointsOrderResponse, int, error) {
	req.PointsType = model.NormalizePointsType(req.PointsType)
	if !model.IsAllowedPointsType(req.PointsType) {
		return nil, http.StatusBadRequest, fmt.Errorf("points_type must be points or credits")
	}

	// 1. Check idempotency
	if cached, err := postgres.GetIdempotencyRecord(s.DB, req.IdempotencyKey); err == nil {
		var resp model.APIResponse
		if err := json.Unmarshal([]byte(cached.Response), &resp); err == nil {
			return nil, http.StatusOK, nil // return cached response
		}
	}

	claimed, err := postgres.ClaimIdempotencyKey(s.DB, req.IdempotencyKey, appID)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	if !claimed {
		// Another request won the race, fetch and return
		if cached, err := postgres.GetIdempotencyRecord(s.DB, req.IdempotencyKey); err == nil {
			var resp model.APIResponse
			if err := json.Unmarshal([]byte(cached.Response), &resp); err == nil {
				return nil, http.StatusOK, nil
			}
		}
		return nil, http.StatusInternalServerError, fmt.Errorf("idempotency conflict")
	}

	// 2. Check merchant_order_no uniqueness per app (already covered by create flow)
	existing, err := postgres.GetOrderByMerchantOrderNo(s.DB, appID, req.MerchantOrderNo)
	if err == nil && existing != nil {
		// Return existing order (idempotent by merchant_order_no)
		return s.buildOrderResponse(existing), http.StatusOK, nil
	}

	// 3. Generate order_no
	orderNo, err := postgres.GenerateOrderNo(s.DB)
	if err != nil {
		postgres.StoreIdempotencyResponse(s.DB, req.IdempotencyKey, `{"code":9999,"message":"failed to generate order number"}`)
		return nil, http.StatusInternalServerError, err
	}

	// 4. Set defaults
	mode := req.Mode
	if mode == "" {
		mode = model.ModeDirect
	}

	expiredAt := postgres.GenerateOrderExpireTime(s.OrderExpireMins)

	// 5. Insert order
	var bodyStr *string
	if req.Body != "" {
		bodyStr = &req.Body
	}
	var returnURLStr *string
	if req.ReturnURL != "" {
		returnURLStr = &req.ReturnURL
	}
	var notifyURLStr *string
	if req.NotifyURL != "" {
		notifyURLStr = &req.NotifyURL
	}
	metadata := req.Metadata
	if metadata == nil {
		metadata = json.RawMessage(`{}`)
	}

	order := &model.PointsOrder{
		OrderNo:         orderNo,
		MerchantOrderNo: req.MerchantOrderNo,
		AppID:           appID,
		UserID:          req.UserID,
		PointsType:      req.PointsType,
		Amount:          req.Amount,
		Subject:         req.Subject,
		Body:            bodyStr,
		ReturnURL:       returnURLStr,
		Metadata:        metadata,
		Mode:            mode,
		NotifyURL:       notifyURLStr,
		ExpiredAt:       expiredAt,
	}

	if err := postgres.InsertOrder(s.DB, order); err != nil {
		postgres.StoreIdempotencyResponse(s.DB, req.IdempotencyKey, `{"code":9999,"message":"failed to create order"}`)
		return nil, http.StatusInternalServerError, err
	}

	// 6. Generate checkout token
	checkoutToken, err := security.GenerateCheckoutToken(
		s.CheckoutSecret,
		order.ID,
		order.UserID,
		security.DefaultCheckoutTTL,
	)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	checkoutURL := fmt.Sprintf("%s/checkout?token=%s", s.CheckoutBaseURL, checkoutToken)

	resp := s.buildOrderResponse(order)
	resp.CheckoutURL = checkoutURL

	// 7. Store idempotency response
	apiResp := model.APIResponse{
		Code:    0,
		Message: "success",
		Data:    resp,
	}
	respBytes, _ := json.Marshal(apiResp)
	postgres.StoreIdempotencyResponse(s.DB, req.IdempotencyKey, string(respBytes))

	return resp, http.StatusCreated, nil
}

func (s *OrderService) GetOrder(orderNo string) (*model.PointsOrderResponse, error) {
	order, err := postgres.GetOrderByNo(s.DB, orderNo)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("order not found")
	}
	if err != nil {
		return nil, err
	}
	return s.buildOrderResponse(order), nil
}

func (s *OrderService) GetOrderByMerchantNo(appID, merchantOrderNo string) (*model.PointsOrderResponse, error) {
	order, err := postgres.GetOrderByMerchantOrderNo(s.DB, appID, merchantOrderNo)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("order not found")
	}
	if err != nil {
		return nil, err
	}
	return s.buildOrderResponse(order), nil
}

func (s *OrderService) CancelOrder(orderNo, appID, reason string) (*model.PointsOrderResponse, error) {
	tx, err := s.DB.Beginx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	order, err := postgres.GetOrderByNo(s.DB, orderNo)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("order not found")
	}
	if err != nil {
		return nil, err
	}

	// Verify ownership
	if order.AppID != appID {
		return nil, fmt.Errorf("unauthorized: order does not belong to this app")
	}

	// Verify cancellable state
	if order.Status != model.StatusPending && order.Status != model.StatusAuthorized {
		return nil, fmt.Errorf("order cannot be cancelled in status: %s", order.Status)
	}

	// If authorized (auth_capture), unfreeze
	if order.Status == model.StatusAuthorized {
		if err := s.unfreezeOrder(tx, order); err != nil {
			return nil, err
		}
	}

	ok, err := postgres.UpdateOrderStatusTransition(tx, order.ID, order.Status, model.StatusCancelled)
	if err != nil || !ok {
		return nil, fmt.Errorf("failed to cancel order")
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	order.Status = model.StatusCancelled
	now := time.Now()
	order.CancelledAt = &now

	// Enqueue notification
	s.enqueueCancelNotify(order)

	return s.buildOrderResponse(order), nil
}

func (s *OrderService) unfreezeOrder(tx *sqlx.Tx, order *model.PointsOrder) error {
	account, err := postgres.GetAccountByUserAndTypeForUpdate(tx, order.UserID, order.PointsType)
	if err != nil {
		return fmt.Errorf("account not found")
	}

	if account.FrozenBalance < order.Amount {
		return fmt.Errorf("insufficient frozen balance")
	}

	if err := postgres.UpdateAccountUnfreeze(tx, account.ID, order.Amount, account.Version); err != nil {
		return err
	}

	desc := fmt.Sprintf("Void order %s", order.OrderNo)
	return postgres.InsertLedgerEntry(tx, account.ID, order.ID, 0, order.Amount,
		model.LedgerTypeUnfreeze, account.Balance, account.Balance+order.Amount, &desc)
}

func (s *OrderService) enqueueCancelNotify(order *model.PointsOrder) {
	notifyURL := ""
	if order.NotifyURL != nil {
		notifyURL = *order.NotifyURL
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
		PaidAt:          order.PaidAt,
		NotifyURL:       notifyURL,
	}
	EnqueueNotify(s.Redis, job)
}

func (s *OrderService) buildOrderResponse(o *model.PointsOrder) *model.PointsOrderResponse {
	return &model.PointsOrderResponse{
		OrderNo:         o.OrderNo,
		MerchantOrderNo: o.MerchantOrderNo,
		Status:          o.Status,
		Amount:          o.Amount,
		PointsType:      o.PointsType,
		Mode:            o.Mode,
		Subject:         o.Subject,
		Body:            o.Body,
		Metadata:        o.Metadata,
		PaidAt:          o.PaidAt,
		CancelledAt:     o.CancelledAt,
		ExpiredAt:       o.ExpiredAt,
		CreatedAt:       o.CreatedAt,
	}
}
