package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

// GenerateAPISignature creates the X-Signature header value for merchant API requests.
// signature = base64(HMAC-SHA256(app_secret, method + path + timestamp + nonce + body))
func GenerateAPISignature(appSecret, method, path, timestamp, nonce, body string) string {
	payload := fmt.Sprintf("%s%s%s%s%s", method, path, timestamp, nonce, body)
	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write([]byte(payload))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// VerifyAPISignature verifies a merchant API signature.
func VerifyAPISignature(appSecret, method, path, timestamp, nonce, body, expectedSig string) bool {
	actual := GenerateAPISignature(appSecret, method, path, timestamp, nonce, body)
	return hmac.Equal([]byte(expectedSig), []byte(actual))
}
