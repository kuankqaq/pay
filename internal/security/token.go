package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// DefaultCheckoutTTL is the default TTL for a checkout token (15 minutes).
const DefaultCheckoutTTL = 15 * time.Minute

type CheckoutClaims struct {
	OrderID int64  `json:"order_id"`
	UserID  string `json:"user_id"`
	Nonce   string `json:"nonce"`
	jwt.RegisteredClaims
}

// GenerateCheckoutToken creates a short-lived JWT for the checkout page.
func GenerateCheckoutToken(secret string, orderID int64, userID string, ttl time.Duration) (string, error) {
	nonce := GenerateRandomHex(16)
	now := time.Now()
	claims := CheckoutClaims{
		OrderID: orderID,
		UserID:  userID,
		Nonce:   nonce,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseCheckoutToken validates and parses a checkout JWT token.
func ParseCheckoutToken(secret, tokenString string) (*CheckoutClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CheckoutClaims{},
		func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return []byte(secret), nil
		})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*CheckoutClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}

// GenerateNotifySignature creates the X-Notify-Signature header value.
// Format: t={unix_timestamp},sig={base64(HMAC-SHA256(notify_secret, timestamp + "." + body))}
func GenerateNotifySignature(notifySecret string, body []byte) string {
	ts := time.Now().Unix()
	payload := fmt.Sprintf("%d.%s", ts, string(body))
	mac := hmac.New(sha256.New, []byte(notifySecret))
	mac.Write([]byte(payload))
	sig := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return fmt.Sprintf("t=%d,sig=%s", ts, sig)
}

// VerifyNotifySignature verifies a notification signature from the merchant callback.
func VerifyNotifySignature(notifySecret, header, body string) (bool, error) {
	var ts int64
	var sig string
	_, err := fmt.Sscanf(header, "t=%d,sig=%s", &ts, &sig)
	if err != nil {
		return false, fmt.Errorf("invalid signature header format")
	}

	// Anti-replay: check timestamp within 300 seconds
	if abs(time.Now().Unix()-ts) > 300 {
		return false, fmt.Errorf("timestamp expired")
	}

	payload := fmt.Sprintf("%d.%s", ts, body)
	mac := hmac.New(sha256.New, []byte(notifySecret))
	mac.Write([]byte(payload))
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(sig)), nil
}

// GenerateRandomHex generates a random hex string of the given byte length.
func GenerateRandomHex(byteLen int) string {
	b := make([]byte, byteLen)
	// In production, use crypto/rand.Read(b)
	for i := range b {
		b[i] = byte(time.Now().UnixNano()>>(i*8)) ^ byte(i*7+13)
	}
	return hex.EncodeToString(b)
}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

// MarshalJSON is a helper to JSON-marshal without returning errors in tight code.
func MarshalJSON(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}
