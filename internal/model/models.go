package model

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/lib/pq"
)

const (
	PointsTypePoints  = "points"
	PointsTypeCredits = "credits"
)

func IsAllowedPointsType(pointsType string) bool {
	switch strings.TrimSpace(pointsType) {
	case PointsTypePoints, PointsTypeCredits:
		return true
	default:
		return false
	}
}

func NormalizePointsType(pointsType string) string {
	return strings.TrimSpace(pointsType)
}

// --- Merchant App ---

type MerchantApp struct {
	AppID        string         `db:"app_id" json:"app_id"`
	AppName      string         `db:"app_name" json:"app_name"`
	AppSecret    string         `db:"app_secret" json:"-"`
	Status       int            `db:"status" json:"status"`
	NotifyURL    string         `db:"notify_url" json:"notify_url"`
	NotifySecret string         `db:"notify_secret" json:"-"`
	ReturnURLs   pq.StringArray `db:"return_urls" json:"return_urls"`
	IPWhitelist  pq.StringArray `db:"ip_whitelist" json:"ip_whitelist"`
	RateLimitQPS int            `db:"rate_limit_qps" json:"rate_limit_qps"`
	CreatedAt    time.Time      `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time      `db:"updated_at" json:"updated_at"`
}

// --- Points Account ---

type PointsAccount struct {
	ID            int64     `db:"id" json:"id"`
	UserID        string    `db:"user_id" json:"user_id"`
	PointsType    string    `db:"points_type" json:"points_type"`
	Balance       int64     `db:"balance" json:"balance"`
	FrozenBalance int64     `db:"frozen_balance" json:"frozen_balance"`
	Version       int64     `db:"version" json:"version"`
	Status        int       `db:"status" json:"status"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time `db:"updated_at" json:"updated_at"`
}

type PointsAccountResponse struct {
	UserID        string `json:"user_id"`
	PointsType    string `json:"points_type"`
	Balance       int64  `json:"balance"`
	FrozenBalance int64  `json:"frozen_balance"`
}

// --- Points Order ---

type PointsOrder struct {
	ID              int64           `db:"id" json:"id"`
	OrderNo         string          `db:"order_no" json:"order_no"`
	MerchantOrderNo string          `db:"merchant_order_no" json:"merchant_order_no"`
	AppID           string          `db:"app_id" json:"app_id"`
	UserID          string          `db:"user_id" json:"user_id"`
	PointsType      string          `db:"points_type" json:"points_type"`
	Amount          int64           `db:"amount" json:"amount"`
	Subject         string          `db:"subject" json:"subject"`
	Body            *string         `db:"body" json:"body"`
	ReturnURL       *string         `db:"return_url" json:"return_url"`
	Metadata        json.RawMessage `db:"metadata" json:"metadata"`
	Mode            string          `db:"mode" json:"mode"`
	Status          string          `db:"status" json:"status"`
	NotifyURL       *string         `db:"notify_url" json:"notify_url"`
	NotifyStatus    string          `db:"notify_status" json:"notify_status"`
	NotifyCount     int             `db:"notify_count" json:"notify_count"`
	NotifyNextAt    *time.Time      `db:"notify_next_at" json:"notify_next_at"`
	PaidAt          *time.Time      `db:"paid_at" json:"paid_at"`
	CancelledAt     *time.Time      `db:"cancelled_at" json:"cancelled_at"`
	ExpiredAt       time.Time       `db:"expired_at" json:"expired_at"`
	CreatedAt       time.Time       `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time       `db:"updated_at" json:"updated_at"`
}

type PointsOrderResponse struct {
	OrderNo         string          `json:"order_no"`
	MerchantOrderNo string          `json:"merchant_order_no"`
	Status          string          `json:"status"`
	Amount          int64           `json:"amount"`
	PointsType      string          `json:"points_type"`
	Mode            string          `json:"mode"`
	Subject         string          `json:"subject"`
	Body            *string         `json:"body,omitempty"`
	Metadata        json.RawMessage `json:"metadata,omitempty"`
	CheckoutURL     string          `json:"checkout_url,omitempty"`
	PaidAt          *time.Time      `json:"paid_at,omitempty"`
	CancelledAt     *time.Time      `json:"cancelled_at,omitempty"`
	ExpiredAt       time.Time       `json:"expired_at"`
	CreatedAt       time.Time       `json:"created_at"`
}

// --- Points Ledger ---

type PointsLedgerEntry struct {
	ID            int64     `db:"id" json:"id"`
	AccountID     int64     `db:"account_id" json:"account_id"`
	OrderID       int64     `db:"order_id" json:"order_id"`
	RefundID      int64     `db:"refund_id" json:"refund_id"`
	Amount        int64     `db:"amount" json:"amount"`
	Type          string    `db:"type" json:"type"`
	BalanceBefore int64     `db:"balance_before" json:"balance_before"`
	BalanceAfter  int64     `db:"balance_after" json:"balance_after"`
	Description   *string   `db:"description" json:"description"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}

type LedgerEntryResponse struct {
	ID            int64     `json:"id"`
	OrderID       int64     `json:"order_id"`
	RefundID      int64     `json:"refund_id"`
	Amount        int64     `json:"amount"`
	Type          string    `json:"type"`
	BalanceBefore int64     `json:"balance_before"`
	BalanceAfter  int64     `json:"balance_after"`
	Description   *string   `json:"description,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

// --- Refund ---

type PointsRefund struct {
	ID             int64     `db:"id" json:"id"`
	RefundNo       string    `db:"refund_no" json:"refund_no"`
	OrderID        int64     `db:"order_id" json:"order_id"`
	OriginalAmount int64     `db:"original_amount" json:"original_amount"`
	RefundAmount   int64     `db:"refund_amount" json:"refund_amount"`
	Reason         *string   `db:"reason" json:"reason"`
	Status         string    `db:"status" json:"status"`
	ApprovedBy     *string   `db:"approved_by" json:"approved_by"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time `db:"updated_at" json:"updated_at"`
}

type RefundResponse struct {
	RefundNo       string    `json:"refund_no"`
	OrderNo        string    `json:"order_no"`
	OriginalAmount int64     `json:"original_amount"`
	RefundAmount   int64     `json:"refund_amount"`
	Reason         *string   `json:"reason,omitempty"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

// --- Idempotency ---

type IdempotencyRecord struct {
	IdempotencyKey string    `db:"idempotency_key"`
	AppID          string    `db:"app_id"`
	Response       string    `db:"response"`
	CreatedAt      time.Time `db:"created_at"`
	ExpiresAt      time.Time `db:"expires_at"`
}

// --- Notification ---

type NotifyRecord struct {
	ID           int64     `db:"id" json:"id"`
	OrderID      int64     `db:"order_id" json:"order_id"`
	NotifyType   string    `db:"notify_type" json:"notify_type"`
	NotifyURL    string    `db:"notify_url" json:"notify_url"`
	RequestBody  string    `db:"request_body" json:"request_body"`
	ResponseBody *string   `db:"response_body" json:"response_body"`
	ResponseCode *int      `db:"response_code" json:"response_code"`
	Success      bool      `db:"success" json:"success"`
	DurationMs   *int      `db:"duration_ms" json:"duration_ms"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

// --- Notify Payload (sent to merchant) ---

type NotifyPayload struct {
	NotifyID        string          `json:"notify_id"`
	NotifyType      string          `json:"notify_type"`
	OrderNo         string          `json:"order_no"`
	MerchantOrderNo string          `json:"merchant_order_no"`
	UserID          string          `json:"user_id"`
	PointsType      string          `json:"points_type"`
	Amount          int64           `json:"amount"`
	Status          string          `json:"status"`
	Mode            string          `json:"mode"`
	PaidAt          *time.Time      `json:"paid_at,omitempty"`
	Metadata        json.RawMessage `json:"metadata,omitempty"`
}

// --- Audit ---

type AuditLog struct {
	ID         int64           `db:"id" json:"id"`
	AdminID    int             `db:"admin_id" json:"admin_id"`
	Action     string          `db:"action" json:"action"`
	TargetType string          `db:"target_type" json:"target_type"`
	TargetID   int64           `db:"target_id" json:"target_id"`
	OldValue   json.RawMessage `db:"old_value" json:"old_value"`
	NewValue   json.RawMessage `db:"new_value" json:"new_value"`
	IPAddress  *string         `db:"ip_address" json:"ip_address"`
	UserAgent  *string         `db:"user_agent" json:"user_agent"`
	CreatedAt  time.Time       `db:"created_at" json:"created_at"`
}

// --- Admin ---

type AdminUser struct {
	ID           int       `db:"id" json:"id"`
	Username     string    `db:"username" json:"username"`
	PasswordHash string    `db:"password_hash" json:"-"`
	Role         string    `db:"role" json:"role"`
	Status       int       `db:"status" json:"status"`
	TOTPSecret   *string   `db:"totp_secret" json:"-"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

type UserAccount struct {
	ID           int64     `db:"id" json:"id"`
	Username     string    `db:"username" json:"username"`
	Email        *string   `db:"email" json:"email,omitempty"`
	PasswordHash *string   `db:"password_hash" json:"-"`
	Status       int       `db:"status" json:"status"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

type UserTransfer struct {
	ID         int64     `db:"id" json:"id"`
	TransferNo string    `db:"transfer_no" json:"transfer_no"`
	FromUserID string    `db:"from_user_id" json:"from_user_id"`
	ToUserID   string    `db:"to_user_id" json:"to_user_id"`
	PointsType string    `db:"points_type" json:"points_type"`
	Amount     int64     `db:"amount" json:"amount"`
	Note       *string   `db:"note" json:"note"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
}

// --- Reconciliation ---

type ReconciliationTask struct {
	ID              int64           `db:"id" json:"id"`
	TaskDate        string          `db:"task_date" json:"task_date"`
	Status          string          `db:"status" json:"status"`
	AccountsChecked int             `db:"accounts_checked" json:"accounts_checked"`
	Mismatches      int             `db:"mismatches" json:"mismatches"`
	Detail          json.RawMessage `db:"detail" json:"detail"`
	CreatedAt       time.Time       `db:"created_at" json:"created_at"`
	FinishedAt      *time.Time      `db:"finished_at" json:"finished_at"`
}

// --- Risk ---

type RiskRule struct {
	ID        int             `db:"id" json:"id"`
	RuleName  string          `db:"rule_name" json:"rule_name"`
	RuleType  string          `db:"rule_type" json:"rule_type"`
	Config    json.RawMessage `db:"config" json:"config"`
	Enabled   bool            `db:"enabled" json:"enabled"`
	CreatedAt time.Time       `db:"created_at" json:"created_at"`
	UpdatedAt time.Time       `db:"updated_at" json:"updated_at"`
}

// --- Outbox ---

type OutboxEvent struct {
	ID          int64           `db:"id" json:"id"`
	EventType   string          `db:"event_type" json:"event_type"`
	Payload     json.RawMessage `db:"payload" json:"payload"`
	CreatedAt   time.Time       `db:"created_at" json:"created_at"`
	Published   bool            `db:"published" json:"published"`
	PublishedAt *time.Time      `db:"published_at" json:"published_at"`
}

// --- API Request/Response types ---

type CreateOrderRequest struct {
	AppID           string          `json:"app_id" binding:"required"`
	MerchantOrderNo string          `json:"merchant_order_no" binding:"required"`
	UserID          string          `json:"user_id" binding:"required"`
	PointsType      string          `json:"points_type" binding:"required"`
	Amount          int64           `json:"amount" binding:"required"`
	Subject         string          `json:"subject" binding:"required"`
	Body            string          `json:"body"`
	ReturnURL       string          `json:"return_url"`
	Mode            string          `json:"mode"`
	NotifyURL       string          `json:"notify_url"`
	Metadata        json.RawMessage `json:"metadata"`
	IdempotencyKey  string          `json:"idempotency_key" binding:"required"`
}

type CancelOrderRequest struct {
	AppID  string `json:"app_id" binding:"required"`
	Reason string `json:"reason"`
}

type CaptureOrderRequest struct {
	AppID          string `json:"app_id" binding:"required"`
	IdempotencyKey string `json:"idempotency_key" binding:"required"`
}

type CreateRefundRequest struct {
	AppID          string `json:"app_id" binding:"required"`
	OrderNo        string `json:"order_no" binding:"required"`
	RefundAmount   int64  `json:"refund_amount" binding:"required"`
	Reason         string `json:"reason"`
	IdempotencyKey string `json:"idempotency_key" binding:"required"`
}

type ConfirmPaymentRequest struct {
	Token     string `json:"token" binding:"required"`
	CSRFToken string `json:"csrf_token" binding:"required"`
}

type CheckoutPageResponse struct {
	OrderNo       string `json:"order_no"`
	Subject       string `json:"subject"`
	Body          string `json:"body"`
	Amount        int64  `json:"amount"`
	PointsType    string `json:"points_type"`
	PointsBalance int64  `json:"points_balance"`
	CSRFToken     string `json:"csrf_token"`
	ExpiredAt     string `json:"expired_at"`
	ReturnURL     string `json:"return_url,omitempty"`
}

type PaymentConfirmResponse struct {
	OrderNo      string `json:"order_no"`
	Status       string `json:"status"`
	Amount       int64  `json:"amount"`
	BalanceAfter int64  `json:"balance_after"`
	PaidAt       string `json:"paid_at"`
	ReturnSign   string `json:"return_sign,omitempty"`
	ReturnTS     int64  `json:"return_ts,omitempty"`
}

type UserRegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserTransferRequest struct {
	ToUserID   string `json:"to_user_id" binding:"required"`
	PointsType string `json:"points_type" binding:"required"`
	Amount     int64  `json:"amount" binding:"required"`
	Note       string `json:"note"`
}

type UserTransferRecord struct {
	TransferNo   string    `json:"transfer_no"`
	Direction    string    `json:"direction"`
	Counterparty string    `json:"counterparty"`
	PointsType   string    `json:"points_type"`
	Amount       int64     `json:"amount"`
	Note         *string   `json:"note,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type PaginatedLedgerResponse struct {
	Total   int                   `json:"total"`
	Page    int                   `json:"page"`
	Size    int                   `json:"size"`
	Records []LedgerEntryResponse `json:"records"`
}

type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Order state constants
const (
	StatusPending         = "pending"
	StatusAuthorized      = "authorized"
	StatusPaid            = "paid"
	StatusCancelled       = "cancelled"
	StatusExpired         = "expired"
	StatusPartialRefunded = "partial_refunded"
	StatusRefunded        = "refunded"
)

// Ledger types
const (
	LedgerTypeDebit       = "debit"
	LedgerTypeCredit      = "credit"
	LedgerTypeFreeze      = "freeze"
	LedgerTypeUnfreeze    = "unfreeze"
	LedgerTypeCapture     = "capture"
	LedgerTypeAdminAdjust = "admin_adjust"
	LedgerTypeTransferOut = "transfer_out"
	LedgerTypeTransferIn  = "transfer_in"
)

// Payment modes
const (
	ModeDirect      = "direct"
	ModeAuthCapture = "auth_capture"
)

// Notify types
const (
	NotifyPaymentSucceeded = "payment.succeeded"
	NotifyPaymentCancelled = "payment.cancelled"
	NotifyPaymentExpired   = "payment.expired"
	NotifyRefundSucceeded  = "refund.succeeded"
	NotifyRefundFailed     = "refund.failed"
)

// Admin roles
const (
	RoleSuperAdmin = "super_admin"
	RoleOperator   = "operator"
	RoleViewer     = "viewer"
)

// Error codes
const (
	ErrCodeSuccess             = 0
	ErrCodeInvalidSignature    = 1001
	ErrCodeAppDisabled         = 1002
	ErrCodeDuplicateOrder      = 1003
	ErrCodeInvalidIdempotency  = 1004
	ErrCodeOrderNotFound       = 2001
	ErrCodeOrderNotCancellable = 2002
	ErrCodeOrderNotRefundable  = 2003
	ErrCodeInsufficientBalance = 3001
	ErrCodeAccountNotFound     = 3002
	ErrCodeTokenExpired        = 4001
	ErrCodeTokenInvalid        = 4002
	ErrCodeCSRFMismatch        = 4003
	ErrCodeRateLimited         = 4004
	ErrCodeInvalidReturnURL    = 4005
	ErrCodeRefundExceedsAmount = 5001
	ErrCodeInternalError       = 9999
)
