package service

import (
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"

	"github.com/kuank/pay/internal/middleware"
	"github.com/kuank/pay/internal/model"
	"github.com/kuank/pay/internal/store/postgres"
)

type Handler struct {
	DB         *sqlx.DB
	Redis      *redis.Client
	OrderSvc   *OrderService
	PaymentSvc *PaymentService
	RefundSvc  *RefundService
}

func NewHandler(db *sqlx.DB, redisClient *redis.Client, checkoutSecret, checkoutBaseURL string, orderExpireMins int) *Handler {
	paymentSvc := NewPaymentService(db, redisClient, checkoutSecret)
	return &Handler{
		DB:         db,
		Redis:      redisClient,
		OrderSvc:   NewOrderService(db, redisClient, checkoutSecret, checkoutBaseURL, orderExpireMins),
		PaymentSvc: paymentSvc,
		RefundSvc:  NewRefundService(db, redisClient, paymentSvc),
	}
}

// ============================================
// Order Handlers
// ============================================

func (h *Handler) CreateOrder(c *gin.Context) {
	appID, ok := c.Get("app_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeInvalidSignature, Message: "missing app_id"})
		return
	}

	app, err := postgres.GetMerchantApp(h.DB, appID.(string))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeAppDisabled, Message: "invalid app_id"})
		return
	}
	if app.Status != 1 {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeAppDisabled, Message: "app is disabled"})
		return
	}
	if !middleware.ValidateRequestSignature(c, app.AppSecret) {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeInvalidSignature, Message: "invalid signature"})
		return
	}

	var req model.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: model.ErrCodeInternalError, Message: err.Error()})
		return
	}

	if req.NotifyURL == "" {
		req.NotifyURL = app.NotifyURL
	}
	if req.ReturnURL != "" && !isReturnURLAllowed(req.ReturnURL, []string(app.ReturnURLs)) {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: model.ErrCodeInvalidReturnURL, Message: "return_url is not allowed"})
		return
	}

	resp, statusCode, err := h.OrderSvc.CreateOrder(&req, appID.(string))
	if err != nil {
		log.Printf("[CreateOrder] error: %v", err)
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: model.ErrCodeInternalError, Message: err.Error()})
		return
	}

	c.JSON(statusCode, model.APIResponse{Code: 0, Message: "success", Data: resp})
}

func isReturnURLAllowed(raw string, allowHosts []string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Hostname() == "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	for _, h := range allowHosts {
		allowed := strings.ToLower(strings.TrimSpace(h))
		if allowed == "" {
			continue
		}
		if host == allowed || strings.HasSuffix(host, "."+allowed) {
			return true
		}
	}
	return false
}

func (h *Handler) QueryOrder(c *gin.Context) {
	appID, _ := c.Get("app_id")
	orderNo := c.Param("order_no")

	app, err := postgres.GetMerchantApp(h.DB, appID.(string))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeAppDisabled, Message: "invalid app_id"})
		return
	}
	if !middleware.ValidateRequestSignature(c, app.AppSecret) {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeInvalidSignature, Message: "invalid signature"})
		return
	}

	order, err := h.OrderSvc.GetOrder(orderNo)
	if err != nil {
		c.JSON(http.StatusNotFound, model.APIResponse{Code: model.ErrCodeOrderNotFound, Message: "order not found"})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: order})
}

func (h *Handler) QueryOrderByMerchantNo(c *gin.Context) {
	appID, _ := c.Get("app_id")
	merchantOrderNo := c.Param("merchant_order_no")

	app, err := postgres.GetMerchantApp(h.DB, appID.(string))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeAppDisabled, Message: "invalid app_id"})
		return
	}
	if !middleware.ValidateRequestSignature(c, app.AppSecret) {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeInvalidSignature, Message: "invalid signature"})
		return
	}

	order, err := h.OrderSvc.GetOrderByMerchantNo(appID.(string), merchantOrderNo)
	if err != nil {
		c.JSON(http.StatusNotFound, model.APIResponse{Code: model.ErrCodeOrderNotFound, Message: "order not found"})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: order})
}

func (h *Handler) CancelOrder(c *gin.Context) {
	appID, _ := c.Get("app_id")
	orderNo := c.Param("order_no")

	app, err := postgres.GetMerchantApp(h.DB, appID.(string))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeAppDisabled, Message: "invalid app_id"})
		return
	}
	if !middleware.ValidateRequestSignature(c, app.AppSecret) {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeInvalidSignature, Message: "invalid signature"})
		return
	}

	var req model.CancelOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: model.ErrCodeInternalError, Message: err.Error()})
		return
	}

	order, err := h.OrderSvc.CancelOrder(orderNo, appID.(string), req.Reason)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: model.ErrCodeOrderNotCancellable, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: order})
}

// ============================================
// Checkout Handlers
// ============================================

func (h *Handler) GetCheckoutPage(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: model.ErrCodeTokenInvalid, Message: "missing token"})
		return
	}

	data, err := h.PaymentSvc.GetCheckoutPageData(token)
	if err != nil {
		log.Printf("[GetCheckoutPage] error: %v", err)
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: model.ErrCodeTokenInvalid, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: data})
}

func (h *Handler) ConfirmPayment(c *gin.Context) {
	var req model.ConfirmPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: model.ErrCodeInternalError, Message: err.Error()})
		return
	}

	// Rate limiting: 5 attempts per user per 60s
	// Claims parsed from token to identify user, but for simplicity:
	// The PaymentService handles rate limiting internally

	resp, err := h.PaymentSvc.ConfirmDirectPayment(req.Token, req.CSRFToken)
	if err != nil {
		log.Printf("[ConfirmPayment] error: %v", err)
		code := model.ErrCodeInternalError
		switch {
		case err.Error() == "insufficient_balance":
			code = model.ErrCodeInsufficientBalance
		case err.Error() == "token_already_used":
			code = model.ErrCodeTokenInvalid
		case err.Error() == "csrf_invalid":
			code = model.ErrCodeCSRFMismatch
		case err.Error() == "order_not_payable":
			code = model.ErrCodeOrderNotFound
		}
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: code, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: resp})
}

// ============================================
// Capture Handler
// ============================================

func (h *Handler) CaptureOrder(c *gin.Context) {
	appID, _ := c.Get("app_id")
	orderNo := c.Param("order_no")

	app, err := postgres.GetMerchantApp(h.DB, appID.(string))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeAppDisabled, Message: "invalid app_id"})
		return
	}
	if !middleware.ValidateRequestSignature(c, app.AppSecret) {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeInvalidSignature, Message: "invalid signature"})
		return
	}

	var req model.CaptureOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: model.ErrCodeInternalError, Message: err.Error()})
		return
	}

	resp, err := h.PaymentSvc.CaptureAuthorizedOrder(appID.(string), orderNo, req.IdempotencyKey)
	if err != nil {
		log.Printf("[CaptureOrder] error: %v", err)
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: model.ErrCodeInternalError, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: resp})
}

// ============================================
// Account Handlers
// ============================================

func (h *Handler) QueryAccountBalance(c *gin.Context) {
	appID, _ := c.Get("app_id")
	userID := c.Param("user_id")
	pointsType := model.NormalizePointsType(c.DefaultQuery("points_type", model.PointsTypePoints))
	if !model.IsAllowedPointsType(pointsType) {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: "points_type must be points or credits"})
		return
	}

	app, err := postgres.GetMerchantApp(h.DB, appID.(string))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeAppDisabled, Message: "invalid app_id"})
		return
	}
	if !middleware.ValidateRequestSignature(c, app.AppSecret) {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeInvalidSignature, Message: "invalid signature"})
		return
	}

	account, err := postgres.GetAccountByUserAndType(h.DB, userID, pointsType)
	if err != nil {
		// Return zero balance if account doesn't exist yet
		c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: &model.PointsAccountResponse{
			UserID: userID, PointsType: pointsType, Balance: 0, FrozenBalance: 0,
		}})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: &model.PointsAccountResponse{
		UserID: account.UserID, PointsType: account.PointsType,
		Balance: account.Balance, FrozenBalance: account.FrozenBalance,
	}})
}

func (h *Handler) QueryAccountLedger(c *gin.Context) {
	appID, _ := c.Get("app_id")
	userID := c.Param("user_id")
	pointsType := model.NormalizePointsType(c.DefaultQuery("points_type", model.PointsTypePoints))
	if !model.IsAllowedPointsType(pointsType) {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: "points_type must be points or credits"})
		return
	}
	page := parseInt(c.DefaultQuery("page", "1"), 1)
	size := parseInt(c.DefaultQuery("size", "20"), 20)

	app, err := postgres.GetMerchantApp(h.DB, appID.(string))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeAppDisabled, Message: "invalid app_id"})
		return
	}
	if !middleware.ValidateRequestSignature(c, app.AppSecret) {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeInvalidSignature, Message: "invalid signature"})
		return
	}

	account, err := postgres.GetAccountByUserAndType(h.DB, userID, pointsType)
	if err != nil {
		c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: &model.PaginatedLedgerResponse{
			Total: 0, Page: page, Size: size, Records: []model.LedgerEntryResponse{},
		}})
		return
	}

	entries, total, err := postgres.GetLedgerByAccount(h.DB, account.ID, page, size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: model.ErrCodeInternalError, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: &model.PaginatedLedgerResponse{
		Total: total, Page: page, Size: size, Records: entries,
	}})
}

// ============================================
// Refund Handlers (Phase 5 stubs)
// ============================================

func (h *Handler) CreateRefund(c *gin.Context) {
	appID, _ := c.Get("app_id")

	app, err := postgres.GetMerchantApp(h.DB, appID.(string))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeAppDisabled, Message: "invalid app_id"})
		return
	}
	if !middleware.ValidateRequestSignature(c, app.AppSecret) {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeInvalidSignature, Message: "invalid signature"})
		return
	}

	var req model.CreateRefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: model.ErrCodeInternalError, Message: err.Error()})
		return
	}

	resp, err := h.RefundSvc.CreateRefund(appID.(string), &req)
	if err != nil {
		log.Printf("[CreateRefund] error: %v", err)
		code := model.ErrCodeInternalError
		if err.Error() == "order_not_refundable" {
			code = model.ErrCodeOrderNotRefundable
		} else if err.Error() == "refund_exceeds_amount" {
			code = model.ErrCodeRefundExceedsAmount
		}
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: code, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: resp})
}

func (h *Handler) QueryRefund(c *gin.Context) {
	appID, _ := c.Get("app_id")
	refundNo := c.Param("refund_no")

	app, err := postgres.GetMerchantApp(h.DB, appID.(string))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeAppDisabled, Message: "invalid app_id"})
		return
	}
	if !middleware.ValidateRequestSignature(c, app.AppSecret) {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: model.ErrCodeInvalidSignature, Message: "invalid signature"})
		return
	}

	resp, err := h.RefundSvc.GetRefund(refundNo)
	if err != nil {
		c.JSON(http.StatusNotFound, model.APIResponse{Code: model.ErrCodeOrderNotFound, Message: "refund not found"})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: resp})
}

func parseInt(s string, fallback int) int {
	if s == "" {
		return fallback
	}
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return fallback
		}
		n = n*10 + int(c-'0')
	}
	return n
}
