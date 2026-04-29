package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/kuank/pay/internal/model"
	"github.com/kuank/pay/internal/security"
)

func UserAuth(rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID, err := c.Cookie(security.UserSessionCookie)
		if err != nil || sessionID == "" {
			c.JSON(http.StatusUnauthorized, model.APIResponse{Code: 9999, Message: "missing user session"})
			c.Abort()
			return
		}

		sess, err := security.GetUserSession(c.Request.Context(), rdb, sessionID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, model.APIResponse{Code: 9999, Message: "invalid or expired user session"})
			c.Abort()
			return
		}

		c.Set("user_id", sess.UserID)
		c.Set("user_username", sess.Username)
		_ = security.RefreshUserSession(c.Request.Context(), rdb, sessionID)
		c.Next()
	}
}

