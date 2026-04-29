package service

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"

	"github.com/kuank/pay/internal/model"
	"github.com/kuank/pay/internal/security"
	"github.com/kuank/pay/internal/store/postgres"
)

type UserService struct {
	DB  *sqlx.DB
	RDB *redis.Client
}

func NewUserService(db *sqlx.DB, rdb *redis.Client) *UserService {
	return &UserService{DB: db, RDB: rdb}
}

func (s *UserService) HandleRegister(c *gin.Context) {
	var req model.UserRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	username := strings.TrimSpace(req.Username)
	if len(username) < 3 || len(username) > 64 {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: "username length must be 3-64"})
		return
	}
	if len(req.Password) < 8 {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: "password must be at least 8 chars"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: "failed to hash password"})
		return
	}
	var id int64
	err = s.DB.Get(&id, `
		INSERT INTO user_accounts (username, password_hash, status)
		VALUES ($1, $2, 1)
		RETURNING id
	`, username, string(hash))
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: "username already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: "failed to create user"})
		return
	}
	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: gin.H{
		"id": id, "username": username,
	}})
}

func (s *UserService) HandleLogin(c *gin.Context) {
	var req model.UserLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	var user model.UserAccount
	err := s.DB.Get(&user, `SELECT * FROM user_accounts WHERE username = $1`, strings.TrimSpace(req.Username))
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: 9999, Message: "invalid credentials"})
		return
	}
	if user.Status != 1 {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: 9999, Message: "user disabled"})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: 9999, Message: "invalid credentials"})
		return
	}
	sessionID, err := security.GenerateSessionID()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: "failed to create session"})
		return
	}
	if err := security.SaveUserSession(c.Request.Context(), s.RDB, sessionID, &security.UserSession{
		UserID: user.ID, Username: user.Username,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: "failed to save session"})
		return
	}

	maxAge := int(security.SessionTTL.Seconds())
	c.SetCookie(security.UserSessionCookie, sessionID, maxAge, "/", "", false, true)
	c.SetSameSite(http.SameSiteLaxMode)
	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: gin.H{
		"id": user.ID, "username": user.Username, "expires_in": maxAge,
	}})
}

func (s *UserService) HandleLogout(c *gin.Context) {
	if sessionID, err := c.Cookie(security.UserSessionCookie); err == nil && sessionID != "" {
		_ = security.DeleteUserSession(c.Request.Context(), s.RDB, sessionID)
	}
	c.SetCookie(security.UserSessionCookie, "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "logged out"})
}

func (s *UserService) HandleCurrentUser(c *gin.Context) {
	userID, _ := c.Get("user_id")
	username, _ := c.Get("user_username")
	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: gin.H{
		"id": userID, "username": username,
	}})
}

func (s *UserService) HandleAccounts(c *gin.Context) {
	username, _ := c.Get("user_username")
	type accountInfo struct {
		UserID        string `db:"user_id" json:"user_id"`
		PointsType    string `db:"points_type" json:"points_type"`
		Balance       int64  `db:"balance" json:"balance"`
		FrozenBalance int64  `db:"frozen_balance" json:"frozen_balance"`
	}
	var accounts []accountInfo
	if err := s.DB.Select(&accounts, `
		SELECT user_id, points_type, balance, frozen_balance
		FROM points_accounts WHERE user_id = $1 ORDER BY points_type
	`, username.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	if accounts == nil {
		accounts = []accountInfo{}
	}
	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: accounts})
}

func (s *UserService) HandleTransfer(c *gin.Context) {
	username, _ := c.Get("user_username")
	fromUser := username.(string)
	var req model.UserTransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	toUser := strings.TrimSpace(req.ToUserID)
	if toUser == "" || req.PointsType == "" || req.Amount <= 0 {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: "invalid transfer params"})
		return
	}
	if toUser == fromUser {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 9999, Message: "cannot transfer to yourself"})
		return
	}

	tx, err := s.DB.Beginx()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	defer tx.Rollback()

	fromAcc, err := postgres.EnsureAccount(tx, fromUser, req.PointsType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	toAcc, err := postgres.EnsureAccount(tx, toUser, req.PointsType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}

	// lock in deterministic order
	if fromAcc.ID < toAcc.ID {
		fromAcc, err = postgres.GetAccountByIDForUpdate(tx, fromAcc.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
			return
		}
		toAcc, err = postgres.GetAccountByIDForUpdate(tx, toAcc.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
			return
		}
	} else {
		toAcc, err = postgres.GetAccountByIDForUpdate(tx, toAcc.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
			return
		}
		fromAcc, err = postgres.GetAccountByIDForUpdate(tx, fromAcc.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
			return
		}
	}

	if fromAcc.Balance < req.Amount {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: model.ErrCodeInsufficientBalance, Message: "insufficient balance"})
		return
	}
	ok, err := postgres.UpdateAccountDeduct(tx, fromAcc.ID, req.Amount, fromAcc.Version)
	if err != nil || !ok {
		c.JSON(http.StatusConflict, model.APIResponse{Code: 9999, Message: "transfer failed on source account"})
		return
	}
	ok, err = postgres.UpdateAccountCredit(tx, toAcc.ID, req.Amount, toAcc.Version)
	if err != nil || !ok {
		c.JSON(http.StatusConflict, model.APIResponse{Code: 9999, Message: "transfer failed on target account"})
		return
	}

	transferNo, err := generateTransferNo(tx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: "failed to generate transfer no"})
		return
	}
	var note *string
	if strings.TrimSpace(req.Note) != "" {
		n := strings.TrimSpace(req.Note)
		note = &n
	}
	if _, err := tx.Exec(`
		INSERT INTO user_transfers (transfer_no, from_user_id, to_user_id, points_type, amount, note)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, transferNo, fromUser, toUser, req.PointsType, req.Amount, note); err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: "failed to create transfer record"})
		return
	}

	outDesc := fmt.Sprintf("Transfer out %s -> %s (%s)", fromUser, toUser, transferNo)
	inDesc := fmt.Sprintf("Transfer in %s <- %s (%s)", toUser, fromUser, transferNo)
	if err := postgres.InsertLedgerEntry(tx, fromAcc.ID, 0, 0, -req.Amount, model.LedgerTypeTransferOut, fromAcc.Balance, fromAcc.Balance-req.Amount, &outDesc); err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	if err := postgres.InsertLedgerEntry(tx, toAcc.ID, 0, 0, req.Amount, model.LedgerTypeTransferIn, toAcc.Balance, toAcc.Balance+req.Amount, &inDesc); err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: gin.H{
		"transfer_no": transferNo, "from_user_id": fromUser, "to_user_id": toUser,
		"points_type": req.PointsType, "amount": req.Amount,
	}})
}

func (s *UserService) HandleTransferList(c *gin.Context) {
	username, _ := c.Get("user_username")
	userID := username.(string)
	page := parseInt(c.DefaultQuery("page", "1"), 1)
	size := parseInt(c.DefaultQuery("size", "20"), 20)
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	var total int
	if err := s.DB.Get(&total, `
		SELECT COUNT(*) FROM user_transfers
		WHERE from_user_id = $1 OR to_user_id = $1
	`, userID); err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}

	var rows []model.UserTransfer
	err := s.DB.Select(&rows, `
		SELECT * FROM user_transfers
		WHERE from_user_id = $1 OR to_user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, size, (page-1)*size)
	if err != nil && err != sql.ErrNoRows {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}

	records := make([]model.UserTransferRecord, 0, len(rows))
	for _, r := range rows {
		direction := "in"
		counterparty := r.FromUserID
		if r.FromUserID == userID {
			direction = "out"
			counterparty = r.ToUserID
		}
		records = append(records, model.UserTransferRecord{
			TransferNo: r.TransferNo, Direction: direction, Counterparty: counterparty,
			PointsType: r.PointsType, Amount: r.Amount, Note: r.Note, CreatedAt: r.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: gin.H{
		"total": total, "page": page, "size": size, "records": records,
	}})
}

func generateTransferNo(tx *sqlx.Tx) (string, error) {
	var seq int64
	if err := tx.Get(&seq, `SELECT nextval('order_no_seq')`); err != nil {
		return "", err
	}
	return fmt.Sprintf("TF%014d", seq), nil
}
