package middleware

import (
	"net/http"
	"strings"

	"github.com/ecommerce/user-service/internal/interfaces/http/dto"
	jwtpkg "github.com/ecommerce/user-service/pkg/jwt"
	"github.com/gin-gonic/gin"
)

const (
	AuthorizationHeader = "Authorization"
	BearerPrefix        = "Bearer "
	CtxUserID           = "user_id"
	CtxUserEmail        = "user_email"
	CtxUserRole         = "user_role"
)

func Auth(jwtManager *jwtpkg.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader(AuthorizationHeader)
		if authHeader == "" || !strings.HasPrefix(authHeader, BearerPrefix) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
				Success: false, Code: http.StatusUnauthorized,
				Message: "authorization header required",
			})
			return
		}

		claims, err := jwtManager.ValidateToken(strings.TrimPrefix(authHeader, BearerPrefix))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
				Success: false, Code: http.StatusUnauthorized,
				Message: "invalid or expired token",
			})
			return
		}

		c.Set(CtxUserID, claims.UserID)
		c.Set(CtxUserEmail, claims.Email)
		c.Set(CtxUserRole, claims.Role)
		c.Next()
	}
}

func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get(CtxUserRole)
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Success: false, Code: http.StatusForbidden, Message: "forbidden",
			})
			return
		}

		for _, r := range roles {
			if r == role.(string) {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
			Success: false, Code: http.StatusForbidden, Message: "insufficient permissions",
		})
	}
}
