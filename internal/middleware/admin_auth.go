package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"

	"github.com/kuank/pay/internal/model"
	"github.com/kuank/pay/internal/security"
)

type AdminClaims struct {
	AdminID  int    `json:"admin_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func AdminAuth(jwtSecret string, rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Try session cookie first
		if sessionID, err := c.Cookie(security.SessionCookie); err == nil && sessionID != "" {
			sess, err := security.GetSession(c.Request.Context(), rdb, sessionID)
			if err == nil {
				c.Set("admin_id", sess.AdminID)
				c.Set("admin_username", sess.Username)
				c.Set("admin_role", sess.Role)

				// Refresh session TTL on each request
				_ = security.RefreshSession(c.Request.Context(), rdb, sessionID)
				c.Next()
				return
			}
		}

		// Fall back to Bearer token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, model.APIResponse{Code: 9999, Message: "missing authorization"})
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenStr == authHeader {
			c.JSON(http.StatusUnauthorized, model.APIResponse{Code: 9999, Message: "invalid authorization format"})
			c.Abort()
			return
		}

		token, err := jwt.ParseWithClaims(tokenStr, &AdminClaims{},
			func(t *jwt.Token) (interface{}, error) {
				return []byte(jwtSecret), nil
			})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, model.APIResponse{Code: 9999, Message: "invalid or expired token"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(*AdminClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, model.APIResponse{Code: 9999, Message: "invalid token claims"})
			c.Abort()
			return
		}

		c.Set("admin_id", claims.AdminID)
		c.Set("admin_username", claims.Username)
		c.Set("admin_role", claims.Role)
		c.Next()
	}
}

func RequireRole(roles ...string) gin.HandlerFunc {
	roleSet := make(map[string]bool)
	for _, r := range roles {
		roleSet[r] = true
	}
	return func(c *gin.Context) {
		role, _ := c.Get("admin_role")
		if !roleSet[role.(string)] {
			c.JSON(http.StatusForbidden, model.APIResponse{Code: 9999, Message: "insufficient permissions"})
			c.Abort()
			return
		}
		c.Next()
	}
}
