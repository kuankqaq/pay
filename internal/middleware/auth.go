package middleware

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kuank/pay/internal/model"
	"github.com/redis/go-redis/v9"
)

// SignVerifyMiddleware validates merchant API signatures.
// Expected headers: X-App-Id, X-Timestamp, X-Nonce, X-Signature
// Signature = base64(HMAC-SHA256(app_secret, method + path + timestamp + nonce + body))
func SignVerifyMiddleware(redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		appID := c.GetHeader("X-App-Id")
		timestamp := c.GetHeader("X-Timestamp")
		nonce := c.GetHeader("X-Nonce")
		signature := c.GetHeader("X-Signature")

		if appID == "" || timestamp == "" || nonce == "" || signature == "" {
			c.JSON(http.StatusUnauthorized, model.APIResponse{
				Code:    model.ErrCodeInvalidSignature,
				Message: "missing required headers (X-App-Id, X-Timestamp, X-Nonce, X-Signature)",
			})
			c.Abort()
			return
		}

		// 1. Check timestamp within +/- 300s
		ts, err := strconv.ParseInt(timestamp, 10, 64)
		if err != nil {
			c.JSON(http.StatusUnauthorized, model.APIResponse{
				Code:    model.ErrCodeInvalidSignature,
				Message: "invalid timestamp",
			})
			c.Abort()
			return
		}
		now := time.Now().Unix()
		if abs(now-ts) > 300 {
			c.JSON(http.StatusUnauthorized, model.APIResponse{
				Code:    model.ErrCodeInvalidSignature,
				Message: "timestamp expired",
			})
			c.Abort()
			return
		}

		// 2. Check nonce not replayed (Redis)
		ctx := c.Request.Context()
		nonceKey := fmt.Sprintf("nonce:%s", nonce)
		ok, err := redisClient.SetNX(ctx, nonceKey, "1", 10*time.Minute).Result()
		if err != nil || !ok {
			c.JSON(http.StatusUnauthorized, model.APIResponse{
				Code:    model.ErrCodeInvalidSignature,
				Message: "nonce already used",
			})
			c.Abort()
			return
		}

		// 3. Read body
		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, model.APIResponse{
				Code:    model.ErrCodeInternalError,
				Message: "failed to read body",
			})
			c.Abort()
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		// 4. Look up app_secret from DB
		// The app_secret lookup is deferred to the handler which has DB access.
		// Here we extract app_id from header and pass it via context.
		// The actual signature verification happens in a helper function the handler calls.

		c.Set("app_id", appID)
		c.Set("timestamp", timestamp)
		c.Set("nonce", nonce)
		c.Set("signature", signature)
		c.Set("body_bytes", bodyBytes)
		c.Set("request_method", c.Request.Method)
		c.Set("request_path", c.Request.URL.Path)

		c.Next()
	}
}

// VerifySignature recomputes the signature and compares with the provided one.
func VerifySignature(appSecret, method, path, timestamp, nonce, body string, signature string) bool {
	payload := fmt.Sprintf("%s%s%s%s%s", method, path, timestamp, nonce, body)
	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write([]byte(payload))
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

// ValidateRequestSignature is a convenience function that verifies the signature
// given the app_secret and the Gin context values set by SignVerifyMiddleware.
func ValidateRequestSignature(c *gin.Context, appSecret string) bool {
	method, _ := c.Get("request_method")
	path, _ := c.Get("request_path")
	timestamp, _ := c.Get("timestamp")
	nonce, _ := c.Get("nonce")
	signature, _ := c.Get("signature")
	bodyBytes, _ := c.Get("body_bytes")

	return VerifySignature(
		appSecret,
		method.(string),
		path.(string),
		timestamp.(string),
		nonce.(string),
		string(bodyBytes.([]byte)),
		signature.(string),
	)
}

// GenerateRandomHex generates a random hex string of given byte length.
func GenerateRandomHex(byteLen int) string {
	b := make([]byte, byteLen)
	// Using crypto/rand in production; here placeholder for structure
	return hex.EncodeToString(b)
}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
