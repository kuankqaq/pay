package security

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	SessionTTL     = 24 * time.Hour
	SessionCookie  = "admin_session"
	SessionKeyFmt  = "admin:session:%s"
	UserSessionCookie = "user_session"
	UserSessionKeyFmt = "user:session:%s"
)

type AdminSession struct {
	AdminID  int    `json:"admin_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type UserSession struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
}

func GenerateSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func SaveSession(ctx context.Context, rdb *redis.Client, sessionID string, sess *AdminSession) error {
	data, err := json.Marshal(sess)
	if err != nil {
		return err
	}
	return rdb.Set(ctx, fmt.Sprintf(SessionKeyFmt, sessionID), data, SessionTTL).Err()
}

func GetSession(ctx context.Context, rdb *redis.Client, sessionID string) (*AdminSession, error) {
	data, err := rdb.Get(ctx, fmt.Sprintf(SessionKeyFmt, sessionID)).Bytes()
	if err != nil {
		return nil, err
	}
	var sess AdminSession
	if err := json.Unmarshal(data, &sess); err != nil {
		return nil, err
	}
	return &sess, nil
}

func DeleteSession(ctx context.Context, rdb *redis.Client, sessionID string) error {
	return rdb.Del(ctx, fmt.Sprintf(SessionKeyFmt, sessionID)).Err()
}

func RefreshSession(ctx context.Context, rdb *redis.Client, sessionID string) error {
	return rdb.Expire(ctx, fmt.Sprintf(SessionKeyFmt, sessionID), SessionTTL).Err()
}

func SaveUserSession(ctx context.Context, rdb *redis.Client, sessionID string, sess *UserSession) error {
	data, err := json.Marshal(sess)
	if err != nil {
		return err
	}
	return rdb.Set(ctx, fmt.Sprintf(UserSessionKeyFmt, sessionID), data, SessionTTL).Err()
}

func GetUserSession(ctx context.Context, rdb *redis.Client, sessionID string) (*UserSession, error) {
	data, err := rdb.Get(ctx, fmt.Sprintf(UserSessionKeyFmt, sessionID)).Bytes()
	if err != nil {
		return nil, err
	}
	var sess UserSession
	if err := json.Unmarshal(data, &sess); err != nil {
		return nil, err
	}
	return &sess, nil
}

func DeleteUserSession(ctx context.Context, rdb *redis.Client, sessionID string) error {
	return rdb.Del(ctx, fmt.Sprintf(UserSessionKeyFmt, sessionID)).Err()
}

func RefreshUserSession(ctx context.Context, rdb *redis.Client, sessionID string) error {
	return rdb.Expire(ctx, fmt.Sprintf(UserSessionKeyFmt, sessionID), SessionTTL).Err()
}
