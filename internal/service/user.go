package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"

	"github.com/kuank/pay/internal/model"
	"github.com/kuank/pay/internal/security"
	"github.com/kuank/pay/internal/store/postgres"
)

type UserService struct {
	DB        *sqlx.DB
	RDB       *redis.Client
	SSOConfig UserSSOConfig
	HTTP      *http.Client
}

type UserSSOConfig struct {
	Issuer              string
	ClientID            string
	RedirectURI         string
	Scope               string
	SuccessRedirectBase string
}

const (
	ssoStateTTL    = 10 * time.Minute
	ssoStateKeyFmt = "user:sso:state:%s"
)

func NewUserService(db *sqlx.DB, rdb *redis.Client, ssoConfig UserSSOConfig) *UserService {
	if strings.TrimSpace(ssoConfig.Scope) == "" {
		ssoConfig.Scope = "openid profile email"
	}
	return &UserService{
		DB:        db,
		RDB:       rdb,
		SSOConfig: ssoConfig,
		HTTP:      &http.Client{Timeout: 10 * time.Second},
	}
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
	tx, err := s.DB.Beginx()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: "failed to create user"})
		return
	}
	defer tx.Rollback()

	var id int64
	err = tx.Get(&id, `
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
	if err := postgres.EnsureDefaultAccounts(tx, username); err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: "failed to create user accounts"})
		return
	}
	if err := tx.Commit(); err != nil {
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
	if user.PasswordHash == nil || bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(req.Password)) != nil {
		c.JSON(http.StatusUnauthorized, model.APIResponse{Code: 9999, Message: "invalid credentials"})
		return
	}
	maxAge, err := s.setUserSession(c, &user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, model.APIResponse{Code: 0, Message: "success", Data: gin.H{
		"id": user.ID, "username": user.Username, "expires_in": maxAge,
	}})
}

func (s *UserService) HandleSSOLogin(c *gin.Context) {
	if strings.TrimSpace(s.SSOConfig.Issuer) == "" || strings.TrimSpace(s.SSOConfig.ClientID) == "" || strings.TrimSpace(s.SSOConfig.RedirectURI) == "" {
		c.JSON(http.StatusServiceUnavailable, model.APIResponse{Code: 9999, Message: "sso is not configured"})
		return
	}

	state, err := randomBase64URL(32)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: "failed to create sso state"})
		return
	}
	verifier, err := randomBase64URL(32)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: "failed to create pkce verifier"})
		return
	}

	if err := s.RDB.Set(c.Request.Context(), fmt.Sprintf(ssoStateKeyFmt, state), verifier, ssoStateTTL).Err(); err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: "failed to save sso state"})
		return
	}

	authURL, err := s.authorizeURL(state, verifier)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 9999, Message: err.Error()})
		return
	}
	c.Redirect(http.StatusFound, authURL)
}

func (s *UserService) HandleSSOCallback(c *gin.Context) {
	if errDesc := strings.TrimSpace(c.Query("error_description")); errDesc != "" {
		c.Redirect(http.StatusFound, s.loginRedirectWithError(errDesc))
		return
	}
	if errCode := strings.TrimSpace(c.Query("error")); errCode != "" {
		c.Redirect(http.StatusFound, s.loginRedirectWithError(errCode))
		return
	}

	state := strings.TrimSpace(c.Query("state"))
	code := strings.TrimSpace(c.Query("code"))
	if state == "" || code == "" {
		c.Redirect(http.StatusFound, s.loginRedirectWithError("missing sso callback params"))
		return
	}

	stateKey := fmt.Sprintf(ssoStateKeyFmt, state)
	verifier, err := s.RDB.Get(c.Request.Context(), stateKey).Result()
	if err != nil || verifier == "" {
		c.Redirect(http.StatusFound, s.loginRedirectWithError("invalid or expired sso state"))
		return
	}
	_ = s.RDB.Del(c.Request.Context(), stateKey).Err()

	token, err := s.exchangeCode(c.Request.Context(), code, verifier)
	if err != nil {
		c.Redirect(http.StatusFound, s.loginRedirectWithError("failed to exchange sso token"))
		return
	}
	info, err := s.fetchUserInfo(c.Request.Context(), token.AccessToken)
	if err != nil {
		c.Redirect(http.StatusFound, s.loginRedirectWithError("failed to fetch sso userinfo"))
		return
	}
	email := normalizeEmail(info.Email)
	if email == "" {
		c.Redirect(http.StatusFound, s.loginRedirectWithError("sso userinfo missing email"))
		return
	}
	if info.EmailVerified != nil && !*info.EmailVerified {
		c.Redirect(http.StatusFound, s.loginRedirectWithError("sso email is not verified"))
		return
	}

	user, err := s.findOrCreateUserByEmail(email)
	if err != nil {
		c.Redirect(http.StatusFound, s.loginRedirectWithError("failed to login sso user"))
		return
	}
	if user.Status != 1 {
		c.Redirect(http.StatusFound, s.loginRedirectWithError("user disabled"))
		return
	}
	if _, err := s.setUserSession(c, user); err != nil {
		c.Redirect(http.StatusFound, s.loginRedirectWithError("failed to create user session"))
		return
	}
	c.Redirect(http.StatusFound, s.successRedirectURL())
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
	req.PointsType = model.NormalizePointsType(req.PointsType)
	if toUser == "" || !model.IsAllowedPointsType(req.PointsType) || req.Amount <= 0 {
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

type ssoTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	IDToken     string `json:"id_token"`
	ExpiresIn   int    `json:"expires_in"`
}

type ssoUserInfo struct {
	Subject       string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified *bool  `json:"email_verified"`
	Name          string `json:"name"`
}

func (s *UserService) authorizeURL(state, verifier string) (string, error) {
	base, err := url.Parse(strings.TrimRight(s.SSOConfig.Issuer, "/") + "/authorize")
	if err != nil {
		return "", err
	}
	query := base.Query()
	query.Set("client_id", s.SSOConfig.ClientID)
	query.Set("redirect_uri", s.SSOConfig.RedirectURI)
	query.Set("response_type", "code")
	query.Set("scope", s.SSOConfig.Scope)
	query.Set("state", state)
	query.Set("code_challenge", codeChallenge(verifier))
	query.Set("code_challenge_method", "S256")
	base.RawQuery = query.Encode()
	return base.String(), nil
}

func (s *UserService) exchangeCode(ctx context.Context, code, verifier string) (*ssoTokenResponse, error) {
	payload := map[string]string{
		"grant_type":    "authorization_code",
		"code":          code,
		"client_id":     s.SSOConfig.ClientID,
		"redirect_uri":  s.SSOConfig.RedirectURI,
		"code_verifier": verifier,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(s.SSOConfig.Issuer, "/")+"/token", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("content-type", "application/json")
	res, err := s.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
		return nil, fmt.Errorf("sso token endpoint returned %d", res.StatusCode)
	}
	var token ssoTokenResponse
	if err := json.NewDecoder(res.Body).Decode(&token); err != nil {
		return nil, err
	}
	if strings.TrimSpace(token.AccessToken) == "" {
		return nil, fmt.Errorf("sso token response missing access_token")
	}
	return &token, nil
}

func (s *UserService) fetchUserInfo(ctx context.Context, accessToken string) (*ssoUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(s.SSOConfig.Issuer, "/")+"/userinfo", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("authorization", "Bearer "+accessToken)
	res, err := s.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
		return nil, fmt.Errorf("sso userinfo endpoint returned %d", res.StatusCode)
	}
	var info ssoUserInfo
	if err := json.NewDecoder(res.Body).Decode(&info); err != nil {
		return nil, err
	}
	return &info, nil
}

func (s *UserService) findOrCreateUserByEmail(email string) (*model.UserAccount, error) {
	var user model.UserAccount
	err := s.DB.Get(&user, `SELECT * FROM user_accounts WHERE email = $1`, email)
	if err == nil {
		return &user, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}

	err = s.DB.Get(&user, `SELECT * FROM user_accounts WHERE username = $1`, email)
	if err == nil {
		if user.Email == nil || normalizeEmail(*user.Email) != email {
			if _, updateErr := s.DB.Exec(`UPDATE user_accounts SET email = $1, updated_at = now() WHERE id = $2`, email, user.ID); updateErr != nil {
				return nil, updateErr
			}
			user.Email = &email
		}
		return &user, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}

	tx, err := s.DB.Beginx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	err = tx.Get(&user, `
		INSERT INTO user_accounts (username, email, password_hash, status)
		VALUES ($1, $2, NULL, 1)
		RETURNING *
	`, email, email)
	if err != nil {
		return nil, err
	}
	if err := postgres.EnsureDefaultAccounts(tx, user.Username); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserService) setUserSession(c *gin.Context, user *model.UserAccount) (int, error) {
	sessionID, err := security.GenerateSessionID()
	if err != nil {
		return 0, fmt.Errorf("failed to create session")
	}
	if err := security.SaveUserSession(c.Request.Context(), s.RDB, sessionID, &security.UserSession{
		UserID: user.ID, Username: user.Username,
	}); err != nil {
		return 0, fmt.Errorf("failed to save session")
	}

	maxAge := int(security.SessionTTL.Seconds())
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(security.UserSessionCookie, sessionID, maxAge, "/", "", false, true)
	return maxAge, nil
}

func (s *UserService) successRedirectURL() string {
	base := strings.TrimRight(strings.TrimSpace(s.SSOConfig.SuccessRedirectBase), "/")
	if base == "" {
		return "/user/dashboard"
	}
	return base + "/user/dashboard"
}

func (s *UserService) loginRedirectWithError(message string) string {
	base := strings.TrimRight(strings.TrimSpace(s.SSOConfig.SuccessRedirectBase), "/")
	path := "/user/login"
	if base != "" {
		path = base + path
	}
	u, err := url.Parse(path)
	if err != nil {
		return path
	}
	query := u.Query()
	query.Set("error", message)
	u.RawQuery = query.Encode()
	return u.String()
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func randomBase64URL(byteLen int) (string, error) {
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func codeChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func generateTransferNo(tx *sqlx.Tx) (string, error) {
	var seq int64
	if err := tx.Get(&seq, `SELECT nextval('order_no_seq')`); err != nil {
		return "", err
	}
	return fmt.Sprintf("TF%014d", seq), nil
}
