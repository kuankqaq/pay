package service

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"

	"github.com/kuank/pay/internal/middleware"
	"github.com/kuank/pay/internal/model"
	"github.com/kuank/pay/internal/security"
	"github.com/kuank/pay/internal/store/postgres"
)

type AdminService struct {
	DB        *sqlx.DB
	JWTSecret string
	RDB       *redis.Client
}

func NewAdminService(db *sqlx.DB, jwtSecret string, rdb *redis.Client) *AdminService {
	return &AdminService{DB: db, JWTSecret: jwtSecret, RDB: rdb}
}

func (s *AdminService) resolveAccountUserID(identifier string) (string, error) {
	userID := strings.TrimSpace(identifier)
	if userID == "" {
		return "", nil
	}

	var username string
	err := s.DB.Get(&username, `
		SELECT username
		FROM user_accounts
		WHERE username = $1 OR id::text = $1
		ORDER BY CASE WHEN username = $1 THEN 0 ELSE 1 END
		LIMIT 1
	`, userID)
	if err == nil {
		return username, nil
	}
	if err == sql.ErrNoRows {
		return userID, nil
	}
	return "", err
}

// Login authenticates an admin user and returns a JWT (still available for API use).
func (s *AdminService) Login(username, password string) (string, error) {
	var admin model.AdminUser
	err := s.DB.Get(&admin, `SELECT * FROM admin_users WHERE username = $1`, username)
	if err != nil {
		return "", fmt.Errorf("invalid credentials")
	}
	if admin.Status != 1 {
		return "", fmt.Errorf("account disabled")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)); err != nil {
		return "", fmt.Errorf("invalid credentials")
	}

	claims := middleware.AdminClaims{
		AdminID:  admin.ID,
		Username: admin.Username,
		Role:     admin.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.JWTSecret))
}

// ManualAdjustPoints adjusts a user's points balance and records the audit trail.
func (s *AdminService) ManualAdjustPoints(adminID int, adminIP string, userID, pointsType string, amount int64, reason string) error {
	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	userID, err = s.resolveAccountUserID(userID)
	if err != nil {
		return err
	}

	account, err := postgres.EnsureAccount(tx, userID, pointsType)
	if err != nil {
		return err
	}

	account, err = postgres.GetAccountByIDForUpdate(tx, account.ID)
	if err != nil {
		return err
	}

	oldBalance := account.Balance
	oldJSON, _ := json.Marshal(map[string]int64{"balance": oldBalance, "frozen_balance": account.FrozenBalance})

	if amount > 0 {
		_, err = postgres.UpdateAccountCredit(tx, account.ID, amount, account.Version)
	} else {
		_, err = postgres.UpdateAccountDeduct(tx, account.ID, -amount, account.Version)
	}
	if err != nil {
		return fmt.Errorf("adjustment failed: %w", err)
	}

	newBalance := oldBalance + amount
	ledgerType := model.LedgerTypeAdminAdjust
	desc := fmt.Sprintf("Admin adjustment: %s", reason)
	if err := postgres.InsertLedgerEntry(tx, account.ID, 0, 0,
		amount, ledgerType, oldBalance, newBalance, &desc); err != nil {
		return err
	}

	newJSON, _ := json.Marshal(map[string]int64{"balance": newBalance, "frozen_balance": account.FrozenBalance})
	_, err = tx.Exec(`
		INSERT INTO audit_logs (admin_id, action, target_type, target_id, old_value, new_value, ip_address)
		VALUES ($1, 'manual_adjust', 'account', $2, $3, $4, $5)
	`, adminID, account.ID, oldJSON, newJSON, adminIP)
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	log.Printf("[Admin] admin_id=%d adjusted user=%s type=%s amount=%d reason=%s", adminID, userID, pointsType, amount, reason)
	return nil
}

// SearchOrders searches payment orders.
func (s *AdminService) SearchOrders(appID, userID, status string, page, size int) ([]model.PointsOrderResponse, int, error) {
	orders, total, err := postgres.ListOrders(s.DB, appID, userID, status, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}

	resp := make([]model.PointsOrderResponse, len(orders))
	for i, o := range orders {
		resp[i] = model.PointsOrderResponse{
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
	return resp, total, nil
}

// AuditLog looks up audit logs.
func (s *AdminService) AuditLog(targetType string, targetID int64, page, size int) ([]model.AuditLog, int, error) {
	var logs []model.AuditLog
	var total int

	query := `SELECT * FROM audit_logs WHERE 1=1`
	countQuery := `SELECT COUNT(*) FROM audit_logs WHERE 1=1`
	args := []interface{}{}
	argIdx := 0

	if targetType != "" {
		argIdx++
		query += fmt.Sprintf(" AND target_type = $%d", argIdx)
		countQuery += fmt.Sprintf(" AND target_type = $%d", argIdx)
		args = append(args, targetType)
	}
	if targetID > 0 {
		argIdx++
		query += fmt.Sprintf(" AND target_id = $%d", argIdx)
		countQuery += fmt.Sprintf(" AND target_id = $%d", argIdx)
		args = append(args, targetID)
	}

	s.DB.Get(&total, countQuery, args...)

	argIdx++
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d", argIdx)
	args = append(args, size)
	argIdx++
	query += fmt.Sprintf(" OFFSET $%d", argIdx)
	args = append(args, (page-1)*size)

	err := s.DB.Select(&logs, query, args...)
	return logs, total, err
}

// Admin API Handlers

func (s *AdminService) HandleLogin(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}

	// Look up admin user
	var admin model.AdminUser
	err := s.DB.Get(&admin, `SELECT * FROM admin_users WHERE username = $1`, req.Username)
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: 9999, Message: "invalid credentials"})
		return
	}
	if admin.Status != 1 {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: 9999, Message: "account disabled"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: 9999, Message: "invalid credentials"})
		return
	}

	// Create session
	sessionID, err := security.GenerateSessionID()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: "failed to create session"})
		return
	}

	sess := &security.AdminSession{
		AdminID:  admin.ID,
		Username: admin.Username,
		Role:     admin.Role,
	}
	if err := security.SaveSession(c.Request.Context(), s.RDB, sessionID, sess); err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: "failed to save session"})
		return
	}

	// Also generate a JWT for API clients that prefer token auth
	jwtToken, _ := s.Login(req.Username, req.Password)

	// Set cookie (HTTP-only, SameSite Lax)
	maxAge := int(security.SessionTTL.Seconds())
	c.SetCookie(
		security.SessionCookie,
		sessionID,
		maxAge,
		"/",
		"",
		false, // secure: false for local dev, set true in production
		true,  // httpOnly
	)
	c.SetSameSite(http.SameSiteLaxMode)

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: gin.H{
		"token":      jwtToken,
		"expires_in": int(security.SessionTTL.Seconds()),
		"username":   admin.Username,
		"role":       admin.Role,
	}})
}

func (s *AdminService) HandleLogout(c *gin.Context) {
	if sessionID, err := c.Cookie(security.SessionCookie); err == nil && sessionID != "" {
		_ = security.DeleteSession(c.Request.Context(), s.RDB, sessionID)
	}

	c.SetCookie(security.SessionCookie, "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "logged out"})
}

func (s *AdminService) HandleCurrentUser(c *gin.Context) {
	adminID, _ := c.Get("admin_id")
	adminUsername, _ := c.Get("admin_username")
	adminRole, _ := c.Get("admin_role")

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: gin.H{
		"id":       adminID,
		"username": adminUsername,
		"role":     adminRole,
	}})
}

func (s *AdminService) HandleSearchOrders(c *gin.Context) {
	appID := c.Query("app_id")
	userID := c.Query("user_id")
	status := c.Query("status")
	page := parseInt(c.DefaultQuery("page", "1"), 1)
	size := parseInt(c.DefaultQuery("size", "20"), 20)

	orders, total, err := s.SearchOrders(appID, userID, status, page, size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: gin.H{
		"total":   total,
		"page":    page,
		"size":    size,
		"records": orders,
	}})
}

func (s *AdminService) HandleManualAdjust(c *gin.Context) {
	adminID, _ := c.Get("admin_id")
	adminIP := c.ClientIP()

	var req struct {
		UserID     string `json:"user_id" binding:"required"`
		PointsType string `json:"points_type" binding:"required"`
		Amount     int64  `json:"amount" binding:"required"`
		Reason     string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}

	req.PointsType = model.NormalizePointsType(req.PointsType)
	if !model.IsAllowedPointsType(req.PointsType) {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: "points_type must be points or credits"})
		return
	}

	if err := s.ManualAdjustPoints(adminID.(int), adminIP, req.UserID, req.PointsType, req.Amount, req.Reason); err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "adjustment successful"})
}

func (s *AdminService) HandleDashboard(c *gin.Context) {
	var stats struct {
		TodayOrders   int64                       `json:"today_orders"`
		TodayRevenue  int64                       `json:"today_revenue"`
		PendingOrders int64                       `json:"pending_orders"`
		TotalAccounts int64                       `json:"total_accounts"`
		RecentOrders  []model.PointsOrderResponse `json:"recent_orders"`
	}

	s.DB.Get(&stats.TodayOrders, `SELECT COUNT(*) FROM points_orders WHERE created_at >= CURRENT_DATE`)
	s.DB.Get(&stats.TodayRevenue, `SELECT COALESCE(SUM(amount), 0) FROM points_orders WHERE status IN ('paid','captured','refunded','part_refund') AND created_at >= CURRENT_DATE`)
	s.DB.Get(&stats.PendingOrders, `SELECT COUNT(*) FROM points_orders WHERE status = 'pending'`)
	s.DB.Get(&stats.TotalAccounts, `SELECT COUNT(*) FROM points_accounts`)

	orders, _, _ := postgres.ListOrders(s.DB, "", "", "", 5, 0)
	stats.RecentOrders = make([]model.PointsOrderResponse, len(orders))
	for i, o := range orders {
		stats.RecentOrders[i] = model.PointsOrderResponse{
			OrderNo: o.OrderNo, MerchantOrderNo: o.MerchantOrderNo,
			Status: o.Status, Amount: o.Amount, PointsType: o.PointsType,
			Mode: o.Mode, Subject: o.Subject, Body: o.Body, Metadata: o.Metadata,
			PaidAt: o.PaidAt, CancelledAt: o.CancelledAt,
			ExpiredAt: o.ExpiredAt, CreatedAt: o.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: stats})
}

func (s *AdminService) HandleGetAccount(c *gin.Context) {
	userID, err := s.resolveAccountUserID(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	if userID == "" {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: "user_id is required"})
		return
	}

	rows, err := s.DB.Query(
		`SELECT user_id, points_type, balance, frozen_balance FROM points_accounts WHERE user_id = $1`,
		userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	defer rows.Close()

	type AccountInfo struct {
		UserID        string `json:"user_id"`
		PointsType    string `json:"points_type"`
		Balance       int64  `json:"balance"`
		FrozenBalance int64  `json:"frozen_balance"`
	}
	var accounts []AccountInfo
	for rows.Next() {
		var a AccountInfo
		if err := rows.Scan(&a.UserID, &a.PointsType, &a.Balance, &a.FrozenBalance); err != nil {
			c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
			return
		}
		accounts = append(accounts, a)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	if accounts == nil {
		accounts = []AccountInfo{}
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: accounts})
}

func (s *AdminService) HandleAuditLog(c *gin.Context) {
	targetType := c.Query("target_type")
	targetID := int64(0)
	if v := c.Query("target_id"); v != "" {
		targetID = int64(parseInt(v, 0))
	}
	page := parseInt(c.DefaultQuery("page", "1"), 1)
	size := parseInt(c.DefaultQuery("size", "20"), 20)

	logs, total, err := s.AuditLog(targetType, targetID, page, size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: gin.H{
		"total":   total,
		"page":    page,
		"size":    size,
		"records": logs,
	}})
}

func (s *AdminService) HandleListApps(c *gin.Context) {
	apps, err := postgres.ListMerchantApps(s.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: apps})
}

func (s *AdminService) HandleCreateApp(c *gin.Context) {
	var req struct {
		AppName      string   `json:"app_name" binding:"required"`
		NotifyURL    string   `json:"notify_url" binding:"required"`
		ReturnURLs   []string `json:"return_urls"`
		IPWhitelist  []string `json:"ip_whitelist"`
		RateLimitQPS int      `json:"rate_limit_qps"`
		AppID        string   `json:"app_id"`
		AppSecret    string   `json:"app_secret"`
		NotifySecret string   `json:"notify_secret"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}

	appID := strings.TrimSpace(req.AppID)
	if appID == "" {
		appID = "app_" + randomHex(6)
	}
	appSecret := strings.TrimSpace(req.AppSecret)
	if appSecret == "" {
		appSecret = randomHex(32)
	}
	notifySecret := strings.TrimSpace(req.NotifySecret)
	if notifySecret == "" {
		notifySecret = randomHex(32)
	}
	qps := req.RateLimitQPS
	if qps <= 0 {
		qps = 100
	}

	app := &model.MerchantApp{
		AppID:        appID,
		AppName:      strings.TrimSpace(req.AppName),
		AppSecret:    appSecret,
		Status:       1,
		NotifyURL:    strings.TrimSpace(req.NotifyURL),
		NotifySecret: notifySecret,
		ReturnURLs:   sanitizeStringList(req.ReturnURLs),
		IPWhitelist:  sanitizeStringList(req.IPWhitelist),
		RateLimitQPS: qps,
	}
	if err := postgres.CreateMerchantApp(s.DB, app); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: gin.H{
		"app_id":         appID,
		"app_name":       app.AppName,
		"app_secret":     appSecret,
		"notify_secret":  notifySecret,
		"notify_url":     app.NotifyURL,
		"return_urls":    app.ReturnURLs,
		"ip_whitelist":   app.IPWhitelist,
		"rate_limit_qps": qps,
		"status":         1,
	}})
}

func (s *AdminService) HandleUpdateApp(c *gin.Context) {
	appID := strings.TrimSpace(c.Param("app_id"))
	if appID == "" {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: "app_id is required"})
		return
	}

	var req struct {
		AppName      string   `json:"app_name" binding:"required"`
		NotifyURL    string   `json:"notify_url" binding:"required"`
		ReturnURLs   []string `json:"return_urls"`
		IPWhitelist  []string `json:"ip_whitelist"`
		RateLimitQPS int      `json:"rate_limit_qps"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}

	qps := req.RateLimitQPS
	if qps <= 0 {
		qps = 100
	}

	app := &model.MerchantApp{
		AppID:        appID,
		AppName:      strings.TrimSpace(req.AppName),
		NotifyURL:    strings.TrimSpace(req.NotifyURL),
		ReturnURLs:   sanitizeStringList(req.ReturnURLs),
		IPWhitelist:  sanitizeStringList(req.IPWhitelist),
		RateLimitQPS: qps,
	}
	if err := postgres.UpdateMerchantApp(s.DB, app); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, model.APIResponse{Code: 9999, Message: "merchant app not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success"})
}

func (s *AdminService) HandleUpdateAppStatus(c *gin.Context) {
	appID := strings.TrimSpace(c.Param("app_id"))
	if appID == "" {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: "app_id is required"})
		return
	}
	var req struct {
		Status int `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	if req.Status != 0 && req.Status != 1 {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: "status must be 0 or 1"})
		return
	}
	if err := postgres.UpdateMerchantAppStatus(s.DB, appID, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success"})
}

func (s *AdminService) HandleDeleteApp(c *gin.Context) {
	appID := strings.TrimSpace(c.Param("app_id"))
	if appID == "" {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: "app_id is required"})
		return
	}

	if err := postgres.DeleteMerchantApp(s.DB, appID); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, model.APIResponse{Code: 9999, Message: "merchant app not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success"})
}

func randomHex(byteLen int) string {
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

func sanitizeStringList(values []string) pq.StringArray {
	out := make([]string, 0, len(values))
	for _, v := range values {
		trimmed := strings.TrimSpace(v)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return pq.StringArray(out)
}
